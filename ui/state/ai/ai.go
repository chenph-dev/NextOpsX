// Package ai holds the ops assistant panel state: conversations, streaming
// events, approvals, provider switching and per-turn context snapshots.
package ai

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"nextopsx/agent/session"
	"nextopsx/domain/dbexec"
	"nextopsx/i18n"
	"nextopsx/service/backend"
	configstore "nextopsx/store/config"
	convstore "nextopsx/store/conversations"
	hoststore "nextopsx/store/hosts"
	dbpkg "nextopsx/ui/state/db"
	"nextopsx/ui/state/winrm"
)

// Env is the host State surface the AI panel needs.
type Env interface {
	Backend() *backend.Backend
	Post(fn func())
	Selected() *hoststore.TreeNode
	Node(hostID string) *hoststore.TreeNode
	Notify(title, body string)
	TerminalFor(hostID string) *terminal.Terminal
	DB() *dbpkg.State
	WinRM() *winrm.State
}

// Bind sets the host environment for subsequent actions.
func (s *State) Bind(env Env) { s.env = env }

// AI 审批状态（与后端落库的 approval_status 一致）。
const (
	AIStatusPending  = "pending"
	AIStatusApproved = "approved"
	AIStatusRejected = "rejected"
	AIStatusAuto     = "auto"
	AIStatusPlan     = "plan"
)

// CommandSuggestion 是模型提议执行的一条命令（审批卡数据）。
type CommandSuggestion struct {
	Command      string `json:"command"`
	Why          string `json:"why"`
	Risk         string `json:"risk"`
	AssessedRisk string `json:"assessedRisk"`
}

// PlanSuggestion 是模型提交的执行计划（create_plan）。
type PlanSuggestion struct {
	Goal  string   `json:"goal"`
	Steps []string `json:"steps"`
}

// aiTurnSnapshot keeps a non-active session's live UI state, so switching
// conversations or assets does not lose a pending approval or error.
type aiTurnSnapshot struct {
	Streaming      string
	PendingCommand *CommandSuggestion
	CommandStatus  string
	CommandDraft   string
	CommandEditing bool
	CommandConfirm bool
	PendingPlan    *PlanSuggestion
	PlanStatus     string
	State          string
	Err            string
	ErrCancelled   bool
	RunningCommand string
	RunningPlan    bool
	RunStartedAt   time.Time
	RunOutput      string
}

// AIState 是智能运维面板的状态。视图只读取它，动作方法写它。
type State struct {
	HostID    string
	SessionID string

	Conversations []convstore.Conversation
	Messages      []convstore.Message
	Streaming     string

	PendingCommand *CommandSuggestion
	CommandStatus  string
	CommandDraft   string
	CommandEditing bool
	CommandConfirm bool
	PendingPlan    *PlanSuggestion
	PlanStatus     string

	State        string
	Err          string
	ErrCancelled bool

	RunningCommand string
	RunningPlan    bool
	RunStartedAt   time.Time
	RunOutput      string

	Input      string
	Configured bool
	Loading    bool

	// 当前对话使用的供应商（运行时；编辑草稿在 SettingsState）。
	Providers      []configstore.AIProvider
	ProviderID     string
	ProviderName   string
	ProviderChoice string // 绑定给供应商下拉框，切换后回写后端
	Model          string

	// 历史会话弹层
	HistoryOpen   bool
	RenameID      string
	RenameTitle   string
	DeleteConfirm string

	// 用于折叠工具输出块：消息 ID → 是否展开。
	ToolOpen map[string]bool

	// Scroll 保持消息区的滚动位置；靠近底部时自动跟随新消息。
	Scroll ui.ScrollState

	attachSeq    uint64
	resyncSeq    uint64
	commandEpoch uint64
	planEpoch    uint64
	providerSeq  uint64 // 使过期的供应商读取失效
	switching    bool   // 供应商切换请求在途（串行写入，保证最后一次选择生效）
	switchTarget string // 最新的切换目标
	localSeq     int
	approveBusy  bool

	snapshots map[string]*aiTurnSnapshot
	env       Env
}

// Busy reports whether a turn is generating or running a command.
func (s *State) Busy() bool {
	return s.State == session.StateThinking || s.State == session.StateRunning
}

// InputDisabled reports whether the composer must be disabled.
func (s *State) InputDisabled() bool {
	return !s.Configured || s.Busy() || s.State == session.StateAwaitingApproval
}

// SelectedProtocol returns the selected asset's protocol, defaulting to ssh.
func (s *State) SelectedProtocol() string {
	if s.env.Selected() == nil || s.env.Selected().Protocol == "" {
		return "ssh"
	}
	return s.env.Selected().Protocol
}

