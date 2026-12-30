// Package redis holds the Redis workbench state and actions.
package redis

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"nextopsx/domain/dbexec"
	"nextopsx/i18n"
	"nextopsx/service/backend"
)

// redisPreviewLimit caps collection previews (list/hash/set/zset).
const redisPreviewLimit = 200

// RedisKeysPageSize is how many keys one page of the key list shows.
const RedisKeysPageSize = 20

// redisScanStepsLimit stops a page load from chasing a sparse MATCH through
// many SCAN round trips; the page then shows what it found so far.
const redisScanStepsLimit = 100

// PageStart is where a page's SCAN begins: a cursor plus keys that
// overflowed the previous page. Done means the scan already reached its
// end, so only Pending is left.
type PageStart struct {
	Cursor  string
	Pending []string
	Done    bool
}

// Detail is the selected key's type, TTL and value.
type Detail struct {
	Key       string
	Type      string
	TTL       int64
	TTLKnown  bool
	Truncated bool
	Result    *dbexec.Result
	Loading   bool
	Err       string
}

// Metric is one server INFO metric.
type Metric struct {
	Name  string
	Value string
}

// State is the Redis workbench state.
type State struct {
	HostID   string
	HostName string
	DBLabel  string

	Keys        []string
	KeysLoaded  bool
	Cursor      string
	Pattern     string
	ScanPattern string
	KeysLoading bool
	KeysErr     string
	// Page is the zero-based key page shown; pageStarts records where
	// each loaded page's scan starts.
	Page       int
	PageStarts []PageStart

	SelectedKey string
	Detail      Detail

	MainTab     int
	Info        []Metric
	InfoLoading bool
	InfoErr     string

	Command        string
	CommandResult  *dbexec.Result
	CommandErr     string
	CommandRunning bool
	CommandHistory []string
	HistoryOpen    bool

	DetailGrid  ui.ListState
	CommandGrid ui.ListState

	EditOpen  bool
	EditKey   string
	EditValue string

	TTLOpen  bool
	TTLKey   string
	TTLValue string

	ConfirmDeleteKey string

	Notice string
	Err    string

	keySeq    uint64
	detailSeq uint64
	infoSeq   uint64
	cmdSeq    uint64
	env       Env
}

// redisInfoKeys lists the INFO fields shown in the server tab, in order.
var InfoKeys = []string{
	"redis_version", "redis_mode", "os", "uptime_in_seconds",
	"connected_clients", "used_memory", "used_memory_human",
	"used_memory_peak_human", "total_commands_processed",
	"keyspace_hits", "keyspace_misses", "expired_keys", "evicted_keys",
	"total_net_input_bytes", "total_net_output_bytes",
}

// Env is the host State surface the Redis panel needs.
type Env interface {
	Backend() *backend.Backend
	Post(fn func())
}

// Bind sets the host environment for subsequent actions.
func (s *State) Bind(env Env) { s.env = env }

// ReloadKeys reloads the current page without dropping a selection.
func (s *State) ReloadKeys() {
	if s.KeysLoading || len(s.PageStarts) == 0 {
		return
	}
	s.loadKeysPage(s.Page)
}

// RefreshKeys restarts at the first page, or moves to the next page.
func (s *State) RefreshKeys(reset bool) {
	if reset {
		s.resetKeys(true)
		return
	}
	s.NextPage()
}

func (s *State) resetKeys(clearSelection bool) {
	hostID := s.HostID
	if hostID == "" {
		return
	}
	// A SCAN cursor is only valid with the MATCH argument it was created
	// with. Keep the pattern used for this scan separately from the
	// editable search box.
	s.ScanPattern = strings.TrimSpace(s.Pattern)
	s.Page = 0
	s.PageStarts = []PageStart{{Cursor: "0"}}
	s.Cursor = "0"
	s.Keys = nil
	s.KeysErr = ""
	s.Err = ""
	s.Notice = ""
	if clearSelection {
		s.SelectedKey = ""
		s.Detail = Detail{}
	}
	s.loadKeysPage(0)
}

