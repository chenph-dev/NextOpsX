package executor

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"nextopsx/domain/connector"
	"nextopsx/domain/sshexec"
	hoststore "nextopsx/store/hosts"
)

type stubAddr string

func (a stubAddr) Network() string { return "tcp" }
func (a stubAddr) String() string  { return string(a) }

type stubConn struct{}

func (stubConn) Read([]byte) (int, error)         { return 0, io.EOF }
func (stubConn) Write(b []byte) (int, error)      { return len(b), nil }
func (stubConn) Close() error                     { return nil }
func (stubConn) LocalAddr() net.Addr              { return stubAddr("local") }
func (stubConn) RemoteAddr() net.Addr             { return stubAddr("remote") }
func (stubConn) SetDeadline(time.Time) error      { return nil }
func (stubConn) SetReadDeadline(time.Time) error  { return nil }
func (stubConn) SetWriteDeadline(time.Time) error { return nil }

type fakeTunnelClient struct {
	mu     sync.Mutex
	addrs  []string
	closed bool
	err    error
	conn   net.Conn
}

func (f *fakeTunnelClient) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.addrs = append(f.addrs, network+" "+addr)
	if f.err != nil {
		return nil, f.err
	}
	if f.conn != nil {
		return f.conn, nil
	}
	return stubConn{}, nil
}

func (f *fakeTunnelClient) Close() error {
	f.mu.Lock()
	f.closed = true
	f.mu.Unlock()
	return nil
}

func (f *fakeTunnelClient) recorded() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.addrs...)
}

func saveTunnelTestHosts(t *testing.T, s *hoststore.HostsStore) (jumpID, mysqlID, redisID, esID string) {
	t.Helper()
	var err error
	jumpID, err = s.SaveHost(hoststore.HostInput{
		Name: "jump", Protocol: "ssh", Addr: "10.0.0.2", Port: 22,
		User: "ops", AuthType: "password", Secret: "jump-secret",
	})
	if err != nil {
		t.Fatalf("SaveHost(jump): %v", err)
	}
	mysqlID, err = s.SaveHost(hoststore.HostInput{
		Name: "db", Protocol: "mysql", Addr: "10.0.0.8", Port: 3306,
		User: "root", AuthType: "password", Secret: "db-secret",
		Params: map[string]any{"database": "app", "tunnelHostID": jumpID},
	})
	if err != nil {
		t.Fatalf("SaveHost(mysql): %v", err)
	}
	redisID, err = s.SaveHost(hoststore.HostInput{
		Name: "redis", Protocol: "redis", Addr: "10.0.0.7", Port: 6379,
		User: "default", AuthType: "password", Secret: "r",
		Params: map[string]any{"tunnelHostID": jumpID},
	})
	if err != nil {
		t.Fatalf("SaveHost(redis): %v", err)
	}
	esID, err = s.SaveHost(hoststore.HostInput{
		Name: "es", Protocol: "elasticsearch", Addr: "10.0.0.9", Port: 9200,
		User: "elastic", AuthType: "password", Secret: "e",
		Params: map[string]any{"tunnelHostID": jumpID},
	})
	if err != nil {
		t.Fatalf("SaveHost(es): %v", err)
	}
	return jumpID, mysqlID, redisID, esID
}

func TestTunnelDialerValidatesAndReusesJumpClient(t *testing.T) {
	app := openTestApp(t)
	s := hoststore.NewHostsStore(app)
	jumpID, _, _, _ := saveTunnelTestHosts(t, s)
	r := NewResolver(s)
	var (
		mu    sync.Mutex
		calls int
		host  sshexec.Host
	)
	fake := &fakeTunnelClient{}
	r.dialJump = func(ctx context.Context, h sshexec.Host) (tunnelClient, error) {
		mu.Lock()
		calls++
		host = h
		mu.Unlock()
		return fake, nil
	}
	dial, err := r.TunnelDialer(jumpID)
	if err != nil {
		t.Fatalf("TunnelDialer: %v", err)
	}
	conn, err := dial(context.Background(), "tcp", "10.0.0.8:3306")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	_ = conn.Close()
	if _, err := dial(context.Background(), "tcp", "10.0.0.8:3306"); err != nil {
		t.Fatalf("second dial: %v", err)
	}
	mu.Lock()
	gotCalls := calls
	gotHost := host
	mu.Unlock()
	if gotCalls != 1 {
		t.Fatalf("jump dialed %d times, want 1 (cached)", gotCalls)
	}
	if gotHost.Addr != "10.0.0.2" || gotHost.User != "ops" || gotHost.Secret != "jump-secret" {
		t.Fatalf("jump host = %+v", gotHost)
	}
	if got := fake.recorded(); len(got) != 2 || got[0] != "tcp 10.0.0.8:3306" {
		t.Fatalf("forwarded addrs = %v", got)
	}

	// Invalidating the jump host drops the cached client; next dial reconnects.
	r.Invalidate(jumpID)
	fake.mu.Lock()
	closed := fake.closed
	fake.mu.Unlock()
	if !closed {
		t.Fatal("Invalidate did not close the cached jump client")
	}
	if _, err := dial(context.Background(), "tcp", "10.0.0.8:3306"); err != nil {
		t.Fatalf("dial after invalidate: %v", err)
	}
	mu.Lock()
	gotCalls = calls
	mu.Unlock()
	if gotCalls != 2 {
		t.Fatalf("jump dialed %d times after invalidation, want 2", gotCalls)
	}
}

