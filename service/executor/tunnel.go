package executor

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"nextopsx/domain/sshexec"
	hoststore "nextopsx/store/hosts"
)

// tunnelIdleTimeout closes an unused jump-host connection so idle assets do
// not keep SSH sessions around forever. The next dial reconnects.
const tunnelIdleTimeout = 5 * time.Minute

// dialContextFunc dials the target through a tunnel while keeping the
// target address unchanged.
type dialContextFunc func(ctx context.Context, network, addr string) (net.Conn, error)

// tunnelClient is the jump-host connection used by a tunnel; *ssh.Client
// implements it, and tests substitute a fake.
type tunnelClient interface {
	DialContext(ctx context.Context, network, addr string) (net.Conn, error)
	Close() error
}

// tunnelDialFunc opens a jump-host connection.
type tunnelDialFunc func(ctx context.Context, host sshexec.Host) (tunnelClient, error)

func defaultTunnelDial(ctx context.Context, host sshexec.Host) (tunnelClient, error) {
	return sshexec.Dial(ctx, host)
}

// tunnel forwards TCP connections through one SSH jump-host asset.
type tunnel struct {
	jumpID   string
	jumpName string
	host     sshexec.Host
	dial     tunnelDialFunc

	mu       sync.Mutex
	client   tunnelClient
	lastUsed time.Time
}

func paramsTunnelHostID(meta *hoststore.HostMeta) string {
	if meta == nil || meta.Params == nil || strings.EqualFold(meta.Protocol, "sqlite") {
		return ""
	}
	id, _ := meta.Params["tunnelHostID"].(string)
	return strings.TrimSpace(id)
}

// TunnelDialer validates the jump-host asset and returns a dialer that opens
// connections through it. Used by connection tests where the target asset is
// not saved yet.
func (r *Resolver) TunnelDialer(jumpHostID string) (func(ctx context.Context, network, addr string) (net.Conn, error), error) {
	jumpHostID = strings.TrimSpace(jumpHostID)
	if jumpHostID == "" {
		return nil, fmt.Errorf("未指定 SSH 隧道资产")
	}
	if _, err := r.jumpTunnel(jumpHostID); err != nil {
		return nil, err
	}
	return r.tunnelDialClosure(jumpHostID), nil
}

// tunnelDialClosure returns a dialer that resolves the current tunnel on
// every dial, so editing or invalidating the jump host takes effect for
// cached capabilities too.
func (r *Resolver) tunnelDialClosure(jumpHostID string) dialContextFunc {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		t, err := r.jumpTunnel(jumpHostID)
		if err != nil {
			return nil, err
		}
		return t.dialThrough(ctx, network, addr)
	}
}

// jumpTunnel returns the cached tunnel for a jump host, creating (but not
// connecting) it on first use.
func (r *Resolver) jumpTunnel(jumpHostID string) (*tunnel, error) {
	if r == nil || r.hosts == nil {
		return nil, fmt.Errorf("资产解析器未配置")
	}
	r.mu.Lock()
	if t := r.tunnels[jumpHostID]; t != nil {
		r.mu.Unlock()
		return t, nil
	}
	r.mu.Unlock()

	meta, err := r.hosts.HostMetaByID(jumpHostID)
	if err != nil || meta == nil {
		return nil, fmt.Errorf("SSH 隧道资产不存在或已删除")
	}
	if meta.NodeType != "host" {
		return nil, fmt.Errorf("SSH 隧道资产必须是主机资产")
	}
	proto := meta.Protocol
	if proto == "" {
		proto = "ssh"
	}
	if !strings.EqualFold(proto, "ssh") {
		return nil, fmt.Errorf("资产 %s 不是 SSH 资产，不能建立 SSH 隧道", meta.Name)
	}
	secret, authType, err := r.hosts.GetHostSecret(jumpHostID)
	if err != nil {
		return nil, fmt.Errorf("读取 SSH 隧道资产 %s 凭据失败: %w", meta.Name, err)
	}
	host := sshexec.Host{
		Addr: meta.Addr, Port: meta.Port, User: meta.User,
		AuthType: authType, Secret: secret,
		TrustHostKey: r.trustHostKey(jumpHostID),
	}
	t := &tunnel{
		jumpID: jumpHostID, jumpName: meta.Name, host: host,
		dial: r.dialJump,
	}
	r.mu.Lock()
	if existing := r.tunnels[jumpHostID]; existing != nil {
		r.mu.Unlock()
		return existing, nil
	}
	r.tunnels[jumpHostID] = t
	r.mu.Unlock()
	return t, nil
}

func (t *tunnel) dialThrough(ctx context.Context, network, addr string) (net.Conn, error) {
	switch network {
	case "tcp", "tcp4", "tcp6":
	default:
		return nil, fmt.Errorf("SSH 隧道仅支持 TCP 连接")
	}
	if _, _, err := net.SplitHostPort(addr); err != nil {
		return nil, fmt.Errorf("目标地址无效 %q: %w", addr, err)
	}
	c, reused, err := t.clientFor(ctx, false)
	if err != nil {
		return nil, err
	}
	conn, err := c.DialContext(ctx, "tcp", addr)
	if err == nil {
		t.touch(c)
		return conn, nil
	}
	if !reused || ctx.Err() != nil {
		return nil, fmt.Errorf("经 SSH 隧道 %s 连接 %s 失败: %w", t.jumpName, addr, err)
	}
	// The cached jump connection may have died; reconnect once and retry.
	c, _, err = t.clientFor(ctx, true)
	if err != nil {
		return nil, err
	}
	conn, err = c.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("经 SSH 隧道 %s 连接 %s 失败: %w", t.jumpName, addr, err)
	}
	t.touch(c)
	return conn, nil
}

func (t *tunnel) clientFor(ctx context.Context, reset bool) (tunnelClient, bool, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if reset && t.client != nil {
		_ = t.client.Close()
		t.client = nil
	}
	if t.client != nil && time.Since(t.lastUsed) > tunnelIdleTimeout {
		_ = t.client.Close()
		t.client = nil
	}
	if t.client != nil {
		return t.client, true, nil
	}
	c, err := t.dial(ctx, t.host)
	if err != nil {
		return nil, false, fmt.Errorf("连接 SSH 隧道资产 %s 失败: %w", t.jumpName, err)
	}
	t.client = c
	t.lastUsed = time.Now()
	return c, false, nil
}

func (t *tunnel) touch(c tunnelClient) {
	t.mu.Lock()
	if t.client == c {
		t.lastUsed = time.Now()
	}
	t.mu.Unlock()
}

func (t *tunnel) close() {
	t.mu.Lock()
	c := t.client
	t.client = nil
	t.mu.Unlock()
	if c != nil {
		_ = c.Close()
	}
}

// compile-time check that the real SSH client satisfies tunnelClient.
var _ tunnelClient = (*ssh.Client)(nil)