// loadKeysPage collects up to RedisKeysPageSize keys from where page
// starts, keeping any extra keys for the next page.
func (s *State) loadKeysPage(page int) {
	if page < 0 || page >= len(s.PageStarts) {
		return
	}
	hostID := s.HostID
	if hostID == "" {
		return
	}
	start := s.PageStarts[page]
	pattern := s.ScanPattern
	s.keySeq++
	seq := s.keySeq
	s.KeysLoading = true
	s.KeysLoaded = false
	s.KeysErr = ""
	s.Err = ""
	s.Notice = ""
	s.Page = page
	b := s.env.Backend()
	if b == nil {
		s.KeysLoading = false
		s.KeysErr = i18n.T("redis.error.backendUninitialized")
		return
	}
	go func() {
		keys, next, pending, err := ScanKeysPage(
			b.DB, hostID, start, pattern, RedisKeysPageSize)
		s.env.Post(func() {
			if hostID != s.HostID || seq != s.keySeq {
				return
			}
			s.KeysLoading = false
			if err != nil {
				s.KeysErr = i18n.Tf("redis.error.scanFailed", err.Error())
				return
			}
			s.Keys = keys
			s.KeysLoaded = true
			s.Cursor = next
			s.RecordPageStart(page, next, pending)
		})
	}()
}

// recordPageStart remembers where the next page starts and drops any
// pages recorded beyond it.
func (s *State) RecordPageStart(page int, next string, pending []string) {
	if next == "0" && len(pending) == 0 {
		if page+1 < len(s.PageStarts) {
			s.PageStarts = s.PageStarts[:page+1]
		}
		return
	}
	start := PageStart{Cursor: next, Pending: pending, Done: next == "0"}
	if page+1 < len(s.PageStarts) {
		s.PageStarts[page+1] = start
		s.PageStarts = s.PageStarts[:page+2]
		return
	}
	s.PageStarts = append(s.PageStarts, start)
}

// PrevPage shows the page before the current one.
func (s *State) PrevPage() {
	if s.KeysLoading || s.Page <= 0 {
		return
	}
	s.loadKeysPage(s.Page - 1)
}

// HasPrev reports whether a page before the current one exists.
func (s *State) HasPrev() bool { return s.Page > 0 }

// NextPage shows the page after the current one.
func (s *State) NextPage() {
	if s.KeysLoading || !s.HasNext() {
		return
	}
	s.loadKeysPage(s.Page + 1)
}

// HasNext reports whether a page after the current one exists.
func (s *State) HasNext() bool {
	return s.Page+1 < len(s.PageStarts)
}

// Search restarts the scan with the current pattern.
func (s *State) Search() { s.RefreshKeys(true) }

// SelectKey loads a key's type, TTL and value.
func (s *State) SelectKey(key string) {
	hostID := s.HostID
	if hostID == "" || key == "" {
		return
	}
	s.SelectedKey = key
	s.detailSeq++
	seq := s.detailSeq
	s.Detail = Detail{Key: key, Loading: true}
	s.EditOpen = false
	s.TTLOpen = false
	if s.env.Backend() == nil {
		s.Detail.Loading = false
		s.Detail.Err = i18n.T("redis.error.backendUninitialized")
		return
	}
	b := s.env.Backend()
	go func() {
		typeRes, err := b.DB.ExecuteSQL(hostID, "TYPE "+Quote(key))
		if err != nil {
			s.postDetail(hostID, seq, Detail{Key: key, Err: err.Error()})
			return
		}
		typ := strings.ToLower(FirstCell(typeRes))
		if typ == "" {
			typ = "string"
		}
		detail := Detail{Key: key, Type: typ}
		if ttlRes, terr := b.DB.ExecuteSQL(hostID, "TTL "+Quote(key)); terr == nil {
			if ttl, perr := strconv.ParseInt(FirstCell(ttlRes), 10, 64); perr == nil {
				detail.TTL = ttl
				detail.TTLKnown = true
			}
		}

		// Collections are previews, capped so a huge list/hash/set cannot
		// allocate unbounded memory. HSCAN/SSCAN also return a cursor used
		// to report truncation.
		limit := redisPreviewLimit
		var valueCmd string
		switch typ {
		case "hash":
			valueCmd = fmt.Sprintf("HSCAN %s 0 COUNT %d", Quote(key), limit)
		case "list":
			valueCmd = fmt.Sprintf("LRANGE %s 0 %d", Quote(key), limit-1)
		case "set":
			valueCmd = fmt.Sprintf("SSCAN %s 0 COUNT %d", Quote(key), limit)
		case "zset":
			valueCmd = fmt.Sprintf("ZRANGE %s 0 %d WITHSCORES", Quote(key), limit-1)
		case "string":
			valueCmd = "GET " + Quote(key)
		}
		if valueCmd != "" {
			if res, verr := b.DB.ExecuteSQL(hostID, valueCmd); verr != nil {
				detail.Err = verr.Error()
			} else if typ == "hash" || typ == "set" {
				if parsed, truncated, ok := ScanCollection(typ, res); ok {
					detail.Result = parsed
					detail.Truncated = truncated
				} else {
					detail.Result = res
				}
			} else {
				detail.Result = res
				if typ == "list" && len(res.Rows) >= limit {
					detail.Truncated = true
				}
				if typ == "zset" && len(res.Rows) >= limit*2 {
					detail.Truncated = true
				}
			}
		}
		s.postDetail(hostID, seq, detail)
	}()
}

