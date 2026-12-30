// Package executor resolves per-asset connection executors.
package executor

import (
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"time"

	"nextopsx/domain/connector"
	"nextopsx/domain/dbexec"
	_ "nextopsx/domain/es"       // 登记 Elasticsearch 连接器
	_ "nextopsx/domain/redis"    // 登记 Redis 连接器
	_ "nextopsx/domain/register" // 登记内置命令型驱动（ssh/winrm）
	"nextopsx/domain/sshexec"
	"nextopsx/domain/winrmexec"
	hoststore "nextopsx/store/hosts"
)

// ExecutorForHost 按协议构造执行器（空协议视作 ssh）。
// 接收裸字段（保存前的 HostInput 或已解析的 meta），供 TestConnection 等
// 尚未落库的场景使用。未注册/遗留协议（如 jdbc）或数据库资产返回 nil——
// 无 shell 执行器，不做旧协议特判。
func ExecutorForHost(protocol string, addr string, port int, user, authType, secret string) sshexec.Exec {
	if protocol == "" {
		protocol = connector.CommandSSH
	}
	d := connector.Get(protocol)
	if d == nil || d.IsDB() {
		return nil
	}
	if d.CommandKind == connector.CommandWinRM {
		return winrmexec.NewExecutor(winrmexec.Host{Addr: addr, Port: port, User: user, Secret: secret})
	}
	return sshexec.NewExecutor(sshexec.Host{Addr: addr, Port: port, User: user, AuthType: authType, Secret: secret})
}

// Resolver 按 hostID 解析连接对象，内部完成凭据读取 + 元信息读取 +
// 协议分流 + Host 拼装。收敛原先散落在 main.go / terminal.go 的重复转换，
// 调用方只依赖协议无关的 sshexec.Exec / *sshexec.Host，不再感知协议存在。
type Resolver struct {
	hosts *hoststore.HostsStore

	mu       sync.Mutex
	conns    map[string]connector.Capability
	tunnels  map[string]*tunnel // keyed by SSH jump-host asset ID
	dialJump tunnelDialFunc
}

// NewResolver 构造 Resolver。hosts 可为 nil（此时 ExecFor/HostFor 返回失败）。
func NewResolver(hosts *hoststore.HostsStore) *Resolver {
	return &Resolver{
		hosts:    hosts,
		conns:    map[string]connector.Capability{},
		tunnels:  map[string]*tunnel{},
		dialJump: defaultTunnelDial,
	}
}

// ExecFor 按 hostID 构造协议对应的执行器（AI 会话、命令执行、命令补全共用）。
// 凭据或元信息解析失败返回 nil（与 session 层 executorFor 契约一致：nil = 不可用）。
// SSH 执行器注入 TOFU 主机密钥校验；WinRM 按资产 params 决定是否校验证书。
func (r *Resolver) ExecFor(hostID string) sshexec.Exec {
	if r == nil || r.hosts == nil {
		return nil
	}
	secret, authType, err := r.hosts.GetHostSecret(hostID)
	if err != nil {
		return nil
	}
	meta, err := r.hosts.HostMetaByID(hostID)
	if err != nil || meta == nil {
		return nil
	}
	proto := meta.Protocol
	if proto == "" {
		proto = connector.CommandSSH
	}
	d := connector.Get(proto)
	if d == nil || d.IsDB() {
		return nil // 未注册/遗留协议或数据库资产无 shell 执行器
	}
	if d.CommandKind == connector.CommandWinRM {
		return winrmexec.NewExecutor(winrmexec.Host{
			Addr: meta.Addr, Port: meta.Port, User: meta.User,
			Secret: secret, SkipVerify: r.skipVerify(meta),
		})
	}
	h := &sshexec.Host{
		Addr: meta.Addr, Port: meta.Port, User: meta.User,
		AuthType: authType, Secret: secret,
	}
	h.TrustHostKey = r.trustHostKey(hostID)
	return sshexec.NewExecutor(*h)
}