// attachAI loads (and lazily creates) the AI conversation for a host.
func (s *State) attachAI(hostID string) {
	s.saveAISnapshot()
	s.attachSeq++
	seq := s.attachSeq
	host := hostID
	s.resetAIForHost(host)
	if s.env.Backend() == nil {
		s.Loading = false
		return
	}
	b := s.env.Backend()
	go func() {
		sid, err := b.AI.EnsureAISession(host)
		var msgs []convstore.Message
		var prov configstore.AIProvider
		provOK := false
		if err == nil {
			msgs, _ = b.AI.LoadAIMessages(sid)
			if p, perr := b.AI.ProviderForConversation(sid); perr == nil {
				prov, provOK = p, true
			}
		}
		convs, convErr := b.AI.ListAIConversations(host)
		providers, providersErr := b.AI.ListAIProviders()
		s.env.Post(func() {
			if seq != s.attachSeq {
				return
			}
			s.Loading = false
			if convErr == nil {
				s.Conversations = convs
			}
			if providersErr == nil {
				s.Providers = providers
			}
			s.providerSeq++
			s.applyAIProvider(prov, provOK)
			if err != nil {
				s.Err = i18n.Tf("ai.error.openSessionFailed", err.Error())
				return
			}
			s.SessionID = sid
			s.restoreAISnapshot(sid)
			s.Messages = msgs
		})
	}()
}

func (s *State) resetAIForHost(hostID string) {
	s.HostID = hostID
	s.SessionID = ""
	s.Conversations = nil
	s.Messages = nil
	s.Streaming = ""
	s.PendingCommand = nil
	s.CommandStatus = ""
	s.CommandDraft = ""
	s.CommandEditing = false
	s.CommandConfirm = false
	s.PendingPlan = nil
	s.PlanStatus = ""
	s.State = ""
	s.Err = ""
	s.ErrCancelled = false
	s.RunningCommand = ""
	s.RunningPlan = false
	s.RunStartedAt = time.Time{}
	s.RunOutput = ""
	s.Input = ""
	s.Loading = true
	s.HistoryOpen = false
	s.RenameID = ""
	s.RenameTitle = ""
	s.DeleteConfirm = ""
	s.ToolOpen = map[string]bool{}
	s.approveBusy = false
	s.Scroll.Y = 0
	s.Scroll.MaxY = 0
	// 供应商信息随会话异步加载；先清空，避免短暂显示上一个资产的供应商。
	s.providerSeq++
	s.Providers = nil
	s.ProviderID = ""
	s.ProviderName = ""
	s.ProviderChoice = ""
	s.switchTarget = ""
	s.switching = false
	s.Model = ""
	s.Configured = false
}

// HandleAIEvent is the backend's AI event sink. Events arrive on worker
// goroutines, so they are republished to the UI thread.
func (s *State) HandleAIEvent(sessionID, event string, data any) {
	s.env.Post(func() {
		s.applyAIEvent(sessionID, event, data)
	})
}

func (s *State) applyAIEvent(sessionID, event string, data any) {
	if sessionID == "" {
		return
	}
	if sessionID != s.SessionID {
		s.applyAIEventSnapshot(sessionID, event, data)
		return
	}
	switch event {
	case "ai:text":
		var p struct {
			Delta string `json:"delta"`
		}
		if decodeAIEvent(data, &p) && p.Delta != "" {
			s.Streaming += p.Delta
		}
	case "ai:command":
		var p CommandSuggestion
		if decodeAIEvent(data, &p) {
			s.commandEpoch++
			s.PendingCommand = &p
			s.CommandStatus = AIStatusPending
			s.CommandDraft = p.Command
			s.CommandEditing = false
			s.CommandConfirm = false
			s.Streaming = ""
		}
	case "ai:plan":
		var p PlanSuggestion
		if decodeAIEvent(data, &p) {
			s.planEpoch++
			s.PendingPlan = &p
			s.PlanStatus = AIStatusPending
			s.Streaming = ""
		}
	case "run:auto":
		var p struct {
			Command string `json:"command"`
			Plan    bool   `json:"plan"`
		}
		if decodeAIEvent(data, &p) {
			s.RunningCommand = p.Command
			s.RunningPlan = p.Plan
			s.RunStartedAt = time.Now()
			s.RunOutput = ""
		}
	case "run:start":
		// run:auto 之后紧跟 run:start；这里不能清除 RunningPlan。
		var p struct {
			Command string `json:"command"`
		}
		if decodeAIEvent(data, &p) {
			s.RunningCommand = p.Command
			s.RunStartedAt = time.Now()
			s.RunOutput = ""
		}
	case "run:output":
		var p struct {
			Delta string `json:"delta"`
		}
		if decodeAIEvent(data, &p) && p.Delta != "" {
			s.RunOutput += p.Delta
		}
	case "run:result":
		s.RunningCommand = ""
		s.RunningPlan = false
		s.RunStartedAt = time.Time{}
		s.RunOutput = ""
		s.resyncAI(sessionID)
	case "ai:error":
		var p struct {
			Message   string `json:"message"`
			Cancelled bool   `json:"cancelled"`
		}
		if decodeAIEvent(data, &p) {
			s.Err = p.Message
			s.ErrCancelled = p.Cancelled
			s.Streaming = ""
		}
	case "session:state":
		if st, ok := data.(string); ok {
			prev := s.State
			s.State = st
			if st == session.StateIdle {
				if prev == session.StateThinking || prev == session.StateRunning {
					s.notifyAITurnEnded()
				}
				s.resyncAI(sessionID)
			}
		}
	}
	s.saveAISnapshot()
}