func (s *State) postDetail(hostID string, seq uint64, d Detail) {
	s.env.Post(func() {
		if hostID != s.HostID || seq != s.detailSeq {
			return
		}
		s.Detail = d
	})
}

// OpenDelete confirms deleting the selected key.
func (s *State) OpenDelete() {
	if s.SelectedKey == "" {
		return
	}
	s.ConfirmDeleteKey = s.SelectedKey
}

// ConfirmDelete deletes the confirmed key.
func (s *State) ConfirmDelete() {
	key := s.ConfirmDeleteKey
	hostID := s.HostID
	if key == "" || hostID == "" || s.env.Backend() == nil {
		return
	}
	s.Err = ""
	b := s.env.Backend()
	go func() {
		_, err := b.DB.ExecuteSQL(hostID, "DEL "+Quote(key))
		s.env.Post(func() {
			if hostID != s.HostID {
				return
			}
			if err != nil {
				s.Err = i18n.Tf("redis.error.deleteFailed", err.Error())
				return
			}
			s.ConfirmDeleteKey = ""
			if s.SelectedKey == key {
				s.SelectedKey = ""
				s.Detail = Detail{}
			}
			s.ReloadKeys()
			s.Notice = i18n.Tf("redis.notice.deleted", key)
		})
	}()
}

// OpenEditValue opens the string value editor.
func (s *State) OpenEditValue() {
	d := s.Detail
	if d.Type != "string" || d.Key == "" || d.Loading {
		return
	}
	s.EditKey = d.Key
	s.EditValue = ""
	if d.Result != nil && len(d.Result.Rows) > 0 && len(d.Result.Rows[0]) > 0 {
		s.EditValue = fmt.Sprint(d.Result.Rows[0][0])
	}
	s.EditOpen = true
}

// SaveValue applies the string editor.
func (s *State) SaveValue() {
	key, value := s.EditKey, s.EditValue
	hostID := s.HostID
	if key == "" || hostID == "" || s.env.Backend() == nil {
		return
	}
	s.Err = ""
	b := s.env.Backend()
	go func() {
		_, err := b.DB.ExecuteSQL(hostID, SetValueCommand(key, value))
		s.env.Post(func() {
			if hostID != s.HostID {
				return
			}
			if err != nil {
				s.Err = i18n.Tf("redis.error.saveFailed", err.Error())
				return
			}
			s.EditOpen = false
			s.Notice = i18n.Tf("redis.notice.saved", key)
			if s.SelectedKey == key {
				s.SelectKey(key)
			}
		})
	}()
}

// OpenTTL opens the TTL editor.
func (s *State) OpenTTL() {
	d := s.Detail
	if d.Key == "" || d.Loading || d.Type == "" {
		s.Err = i18n.T("redis.error.keyNotReady")
		return
	}
	s.TTLKey = d.Key
	s.TTLValue = ""
	if d.TTLKnown {
		s.TTLValue = strconv.FormatInt(d.TTL, 10)
	}
	s.TTLOpen = true
}