// HostFor 按 hostID 构造 SSH 目标（交互式终端 / SFTP 用）。
// WinRM 资产返回错误——交互式会话与 SFTP 仅支持 SSH 协议。
func (r *Resolver) HostFor(hostID string) (*sshexec.Host, error) {
	if r == nil || r.hosts == nil {
		return nil, fmt.Errorf("资产解析器未配置")
	}
	meta, err := r.hosts.HostMetaByID(hostID)
	if err != nil {
		return nil, fmt.Errorf("获取资产信息失败: %w", err)
	}
	if meta == nil {
		return nil, fmt.Errorf("资产不存在")
	}
	proto := meta.Protocol
	if proto == "" {
		proto = connector.CommandSSH
	}
	d := connector.Get(proto)
	switch {
	case d == nil:
		return nil, fmt.Errorf("不支持的资产类型")
	case d.IsDB():
		return nil, fmt.Errorf("数据库资产不支持交互式会话")
	case d.CommandKind == connector.CommandWinRM:
		return nil, fmt.Errorf("WinRM 资产不支持交互式会话")
	}
	secret, authType, err := r.hosts.GetHostSecret(hostID)
	if err != nil {
		return nil, fmt.Errorf("获取资产凭据失败: %w", err)
	}
	h := &sshexec.Host{
		Addr: meta.Addr, Port: meta.Port, User: meta.User,
		AuthType: authType, Secret: secret,
	}
	h.TrustHostKey = r.trustHostKey(hostID)
	return h, nil
}

// DbFor 按 hostID 构造数据库执行器（数据库协议，db 工作台用）。
// 未注册协议、凭据或元信息解析失败返回 nil。
// 设计说明：db 工作台需要 dbexec 特有的 Schema/Result 类型，且当前注册的
// 数据库驱动（mysql/postgres/sqlite）均为 dbexec 后端——故此处保留具体类型
// 返回（与 ConnFor 走注册表服务 AI 装配分工明确）。新增非 dbexec 连接类型
// 时再按 Connector 后端标记拆分，届时统一走注册表构造。
func (r *Resolver) DbFor(hostID string) *dbexec.Executor {
	if r == nil || r.hosts == nil {
		return nil
	}
	secret, _, err := r.hosts.GetHostSecret(hostID)
	if err != nil {
		return nil
	}
	meta, err := r.hosts.HostMetaByID(hostID)
	if err != nil || meta == nil {
		return nil
	}
	if d := connector.Get(meta.Protocol); d == nil || !d.IsDB() {
		return nil
	}
	// 仅 dbexec 支持的驱动（mysql/postgres/sqlite/clickhouse/sqlserver）构造 dbexec；
	// redis/es 等非 dbexec DB 驱动走注册表（ConnFor + QueryRunner），供专用面板/通用查询使用。
	switch strings.ToLower(meta.Protocol) {
	case "mysql", "postgres", "sqlite", "clickhouse", "sqlserver":
	default:
		return nil
	}
	var dial dialContextFunc
	if jumpID := paramsTunnelHostID(meta); jumpID != "" {
		dial = r.tunnelDialClosure(jumpID)
	}
	return dbexec.NewExecutor(dbexec.Host{
		Driver: meta.Protocol, Addr: meta.Addr, Port: meta.Port,
		User: meta.User, Password: secret, Database: paramsDatabase(meta.Params),
		DialContext: dial,
	})
}

// ConnFor 按 hostID 构造连接能力对象（protocol 对应 Connector.New 的产物）。
// 已注册连接类型（数据库等）返回其能力（QueryRunner/ObjectBrowser/Pingable）；
// ssh/winrm 等未注册类型返回 nil（AI 命令工具走 holder，交互式会话走 HostFor）。
func (r *Resolver) ConnFor(hostID string) connector.Capability {
	if r == nil || r.hosts == nil {
		return nil
	}
	r.mu.Lock()
	if cap, ok := r.conns[hostID]; ok {
		r.mu.Unlock()
		return cap
	}
	r.mu.Unlock()
	secret, _, err := r.hosts.GetHostSecret(hostID)
	if err != nil {
		log.Printf("resolver: connfor host %s: %v", hostID, err)
		return nil
	}
	meta, err := r.hosts.HostMetaByID(hostID)
	if err != nil {
		log.Printf("resolver: connfor host %s: %v", hostID, err)
		return nil
	}
	if meta == nil {
		log.Printf("resolver: connfor host %s: meta not found", hostID)
		return nil
	}
	if d := connector.Get(meta.Protocol); d == nil || !d.IsDB() {
		return nil
	}
	var dial dialContextFunc
	if jumpID := paramsTunnelHostID(meta); jumpID != "" {
		dial = r.tunnelDialClosure(jumpID)
	}
	cap, err := connector.New(meta.Protocol, connector.Config{
		Addr: meta.Addr, Port: meta.Port, User: meta.User,
		Password: secret, Params: meta.Params, DialContext: dial,
	})
	if err != nil {
		log.Printf("resolver: connfor host %s: %v", hostID, err)
		return nil
	}
	r.mu.Lock()
	if existing, ok := r.conns[hostID]; ok {
		r.mu.Unlock()
		closeCapability(cap)
		return existing
	}
	r.conns[hostID] = cap
	r.mu.Unlock()
	return cap
}