// notifyAITurnEnded reports a finished turn. Cancellations are the user's own
// doing and stay silent; failures say so instead of claiming a reply.
func (s *State) notifyAITurnEnded() {
	s.notifyTurnResult(s.Err, s.ErrCancelled, s.HostID)
}

// notifyTurnResult reports a finished turn. Cancellations are the user's own
// doing and stay silent; failures say so instead of claiming a reply.
func (s *State) notifyTurnResult(errMsg string, cancelled bool, hostID string) {
	if cancelled {
		return
	}
	host := ""
	if n := s.env.Node(hostID); n != nil {
		host = n.Name
	}
	switch {
	case errMsg != "":
		body := errMsg
		if host != "" {
			body = i18n.Tf("ai.notify.hostBody", host, body)
		}
		s.env.Notify(i18n.T("ai.notify.errorTitle"), body)
	case host != "":
		s.env.Notify(i18n.T("ai.notify.doneTitle"), i18n.Tf("ai.notify.hostDone", host))
	default:
		s.env.Notify(i18n.T("ai.notify.doneTitle"), i18n.T("ai.notify.backgroundDone"))
	}
}

// saveAISnapshot copies the active session's live state for a later switch.
func (s *State) saveAISnapshot() {
	sid := s.SessionID
	if sid == "" {
		return
	}
	if s.snapshots == nil {
		s.snapshots = map[string]*aiTurnSnapshot{}
	}
	snap := &aiTurnSnapshot{
		Streaming:      s.Streaming,
		CommandStatus:  s.CommandStatus,
		CommandDraft:   s.CommandDraft,
		CommandEditing: s.CommandEditing,
		CommandConfirm: s.CommandConfirm,
		PlanStatus:     s.PlanStatus,
		State:          s.State,
		Err:            s.Err,
		ErrCancelled:   s.ErrCancelled,
		RunningCommand: s.RunningCommand,
		RunningPlan:    s.RunningPlan,
		RunStartedAt:   s.RunStartedAt,
		RunOutput:      s.RunOutput,
	}
	if s.PendingCommand != nil {
		c := *s.PendingCommand
		snap.PendingCommand = &c
	}
	if s.PendingPlan != nil {
		p := *s.PendingPlan
		p.Steps = append([]string(nil), p.Steps...)
		snap.PendingPlan = &p
	}
	s.snapshots[sid] = snap
}

// restoreAISnapshot loads a session's live state into the active fields.
func (s *State) restoreAISnapshot(sid string) {
	snap := s.snapshots[sid]
	if snap == nil {
		s.Streaming = ""
		s.PendingCommand = nil
		s.CommandStatus = ""
		s.CommandDraft = ""
		s.CommandEditing = false
		s.CommandConfirm = false
		s.PendingPlan = nil
		s.PlanStatus = ""
		s.State = ""
		s.Err = ""
		s.ErrCancelled = false
		s.RunningCommand = ""
		s.RunningPlan = false
		s.RunStartedAt = time.Time{}
		s.RunOutput = ""
		return
	}
	s.Streaming = snap.Streaming
	s.CommandStatus = snap.CommandStatus
	s.CommandDraft = snap.CommandDraft
	s.CommandEditing = snap.CommandEditing
	s.CommandConfirm = snap.CommandConfirm
	s.PlanStatus = snap.PlanStatus
	s.State = snap.State
	s.Err = snap.Err
	s.ErrCancelled = snap.ErrCancelled
	s.RunningCommand = snap.RunningCommand
	s.RunningPlan = snap.RunningPlan
	s.RunStartedAt = snap.RunStartedAt
	s.RunOutput = snap.RunOutput
	s.PendingCommand = nil
	if snap.PendingCommand != nil {
		c := *snap.PendingCommand
		s.PendingCommand = &c
	}
	s.PendingPlan = nil
	if snap.PendingPlan != nil {
		p := *snap.PendingPlan
		p.Steps = append([]string(nil), p.Steps...)
		s.PendingPlan = &p
	}
}