// SaveTTL applies the TTL editor.
func (s *State) SaveTTL() {
	key := s.TTLKey
	hostID := s.HostID
	seconds, err := strconv.ParseInt(strings.TrimSpace(s.TTLValue), 10, 64)
	if err != nil {
		s.Err = i18n.T("redis.error.ttlNotInteger")
		return
	}
	if seconds == 0 {
		s.Err = i18n.T("redis.error.ttlZero")
		return
	}
	if key == "" || hostID == "" || s.env.Backend() == nil {
		return
	}
	s.Err = ""
	b := s.env.Backend()
	go func() {
		_, err := b.DB.ExecuteSQL(hostID, TTLCommand(key, seconds))
		s.env.Post(func() {
			if hostID != s.HostID {
				return
			}
			if err != nil {
				s.Err = i18n.Tf("redis.error.ttlFailed", err.Error())
				return
			}
			s.TTLOpen = false
			s.Notice = i18n.Tf("redis.notice.ttlUpdated", key)
			if s.SelectedKey == key {
				s.SelectKey(key)
			}
		})
	}()
}

// LoadInfo refreshes the server INFO tab.
func (s *State) LoadInfo() {
	hostID := s.HostID
	if hostID == "" {
		return
	}
	s.infoSeq++
	seq := s.infoSeq
	s.InfoLoading = true
	s.InfoErr = ""
	if s.env.Backend() == nil {
		s.InfoLoading = false
		s.InfoErr = i18n.T("redis.error.backendUninitialized")
		return
	}
	b := s.env.Backend()
	go func() {
		res, err := b.DB.ExecuteSQL(hostID, "INFO")
		s.env.Post(func() {
			if hostID != s.HostID || seq != s.infoSeq {
				return
			}
			s.InfoLoading = false
			if err != nil {
				s.InfoErr = i18n.Tf("redis.error.infoFailed", err.Error())
				return
			}
			s.Info = ParseInfo(FirstCell(res))
		})
	}()
}

// RunCommand executes the command terminal input.
func (s *State) RunCommand() {
	cmd := strings.TrimSpace(s.Command)
	hostID := s.HostID
	if cmd == "" || hostID == "" || s.CommandRunning {
		return
	}
	s.Command = ""
	s.cmdSeq++
	seq := s.cmdSeq
	s.CommandRunning = true
	s.CommandErr = ""
	s.CommandResult = nil
	if s.env.Backend() == nil {
		s.CommandRunning = false
		s.CommandErr = i18n.T("redis.error.backendUninitialized")
		return
	}
	b := s.env.Backend()
	go func() {
		res, err := b.DB.ExecuteSQL(hostID, cmd)
		s.env.Post(func() {
			if hostID != s.HostID || seq != s.cmdSeq {
				return
			}
			s.CommandRunning = false
			if err != nil {
				s.CommandErr = err.Error()
			} else {
				s.CommandResult = res
			}
			s.CommandHistory = append([]string{cmd},
				firstNStrings(s.CommandHistory, 49)...)
		})
	}()
}

// PickHistory puts a past command back in the input.
func (s *State) PickHistory(cmd string) {
	s.Command = cmd
	s.HistoryOpen = false
}

// SetValueCommand preserves an existing TTL; plain SET would remove it.
func SetValueCommand(key, value string) string {
	return "SET " + Quote(key) + " " + Quote(value) + " KEEPTTL"
}

// ScanCollection turns HSCAN/SSCAN replies into a key/value or
// index/value table and reports whether the returned cursor has more.
func ScanCollection(typ string, res *dbexec.Result) (*dbexec.Result, bool, bool) {
	if res == nil || len(res.Rows) < 2 || len(res.Rows[0]) < 2 || len(res.Rows[1]) < 2 {
		return res, false, false
	}
	cursor := fmt.Sprint(res.Rows[0][1])
	var flat []any
	switch v := res.Rows[1][1].(type) {
	case []any:
		flat = v
	case []string:
		flat = make([]any, len(v))
		for i := range v {
			flat[i] = v[i]
		}
	default:
		return res, false, false
	}
	out := &dbexec.Result{}
	if typ == "hash" {
		out.Columns = []string{"key", "value"}
		for i := 0; i+1 < len(flat); i += 2 {
			out.Rows = append(out.Rows, []any{flat[i], flat[i+1]})
		}
	} else {
		out.Columns = []string{"index", "value"}
		for i, item := range flat {
			out.Rows = append(out.Rows, []any{i + 1, item})
		}
	}
	return out, cursor != "0", true
}