func TestTunnelDialerRejectsInvalidJumpHosts(t *testing.T) {
	app := openTestApp(t)
	s := hoststore.NewHostsStore(app)
	_, mysqlID, _, _ := saveTunnelTestHosts(t, s)
	r := NewResolver(s)

	if _, err := r.TunnelDialer("missing"); err == nil || !strings.Contains(err.Error(), "不存在") {
		t.Fatalf("missing jump error = %v", err)
	}
	if _, err := r.TunnelDialer(mysqlID); err == nil || !strings.Contains(err.Error(), "不是 SSH 资产") {
		t.Fatalf("non-SSH jump error = %v", err)
	}
}

func TestResolverTunnelDialErrorSurfaces(t *testing.T) {
	app := openTestApp(t)
	s := hoststore.NewHostsStore(app)
	_, mysqlID, redisID, esID := saveTunnelTestHosts(t, s)
	r := NewResolver(s)
	sentinel := errors.New("tunnel-dial-failed")
	fake := &fakeTunnelClient{err: sentinel}
	r.dialJump = func(ctx context.Context, h sshexec.Host) (tunnelClient, error) {
		if h.Addr != "10.0.0.2" {
			return nil, errors.New("unexpected jump " + h.Addr)
		}
		return fake, nil
	}
	ctx := context.Background()

	// DbFor (mysql driver path) dials through the tunnel to the real target.
	ex := r.DbFor(mysqlID)
	if ex == nil {
		t.Fatal("DbFor(mysql) returned nil")
	}
	if _, err := ex.Query(ctx, "SELECT 1"); err == nil || !strings.Contains(err.Error(), "tunnel-dial-failed") {
		t.Fatalf("mysql tunnel error = %v", err)
	}
	// ConnFor redis/es use the same dialer.
	for _, id := range []string{redisID, esID} {
		cap := r.ConnFor(id)
		ping, ok := cap.(connector.Pingable)
		if !ok {
			t.Fatalf("ConnFor(%s) is not Pingable: %T", id, cap)
		}
		if err := ping.Ping(ctx); err == nil || !strings.Contains(err.Error(), "tunnel-dial-failed") {
			t.Fatalf("ping %s tunnel error = %v", id, err)
		}
	}
	addrs := fake.recorded()
	want := []string{"tcp 10.0.0.8:3306", "tcp 10.0.0.7:6379", "tcp 10.0.0.9:9200"}
	if len(addrs) < len(want) {
		t.Fatalf("recorded addrs = %v", addrs)
	}
	for _, w := range want {
		found := false
		for _, a := range addrs {
			if a == w {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing dial %q in %v", w, addrs)
		}
	}
}

func TestResolverTunnelDialAllSQLDrivers(t *testing.T) {
	app := openTestApp(t)
	s := hoststore.NewHostsStore(app)
	jumpID, err := s.SaveHost(hoststore.HostInput{
		Name: "jump", Protocol: "ssh", Addr: "10.0.0.2", Port: 22,
		User: "ops", AuthType: "password", Secret: "x",
	})
	if err != nil {
		t.Fatalf("SaveHost(jump): %v", err)
	}
	cases := []struct {
		protocol string
		port     int
		addr     string
	}{
		{"postgres", 5432, "10.0.0.11:5432"},
		{"clickhouse", 9000, "10.0.0.12:9000"},
		{"sqlserver", 1433, "10.0.0.13:1433"},
	}
	r := NewResolver(s)
	sentinel := errors.New("tunnel-dial-failed")
	fake := &fakeTunnelClient{err: sentinel}
	r.dialJump = func(ctx context.Context, h sshexec.Host) (tunnelClient, error) { return fake, nil }
	for _, tc := range cases {
		id, err := s.SaveHost(hoststore.HostInput{
			Name: tc.protocol, Protocol: tc.protocol, Addr: strings.Split(tc.addr, ":")[0], Port: tc.port,
			User: "u", AuthType: "password", Secret: "p",
			Params: map[string]any{"database": "app", "tunnelHostID": jumpID},
		})
		if err != nil {
			t.Fatalf("SaveHost(%s): %v", tc.protocol, err)
		}
		ex := r.DbFor(id)
		if ex == nil {
			t.Fatalf("DbFor(%s) returned nil", tc.protocol)
		}
		if _, err := ex.Query(context.Background(), "SELECT 1"); err == nil || !strings.Contains(err.Error(), "tunnel-dial-failed") {
			t.Fatalf("%s tunnel error = %v", tc.protocol, err)
		}
		found := false
		for _, a := range fake.recorded() {
			if a == "tcp "+tc.addr {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s dial not recorded: %v", tc.protocol, fake.recorded())
		}
	}
}