// applyAIEventSnapshot records events of a session that is not on screen.
func (s *State) applyAIEventSnapshot(sessionID, event string, data any) {
	if s.snapshots == nil {
		s.snapshots = map[string]*aiTurnSnapshot{}
	}
	snap := s.snapshots[sessionID]
	if snap == nil {
		snap = &aiTurnSnapshot{}
		s.snapshots[sessionID] = snap
	}
	switch event {
	case "ai:text":
		var p struct {
			Delta string `json:"delta"`
		}
		if decodeAIEvent(data, &p) && p.Delta != "" {
			snap.Streaming += p.Delta
		}
	case "ai:command":
		var p CommandSuggestion
		if decodeAIEvent(data, &p) {
			snap.PendingCommand = &p
			snap.CommandStatus = AIStatusPending
			snap.CommandDraft = p.Command
			snap.CommandEditing = false
			snap.CommandConfirm = false
			snap.Streaming = ""
		}
	case "ai:plan":
		var p PlanSuggestion
		if decodeAIEvent(data, &p) {
			snap.PendingPlan = &p
			snap.PlanStatus = AIStatusPending
			snap.Streaming = ""
		}
	case "run:auto":
		var p struct {
			Command string `json:"command"`
			Plan    bool   `json:"plan"`
		}
		if decodeAIEvent(data, &p) {
			snap.RunningCommand = p.Command
			snap.RunningPlan = p.Plan
			snap.RunStartedAt = time.Now()
			snap.RunOutput = ""
		}
	case "run:start":
		var p struct {
			Command string `json:"command"`
		}
		if decodeAIEvent(data, &p) {
			snap.RunningCommand = p.Command
			snap.RunStartedAt = time.Now()
			snap.RunOutput = ""
		}
	case "run:output":
		var p struct {
			Delta string `json:"delta"`
		}
		if decodeAIEvent(data, &p) && p.Delta != "" {
			snap.RunOutput += p.Delta
		}
	case "run:result":
		snap.RunningCommand = ""
		snap.RunningPlan = false
		snap.RunStartedAt = time.Time{}
		snap.RunOutput = ""
	case "ai:error":
		var p struct {
			Message   string `json:"message"`
			Cancelled bool   `json:"cancelled"`
		}
		if decodeAIEvent(data, &p) {
			snap.Err = p.Message
			snap.ErrCancelled = p.Cancelled
			snap.Streaming = ""
		}
	case "session:state":
		if st, ok := data.(string); ok {
			prev := snap.State
			snap.State = st
			if st == session.StateIdle &&
				(prev == session.StateThinking || prev == session.StateRunning) {
				s.notifyTurnResult(snap.Err, snap.ErrCancelled, "")
			}
		}
	}
}

func decodeAIEvent(data any, out any) bool {
	b, err := json.Marshal(data)
	if err != nil {
		return false
	}
	return json.Unmarshal(b, out) == nil
}

// resyncAI reloads persisted messages and conversation titles. The DB is
// the source of truth after each completed step; live streaming and
// approval cards are cleared only when no newer command proposal arrived
// while loading.
func (s *State) resyncAI(sessionID string) {
	s.resyncSeq++
	seq := s.resyncSeq
	epoch := s.commandEpoch
	planEpoch := s.planEpoch
	host := s.HostID
	if s.env.Backend() == nil {
		return
	}
	b := s.env.Backend()
	go func() {
		msgs, err := b.AI.LoadAIMessages(sessionID)
		if err != nil {
			return
		}
		convs, _ := b.AI.ListAIConversations(host)
		s.env.Post(func() {
			if seq != s.resyncSeq || sessionID != s.SessionID {
				return
			}
			s.Messages = msgs
			s.Streaming = ""
			s.RunningCommand = ""
			s.RunningPlan = false
			s.RunStartedAt = time.Time{}
			s.RunOutput = ""
			// Keep approval cards while the backend still waits for a
			// decision; they are the only interactive UI for that state.
			if epoch == s.commandEpoch && s.State != session.StateAwaitingApproval {
				s.PendingCommand = nil
				s.CommandStatus = ""
				s.CommandDraft = ""
				s.CommandEditing = false
				s.CommandConfirm = false
			}
			if planEpoch == s.planEpoch && s.State != session.StateAwaitingApproval {
				s.PendingPlan = nil
				s.PlanStatus = ""
			}
			if convs != nil {
				s.Conversations = convs
			}
			s.saveAISnapshot()
		})
	}()
}

// SendAIMessage sends the composer text (or a slash command).
func (s *State) SendAIMessage() {
	text := strings.TrimSpace(s.Input)
	if text == "" {
		return
	}
	switch text {
	case "/clear":
		s.Input = ""
		s.ClearAIConversation()
		return
	case "/new":
		s.Input = ""
		s.NewAIConversation()
		return
	}
	if s.SessionID == "" || s.InputDisabled() {
		return
	}
	s.Input = ""
	s.Streaming = ""
	s.Err = ""
	s.ErrCancelled = false

	sid := s.SessionID
	s.localSeq++
	localID := fmt.Sprintf("local-%d-%d", time.Now().UnixNano(), s.localSeq)
	s.Messages = append(s.Messages, convstore.Message{
		ID: localID, SessionID: sid, Role: "user", Content: text,
		Ts: time.Now().Unix(),
	})
	// Optimistically show the turn as running so a second send cannot slip
	// in before the backend's first state event.
	s.State = session.StateThinking
	s.saveAISnapshot()
	if s.env.Backend() == nil {
		s.State = session.StateIdle
		return
	}
	// Snapshot the asset's terminal and panel context on the UI thread;
	// the background turn must not read UI-owned state concurrently.
	turnCtx := session.TurnContext{
		Terminal: s.aiTerminalContext(s.HostID),
		Panel:    s.aiPanelContext(s.HostID),
	}
	b := s.env.Backend()
	go func() {
		if err := b.AI.SendAIMessageWithContext(sid, text, turnCtx); err != nil {
			s.env.Post(func() {
				if sid != s.SessionID {
					return
				}
				s.Messages = removeAIMessage(s.Messages, localID)
				s.Err = i18n.Tf("ai.error.sendFailed", err.Error())
				s.ErrCancelled = false
				// Some pre-flight failures return before emitting a state
				// event; without this the composer would stay disabled.
				s.State = session.StateIdle
				s.saveAISnapshot()
			})
		}
	}()
}