// Quote quotes a key, pattern or value for parseCommand.
func Quote(s string) string {
	return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
}

// TTLCommand expires a key, or removes its expiry with PERSIST when
// seconds is negative (-1 in the UI means "permanent"; EXPIRE -1 would
// delete the key instead).
func TTLCommand(key string, seconds int64) string {
	if seconds < 0 {
		return "PERSIST " + Quote(key)
	}
	return fmt.Sprintf("EXPIRE %s %d", Quote(key), seconds)
}

// TTLText renders a TTL in seconds.
func TTLText(ttl int64) string {
	switch ttl {
	case -1:
		return i18n.T("redis.ttl.permanent")
	case -2:
		return i18n.T("redis.ttl.missing")
	default:
		return strconv.FormatInt(ttl, 10) + "s"
	}
}

func FirstCell(res *dbexec.Result) string {
	if res == nil || len(res.Rows) == 0 || len(res.Rows[0]) == 0 {
		return ""
	}
	return fmt.Sprint(res.Rows[0][0])
}

// ScanResult parses SCAN's [[index,cursor],[index,[keys]]] shape.
// redisScanExecutor is what ScanKeysPage needs from the backend.
type redisScanExecutor interface {
	ExecuteSQL(hostID, sqlText string) (*dbexec.Result, error)
}

// ScanKeysPage collects up to limit keys from start, following SCAN
// cursors. Keys beyond limit come back as pending, with next as the cursor
// that follows the whole batch, so the next page starts exactly there.
func ScanKeysPage(exec redisScanExecutor, hostID string, start PageStart, pattern string, limit int) (keys []string, next string, pending []string, err error) {
	if limit <= 0 {
		return nil, "0", nil, nil
	}
	seen := make(map[string]bool, limit)
	take := func(items []string) {
		for _, key := range items {
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			if len(keys) < limit {
				keys = append(keys, key)
				continue
			}
			pending = append(pending, key)
		}
	}
	take(start.Pending)
	if len(keys) >= limit || start.Done {
		return keys, start.Cursor, pending, nil
	}
	cursor := start.Cursor
	if cursor == "" {
		cursor = "0"
	}
	// The first step may start from cursor "0"; after that, "0" means the
	// scan has ended.
	for step := 0; len(keys) < limit; step++ {
		if step >= redisScanStepsLimit || (step > 0 && cursor == "0") {
			break
		}
		res, serr := exec.ExecuteSQL(hostID,
			ScanCommand(cursor, pattern, limit-len(keys)))
		if serr != nil {
			return keys, cursor, pending, serr
		}
		var batch []string
		cursor, batch = ScanResult(res)
		take(batch)
	}
	return keys, cursor, pending, nil
}

func ScanCommand(cursor, pattern string, count int) string {
	if count < 1 {
		count = 1
	}
	cmd := "SCAN " + cursor
	if pattern != "" {
		cmd += " MATCH " + Quote(pattern)
	}
	cmd += " COUNT " + strconv.Itoa(count)
	return cmd
}

func ScanResult(res *dbexec.Result) (cursor string, keys []string) {
	cursor = "0"
	if res == nil {
		return cursor, nil
	}
	if len(res.Rows) > 0 && len(res.Rows[0]) > 1 {
		cursor = fmt.Sprint(res.Rows[0][1])
	}
	if len(res.Rows) > 1 && len(res.Rows[1]) > 1 {
		switch v := res.Rows[1][1].(type) {
		case []string:
			keys = v
		case []any:
			for _, item := range v {
				keys = append(keys, fmt.Sprint(item))
			}
		default:
			if v != nil {
				keys = []string{fmt.Sprint(v)}
			}
		}
	}
	return cursor, keys
}

func ParseInfo(text string) []Metric {
	values := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if i := strings.IndexByte(line, ':'); i > 0 {
			values[line[:i]] = line[i+1:]
		}
	}
	out := make([]Metric, 0, len(InfoKeys))
	for _, k := range InfoKeys {
		if v, ok := values[k]; ok {
			out = append(out, Metric{Name: k, Value: v})
		}
	}
	return out
}

func firstNStrings(s []string, n int) []string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