// capabilityCloseDelay lets calls already using a capability finish before
// it is closed. ExecuteSQL allows 30s; ES's HTTP client times out at 15s.
const capabilityCloseDelay = 35 * time.Second

// Invalidate drops a cached capability after its asset changes. The old
// one is closed after a grace period because an in-flight panel or AI call
// may still be using it.
func (r *Resolver) Invalidate(hostID string) {
	if r == nil {
		return
	}
	r.mu.Lock()
	cap := r.conns[hostID]
	delete(r.conns, hostID)
	tunnel := r.tunnels[hostID]
	delete(r.tunnels, hostID)
	r.mu.Unlock()
	scheduleClose(cap)
	if tunnel != nil {
		tunnel.close()
	}
}

// InvalidateAll drops every cached capability (asset tree changes).
func (r *Resolver) InvalidateAll() {
	if r == nil {
		return
	}
	r.mu.Lock()
	caps := r.conns
	r.conns = map[string]connector.Capability{}
	tunnels := r.tunnels
	r.tunnels = map[string]*tunnel{}
	r.mu.Unlock()
	for _, cap := range caps {
		scheduleClose(cap)
	}
	for _, t := range tunnels {
		t.close()
	}
}

// Close releases every cached capability (app exit).
func (r *Resolver) Close() {
	if r == nil {
		return
	}
	r.mu.Lock()
	caps := r.conns
	r.conns = map[string]connector.Capability{}
	tunnels := r.tunnels
	r.tunnels = map[string]*tunnel{}
	r.mu.Unlock()
	for _, cap := range caps {
		closeCapability(cap)
	}
	for _, t := range tunnels {
		t.close()
	}
}

func scheduleClose(cap connector.Capability) {
	if cap == nil {
		return
	}
	time.AfterFunc(capabilityCloseDelay, func() { closeCapability(cap) })
}

func closeCapability(cap connector.Capability) {
	if c, ok := cap.(io.Closer); ok && c != nil {
		_ = c.Close()
	}
}

// paramsDatabase 从资产专属参数取数据库名（mysql/postgres 的 database，sqlite 的 filePath）。
func paramsDatabase(params map[string]any) string {
	if v, ok := params["database"].(string); ok {
		return v
	}
	if v, ok := params["filePath"].(string); ok {
		return v
	}
	return ""
}

// trustHostKey 构造 SSH TOFU 回调：首次连接持久化主机密钥指纹，后续连接比对，
// 变更（可能遭中间人替换）返回错误拒绝连接。
func (r *Resolver) trustHostKey(hostID string) func(string) error {
	return func(fp string) error {
		cur, err := r.hosts.HostKeyFingerprint(hostID)
		if err != nil {
			return fmt.Errorf("读取主机密钥信任记录失败: %w", err)
		}
		if cur == "" {
			return r.hosts.SaveHostKeyFingerprint(hostID, fp)
		}
		if cur != fp {
			return fmt.Errorf("主机密钥已变更（%s → %s），可能遭中间人替换，已拒绝连接", cur, fp)
		}
		return nil
	}
}

// skipVerify 读取资产 params 的 WinRM 证书校验开关（缺省 false=校验证书）。
func (r *Resolver) skipVerify(meta *hoststore.HostMeta) bool {
	if v, ok := meta.Params["skipVerify"].(bool); ok {
		return v
	}
	return false
}