func removeAIMessage(msgs []convstore.Message, id string) []convstore.Message {
	out := msgs[:0]
	for _, m := range msgs {
		if m.ID != id {
			out = append(out, m)
		}
	}
	return out
}

// ApproveAICommand approves the pending command with the (possibly edited) draft.
func (s *State) ApproveAICommand() {
	if s.PendingCommand == nil || s.CommandStatus != AIStatusPending || s.approveBusy {
		return
	}
	cmd := strings.TrimSpace(s.CommandDraft)
	if cmd == "" {
		cmd = s.PendingCommand.Command
	}
	s.approveBusy = true
	s.CommandStatus = AIStatusApproved
	s.CommandEditing = false
	s.saveAISnapshot()
	sid := s.SessionID
	if s.env.Backend() == nil {
		s.approveBusy = false
		return
	}
	b := s.env.Backend()
	go func() {
		err := b.AI.ApproveAICommand(sid, cmd)
		s.env.Post(func() {
			s.approveBusy = false
			if err != nil && sid == s.SessionID {
				s.CommandStatus = AIStatusPending
				s.Err = i18n.Tf("ai.error.approveFailed", err.Error())
				s.saveAISnapshot()
			}
		})
	}()
}

// RejectAICommand rejects the pending command.
func (s *State) RejectAICommand() {
	if s.PendingCommand == nil || s.CommandStatus != AIStatusPending || s.approveBusy {
		return
	}
	s.approveBusy = true
	s.CommandStatus = AIStatusRejected
	s.saveAISnapshot()
	sid := s.SessionID
	if s.env.Backend() == nil {
		s.approveBusy = false
		return
	}
	b := s.env.Backend()
	go func() {
		err := b.AI.RejectAICommand(sid)
		s.env.Post(func() {
			s.approveBusy = false
			if err != nil && sid == s.SessionID {
				s.CommandStatus = AIStatusPending
				s.Err = i18n.Tf("ai.error.rejectFailed", err.Error())
				s.saveAISnapshot()
			}
		})
	}()
}

// ApproveAIPlan approves the pending plan.
func (s *State) ApproveAIPlan() {
	if s.PendingPlan == nil || s.PlanStatus != AIStatusPending || s.approveBusy {
		return
	}
	s.approveBusy = true
	s.PlanStatus = AIStatusApproved
	s.saveAISnapshot()
	sid := s.SessionID
	if s.env.Backend() == nil {
		s.approveBusy = false
		return
	}
	b := s.env.Backend()
	go func() {
		err := b.AI.ApproveAIPlan(sid)
		s.env.Post(func() {
			s.approveBusy = false
			if err != nil && sid == s.SessionID {
				s.PlanStatus = AIStatusPending
				s.Err = i18n.Tf("ai.error.approvePlanFailed", err.Error())
				s.saveAISnapshot()
			}
		})
	}()
}

// RejectAIPlan rejects the pending plan.
func (s *State) RejectAIPlan() {
	if s.PendingPlan == nil || s.PlanStatus != AIStatusPending || s.approveBusy {
		return
	}
	s.approveBusy = true
	s.PlanStatus = AIStatusRejected
	s.saveAISnapshot()
	sid := s.SessionID
	if s.env.Backend() == nil {
		s.approveBusy = false
		return
	}
	b := s.env.Backend()
	go func() {
		err := b.AI.RejectAIPlan(sid)
		s.env.Post(func() {
			s.approveBusy = false
			if err != nil && sid == s.SessionID {
				s.PlanStatus = AIStatusPending
				s.Err = i18n.Tf("ai.error.rejectPlanFailed", err.Error())
				s.saveAISnapshot()
			}
		})
	}()
}

// CancelAIRun cancels the running turn.
func (s *State) CancelAIRun() {
	sid := s.SessionID
	if sid == "" || s.env.Backend() == nil {
		return
	}
	b := s.env.Backend()
	go func() {
		if err := b.AI.CancelAIRun(sid); err != nil {
			s.env.Post(func() {
				if sid == s.SessionID {
					s.Err = i18n.Tf("ai.error.cancelFailed", err.Error())
				}
			})
		}
	}()
}

