package core

import (
	"fmt"
	"strings"

	"nextopsx/domain/dbexec"
	"nextopsx/service/backend"
	hoststore "nextopsx/store/hosts"
	"nextopsx/ui/state/redis"
)

// RedisKeysPageSize is how many keys one page of the key list shows.
const RedisKeysPageSize = redis.RedisKeysPageSize

// RedisDetail is the selected key's type, TTL and value.
type RedisDetail = redis.Detail

// RedisMetric is one server INFO metric.
type RedisMetric = redis.Metric

// RedisState is the Redis workbench state.
type RedisState = redis.State

type redisPageStart = redis.PageStart

type redisEnv struct{ a *State }

func (e redisEnv) Backend() *backend.Backend { return e.a.Backend }
func (e redisEnv) Post(fn func())            { e.a.Post(fn) }

func (a *State) bindRedis() { a.Redis.Bind(redisEnv{a}) }

// IsRedisProtocol reports whether a protocol is Redis.
func (a *State) IsRedisProtocol(protocol string) bool {
	return strings.EqualFold(protocol, "redis")
}

func redisDBLabel(n *hoststore.TreeNode) string {
	db := "0"
	if v, ok := n.Params["db"]; ok && fmt.Sprint(v) != "" {
		db = fmt.Sprint(v)
	}
	return n.Name + " · db" + db
}

// AttachRedis initializes the Redis workbench.
func (a *State) AttachRedis(n *hoststore.TreeNode) {
	if n == nil || n.NodeType != "host" || !a.IsRedisProtocol(n.Protocol) {
		return
	}
	label := redisDBLabel(n)
	if a.Redis.HostID == n.ID {
		a.Redis.HostName = n.Name
		a.Redis.DBLabel = label
		return
	}
	a.saveRedisActive()
	if st, ok := a.redisStates[n.ID]; ok {
		a.Redis = st
		a.Redis.HostName = n.Name
		a.Redis.DBLabel = label
		a.resumeRedisState()
		return
	}
	a.Redis = RedisState{
		HostID: n.ID, HostName: n.Name, DBLabel: label,
		Cursor: "0",
	}
	a.RedisRefreshKeys(true)
}

// EnsureRedis refreshes the Redis panel when it is re-entered.
func (a *State) EnsureRedis() {
	n := a.Selected
	if n == nil || !a.IsRedisProtocol(n.Protocol) {
		return
	}
	if a.Redis.HostID != n.ID {
		a.AttachRedis(n)
		return
	}
	if !a.Redis.KeysLoading {
		a.RedisRefreshKeys(true)
	}
	if a.Redis.MainTab == 1 {
		a.RedisLoadInfo()
	}
}

func (a *State) RedisReloadKeys() {
	a.bindRedis()
	a.Redis.ReloadKeys()
}
func (a *State) RedisRefreshKeys(reset bool) {
	a.bindRedis()
	a.Redis.RefreshKeys(reset)
}
func (a *State) RedisPrevPage()     { a.bindRedis(); a.Redis.PrevPage() }
func (a *State) RedisHasPrev() bool { return a.Redis.HasPrev() }
func (a *State) RedisNextPage()     { a.bindRedis(); a.Redis.NextPage() }
func (a *State) RedisHasNext() bool { return a.Redis.HasNext() }
func (a *State) RedisSearch()       { a.bindRedis(); a.Redis.Search() }
func (a *State) RedisSelectKey(key string) {
	a.bindRedis()
	a.Redis.SelectKey(key)
}
func (a *State) RedisOpenDelete()            { a.Redis.OpenDelete() }
func (a *State) RedisConfirmDelete()         { a.bindRedis(); a.Redis.ConfirmDelete() }
func (a *State) RedisOpenEditValue()         { a.Redis.OpenEditValue() }
func (a *State) RedisSaveValue()             { a.bindRedis(); a.Redis.SaveValue() }
func (a *State) RedisOpenTTL()               { a.Redis.OpenTTL() }
func (a *State) RedisSaveTTL()               { a.bindRedis(); a.Redis.SaveTTL() }
func (a *State) RedisLoadInfo()              { a.bindRedis(); a.Redis.LoadInfo() }
func (a *State) RedisRunCommand()            { a.bindRedis(); a.Redis.RunCommand() }
func (a *State) RedisPickHistory(cmd string) { a.Redis.PickHistory(cmd) }

// RedisQuote quotes a Redis argument.
func RedisQuote(s string) string { return redis.Quote(s) }

// RedisTTLText renders a TTL in human-readable form.
func RedisTTLText(ttl int64) string { return redis.TTLText(ttl) }

// Package-local test helpers.
type redisScanExecutor interface {
	ExecuteSQL(hostID, sqlText string) (*dbexec.Result, error)
}

func redisScanResult(res *dbexec.Result) (string, []string) {
	return redis.ScanResult(res)
}

func scanRedisKeysPage(exec redisScanExecutor, hostID string, start redisPageStart, pattern string, limit int) ([]string, string, []string, error) {
	return redis.ScanKeysPage(exec, hostID, start, pattern, limit)
}

func redisParseInfo(text string) []RedisMetric { return redis.ParseInfo(text) }
func redisTTLCommand(key string, seconds int64) string {
	return redis.TTLCommand(key, seconds)
}
func redisSetValueCommand(key, value string) string {
	return redis.SetValueCommand(key, value)
}
func redisScanCollection(typ string, res *dbexec.Result) (*dbexec.Result, bool, bool) {
	return redis.ScanCollection(typ, res)
}
func (a *State) recordRedisPageStart(page int, next string, pending []string) {
	a.Redis.RecordPageStart(page, next, pending)
}