// ClearAIConversation removes all messages of the active conversation.
func (s *State) ClearAIConversation() {
	sid := s.SessionID
	if sid == "" || s.env.Backend() == nil {
		return
	}
	b := s.env.Backend()
	go func() {
		err := b.AI.ClearAIMessages(sid)
		s.env.Post(func() {
			if sid != s.SessionID {
				return
			}
			if err != nil {
				s.Err = i18n.Tf("ai.error.clearFailed", err.Error())
				return
			}
			s.Messages = nil
			s.Streaming = ""
			s.PendingCommand = nil
			s.CommandStatus = ""
			s.CommandDraft = ""
			s.PendingPlan = nil
			s.PlanStatus = ""
			s.Err = ""
			s.RunningCommand = ""
			s.RunningPlan = false
			s.RunOutput = ""
			s.saveAISnapshot()
		})
	}()
}

// NewAIConversation creates and switches to a fresh conversation.
func (s *State) NewAIConversation() {
	s.saveAISnapshot()
	host := s.HostID
	if host == "" || s.env.Backend() == nil {
		return
	}
	b := s.env.Backend()
	go func() {
		sid, err := b.AI.NewAISession(host, i18n.T("ai.conversation.defaultTitle"))
		convs, _ := b.AI.ListAIConversations(host)
		var prov configstore.AIProvider
		var provErr error
		if err == nil {
			prov, provErr = b.AI.ProviderForConversation(sid)
		}
		s.env.Post(func() {
			if host != s.HostID {
				return
			}
			if err != nil {
				s.Err = i18n.Tf("ai.error.newConversationFailed", err.Error())
				return
			}
			s.providerSeq++
			s.applyAIProvider(prov, provErr == nil)
			s.SessionID = sid
			s.Messages = nil
			s.Streaming = ""
			s.PendingCommand = nil
			s.CommandStatus = ""
			s.CommandDraft = ""
			s.PendingPlan = nil
			s.PlanStatus = ""
			s.State = ""
			s.Err = ""
			s.RunningCommand = ""
			s.RunningPlan = false
			s.RunOutput = ""
			if convs != nil {
				s.Conversations = convs
			}
			s.HistoryOpen = false
		})
	}()
}

// SwitchAIConversation opens a conversation from the history list.
func (s *State) SwitchAIConversation(sid string) {
	if sid == "" || sid == s.SessionID {
		s.HistoryOpen = false
		return
	}
	s.saveAISnapshot()
	s.SessionID = sid
	s.Messages = nil
	s.RefreshProviderContext()
	s.restoreAISnapshot(sid)
	s.HistoryOpen = false
	s.RenameID = ""
	s.DeleteConfirm = ""
	s.resyncAI(sid)
}

// DeleteAIConversation deletes a conversation; if it is the active one,
// the newest remaining conversation is attached instead.
func (s *State) DeleteAIConversation(sid string) {
	host := s.HostID
	if sid == "" || s.env.Backend() == nil {
		return
	}
	b := s.env.Backend()
	go func() {
		err := b.AI.DeleteAIConversation(sid)
		s.env.Post(func() {
			if host != s.HostID {
				return
			}
			if err != nil {
				s.Err = i18n.Tf("ai.error.deleteConversationFailed", err.Error())
				return
			}
			s.DeleteConfirm = ""
			delete(s.snapshots, sid)
			if sid == s.SessionID {
				// Clear first so attachAI's save cannot resurrect the
				// snapshot of the conversation just deleted.
				s.SessionID = ""
				s.attachAI(host)
				return
			}
			s.refreshAIConversations(host)
		})
	}()
}

// refreshAIConversations reloads the history list without touching the
// active conversation.
func (s *State) refreshAIConversations(host string) {
	if s.env.Backend() == nil {
		return
	}
	b := s.env.Backend()
	seq := s.attachSeq
	go func() {
		convs, err := b.AI.ListAIConversations(host)
		if err != nil {
			return
		}
		s.env.Post(func() {
			if host != s.HostID || seq != s.attachSeq {
				return
			}
			s.Conversations = convs
		})
	}()
}

// RenameAIConversation changes a conversation title.
func (s *State) RenameAIConversation(sid, title string) {
	host := s.HostID
	title = strings.TrimSpace(title)
	if sid == "" || title == "" || s.env.Backend() == nil {
		return
	}
	b := s.env.Backend()
	go func() {
		err := b.AI.RenameAIConversation(sid, title)
		convs, _ := b.AI.ListAIConversations(host)
		s.env.Post(func() {
			if host != s.HostID {
				return
			}
			if err != nil {
				s.Err = i18n.Tf("ai.error.renameFailed", err.Error())
				return
			}
			s.RenameID = ""
			s.RenameTitle = ""
			if convs != nil {
				s.Conversations = convs
			}
		})
	}()
}

// ToggleToolOutput folds or unfolds a tool output block.
func (s *State) ToggleToolOutput(messageID string) {
	if s.ToolOpen == nil {
		s.ToolOpen = map[string]bool{}
	}
	s.ToolOpen[messageID] = !s.ToolOpen[messageID]
}

// applyAIProvider writes the provider a conversation resolves to into the AI
// panel's runtime state.
func (s *State) applyAIProvider(p configstore.AIProvider, ok bool) {
	if !ok {
		s.ProviderID = ""
		s.ProviderName = ""
		s.ProviderChoice = ""
		s.switchTarget = ""
		s.Model = ""
		s.Configured = false
		return
	}
	s.ProviderID = p.ID
	s.ProviderName = p.Name
	s.ProviderChoice = p.ID
	s.switchTarget = p.ID
	s.Model = p.Model
	s.Configured = p.Model != ""
}

// providerByID finds a provider in the loaded list.
func (s *State) providerByID(id string) (configstore.AIProvider, bool) {
	for _, p := range s.Providers {
		if p.ID == id {
			return p, true
		}
	}
	return configstore.AIProvider{}, false
}

// SwitchAIProvider changes the provider used by the current conversation.
// The next message rebuilds the model graph; while a turn is running or an
// approval is pending the choice is ignored.
//
// Writes are serialized: while a switch is in flight the latest choice is
// kept as switchTarget, and the completion handler issues another write when
// the target moved. This keeps the DB on the last choice even if the user
// clicks several providers quickly.
func (s *State) SwitchAIProvider(id string) {
	sid := s.SessionID
	if s.env.Backend() == nil || sid == "" || id == "" || id == s.ProviderID {
		s.ProviderChoice = s.ProviderID
		return
	}
	if s.Busy() || s.State == session.StateAwaitingApproval {
		s.ProviderChoice = s.ProviderID
		return
	}
	picked, found := s.providerByID(id)
	if !found {
		s.ProviderChoice = s.ProviderID
		return
	}
	prev := configstore.AIProvider{ID: s.ProviderID, Name: s.ProviderName, Model: s.Model}
	s.providerSeq++
	s.applyAIProvider(picked, true)
	s.Err = ""
	if s.switching {
		return
	}
	s.runAISwitch(sid, prev)
}

// runAISwitch persists the latest switch target, then checks whether the user
// moved the target while the write was in flight.
func (s *State) runAISwitch(sid string, prev configstore.AIProvider) {
	s.switching = true
	target := s.switchTarget
	b := s.env.Backend()
	go func() {
		err := b.AI.SetConversationAIProvider(sid, target)
		var authoritative configstore.AIProvider
		var authErr error
		if err != nil {
			authoritative, authErr = b.AI.ProviderForConversation(sid)
		}
		s.env.Post(func() {
			if s.SessionID != sid {
				return
			}
			s.switching = false
			next := s.switchTarget
			if err != nil {
				// 回落到后端保存的权威值，但用户在此期间选择的新目标优先。
				if authErr == nil {
					s.applyAIProvider(authoritative, true)
				} else {
					s.applyAIProvider(prev, prev.ID != "")
				}
				if next != target && next != "" {
					if p, ok := s.providerByID(next); ok {
						s.applyAIProvider(p, true)
						s.runAISwitch(sid, prev)
					}
				} else {
					s.Err = i18n.Tf("settings.err.switchProviderFailed", err.Error())
				}
				return
			}
			if next != target && next != "" {
				s.runAISwitch(sid, prev)
			}
		})
	}()
}

// Context limits keep each turn's prompt small: only recent terminal lines,
// a bounded SQL statement and a sample of the latest result rows.
const (
	aiTerminalMaxLines   = 40
	aiTerminalMaxRunes   = 3000
	aiSQLMaxRunes        = 1500
	aiResultMaxRows      = 20
	aiResultRowMaxRunes  = 400
	aiResultColumnMax    = 800
	aiPanelErrorMaxRunes = 500
	aiPanelContextMax    = 4000
)

// aiTerminalContext returns the recent terminal output of the asset: the
// SSH terminal scrollback when one is open, or the WinRM console lines.
func (s *State) aiTerminalContext(hostID string) string {
	if hostID == "" {
		return ""
	}
	if term := s.env.TerminalFor(hostID); term != nil {
		if text := tailLines(term.Text(), aiTerminalMaxLines); text != "" {
			return tailRunes(text, aiTerminalMaxRunes)
		}
	}
	if w := s.env.WinRM(); w != nil && w.HostID == hostID && len(w.Lines) > 0 {
		lines := make([]string, 0, len(w.Lines))
		for _, l := range w.Lines {
			switch l.Stream {
			case "cmd":
				lines = append(lines, "PS> "+l.Text)
			case "stderr", "error":
				lines = append(lines, "! "+l.Text)
			default:
				lines = append(lines, l.Text)
			}
		}
		text := tailLines(strings.Join(lines, "\n"), aiTerminalMaxLines)
		return tailRunes(text, aiTerminalMaxRunes)
	}
	return ""
}

// aiPanelContext summarizes the current database workbench state (SQL,
// last error and a sample of the latest result) for the asset's AI turn.
func (s *State) aiPanelContext(hostID string) string {
	if hostID == "" || s.env.DB() == nil || s.env.DB().HostID != hostID {
		return ""
	}
	var b strings.Builder
	protocol := s.env.DB().Protocol
	target := ""
	if n := s.env.Node(hostID); n != nil {
		if n.Protocol != "" {
			protocol = n.Protocol
		}
		if p := n.Params; p != nil {
			if v, ok := p["database"].(string); ok && v != "" {
				target = v
			} else if v, ok := p["filePath"].(string); ok && v != "" {
				target = v
			}
		}
	}
	b.WriteString("数据库面板：\n")
	if protocol != "" {
		fmt.Fprintf(&b, "- 协议：%s\n", protocol)
	}
	if target != "" {
		fmt.Fprintf(&b, "- 目标：%s\n", target)
	}
	if s.env.DB().Err != "" {
		fmt.Fprintf(&b, "- 面板错误：%s\n", headRunes(oneLine(s.env.DB().Err), aiPanelErrorMaxRunes))
	}
	tab := s.env.DB().ActiveTab()
	if tab == nil {
		return headRunes(strings.TrimSpace(b.String()), aiPanelContextMax)
	}
	if tab.Kind == dbpkg.DBTabTable && tab.TableName != "" {
		fmt.Fprintf(&b, "- 当前表：%s\n", tab.TableName)
	}
	if tab.Kind == dbpkg.DBTabQuery && tab.Editor != nil {
		if sqlText := strings.TrimSpace(tab.Editor.Buffer.String()); sqlText != "" {
			fmt.Fprintf(&b, "- 当前 SQL：\n%s\n", headRunes(sqlText, aiSQLMaxRunes))
		}
	}
	if tab.Running {
		b.WriteString("- 查询正在执行\n")
	}
	if tab.Err != "" {
		fmt.Fprintf(&b, "- 最近一次错误：%s\n", headRunes(oneLine(tab.Err), aiPanelErrorMaxRunes))
	}
	if tab.Result != nil && !tab.Running {
		fmt.Fprintf(&b, "- 最近一次结果：%d 行，%d 列", len(tab.Result.Rows), len(tab.Result.Columns))
		if tab.DurationMS > 0 {
			fmt.Fprintf(&b, "（%dms）", tab.DurationMS)
		}
		b.WriteString("\n")
		if tab.Result.Truncated {
			b.WriteString("- 结果已按服务端上限截断\n")
		}
		if len(tab.Result.Columns) > 0 {
			fmt.Fprintf(&b, "- 列：%s\n",
				headRunes(strings.Join(tab.Result.Columns, " | "), aiResultColumnMax))
		}
		if rows := len(tab.Result.Rows); rows > 0 && len(tab.Result.Columns) > 0 {
			n := min(rows, aiResultMaxRows)
			fmt.Fprintf(&b, "- 结果样例行（前 %d 行）：\n", n)
			for i := 0; i < n; i++ {
				row := tab.Result.Rows[i]
				cells := make([]string, len(tab.Result.Columns))
				for j := range cells {
					cell := "NULL"
					if j < len(row) && row[j] != nil {
						cell = oneLine(dbexec.CellText(row[j]))
					}
					cells[j] = cell
				}
				fmt.Fprintf(&b, "  %s\n", headRunes(strings.Join(cells, " | "), aiResultRowMaxRunes))
			}
			if rows > n {
				fmt.Fprintf(&b, "  … 其余 %d 行省略\n", rows-n)
			}
		}
	}
	return headRunes(strings.TrimSpace(b.String()), aiPanelContextMax)
}

func oneLine(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.ReplaceAll(s, "\r", " ")
}

// tailLines keeps at most max trailing non-trailing-blank lines, trimming
// trailing spaces on each line.
func tailLines(text string, max int) string {
	text = strings.TrimRight(text, "\r\n")
	if text == "" {
		return ""
	}
	lines := strings.Split(text, "\n")
	clean := lines[:0]
	for _, line := range lines {
		clean = append(clean, strings.TrimRight(line, " \t\r"))
	}
	lines = clean
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		return ""
	}
	if max > 0 && len(lines) > max {
		lines = lines[len(lines)-max:]
	}
	return strings.Join(lines, "\n")
}

func tailRunes(s string, max int) string {
	if max <= 0 {
		return s
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return "…（前文已截断）\n" + string(r[len(r)-max:])
}

func headRunes(s string, max int) string {
	if max <= 0 {
		return s
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…（已截断）"
}

// RefreshProviderContext re-reads the current conversation's provider after
// the provider list changed (delete, default switch, model edit).
func (s *State) RefreshProviderContext() {
	sid := s.SessionID
	if sid == "" || s.env.Backend() == nil {
		return
	}
	s.providerSeq++
	seq := s.providerSeq
	b := s.env.Backend()
	go func() {
		prov, provErr := b.AI.ProviderForConversation(sid)
		list, listErr := b.AI.ListAIProviders()
		s.env.Post(func() {
			if s.SessionID != sid || seq != s.providerSeq {
				return
			}
			if listErr == nil {
				s.Providers = list
			}
			if !s.switching {
				s.applyAIProvider(prov, provErr == nil)
			}
		})
	}()
}

// Attach loads or creates the AI conversation for a host.
func (s *State) Attach(hostID string) { s.attachAI(hostID) }

// ResetForHost clears AI state before loading another asset's conversation.
func (s *State) ResetForHost(hostID string) { s.resetAIForHost(hostID) }
