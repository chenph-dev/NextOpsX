package ai

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/plugins/terminal"

	"nextopsx/agent/session"
	"nextopsx/service/backend"
	hoststore "nextopsx/store/hosts"
	dbpkg "nextopsx/ui/state/db"
	"nextopsx/ui/state/winrm"
)

type testEnv struct {
	backend  *backend.Backend
	selected *hoststore.TreeNode
	roots    []hoststore.TreeNode
	notify   func(title, body string)
	db       *dbpkg.State
	winrm    *winrm.State
	term     *terminal.Terminal
}

func (e *testEnv) Backend() *backend.Backend     { return e.backend }
func (e *testEnv) Post(fn func())                { fn() }
func (e *testEnv) Selected() *hoststore.TreeNode { return e.selected }
func (e *testEnv) Node(hostID string) *hoststore.TreeNode {
	for i := range e.roots {
		if e.roots[i].ID == hostID {
			return &e.roots[i]
		}
	}
	return nil
}
func (e *testEnv) Notify(title, body string) {
	if e.notify != nil {
		e.notify(title, body)
	}
}
func (e *testEnv) TerminalFor(hostID string) *terminal.Terminal {
	if e.term != nil {
		return e.term
	}
	return nil
}
func (e *testEnv) DB() *dbpkg.State    { return e.db }
func (e *testEnv) WinRM() *winrm.State { return e.winrm }

func newAIState() (*State, *testEnv) {
	env := &testEnv{}
	a := &State{}
	a.Bind(env)
	return a, env
}

func TestAITurnEndNotifies(t *testing.T) {
	a, env := newAIState()
	_ = env
	a.SessionID = "s1"
	var got [][2]string
	env.notify = func(title, body string) { got = append(got, [2]string{title, body}) }

	a.State = session.StateThinking
	a.applyAIEvent("s1", "session:state", session.StateIdle)
	if len(got) != 1 || got[0][0] != "智能运维完成" {
		t.Fatalf("done notification = %v", got)
	}

	got = nil
	a.Err = "boom"
	a.State = session.StateRunning
	a.applyAIEvent("s1", "session:state", session.StateIdle)
	if len(got) != 1 || got[0][0] != "智能运维出错" || !strings.Contains(got[0][1], "boom") {
		t.Fatalf("error notification = %v", got)
	}

	got = nil
	a.Err = ""
	a.ErrCancelled = true
	a.State = session.StateThinking
	a.applyAIEvent("s1", "session:state", session.StateIdle)
	if len(got) != 0 {
		t.Fatalf("cancelled turn should stay silent: %v", got)
	}
}

func TestAIBackgroundTurnNotifies(t *testing.T) {
	a, env := newAIState()
	_ = env
	a.SessionID = "active"
	var got [][2]string
	env.notify = func(title, body string) { got = append(got, [2]string{title, body}) }

	a.applyAIEvent("bg", "session:state", session.StateThinking)
	a.applyAIEvent("bg", "session:state", session.StateIdle)
	if len(got) != 1 || got[0][0] != "智能运维完成" {
		t.Fatalf("background notification = %v", got)
	}
}

func TestAIEventsUpdateState(t *testing.T) {
	a, env := newAIState()
	_ = env
	a.SessionID = "s1"
	a.Configured = true
	a.State = session.StateThinking

	// Events for other sessions are ignored.
	a.HandleAIEvent("other", "ai:text", map[string]any{"delta": "no"})
	if a.Streaming != "" {
		t.Fatalf("event leaked across sessions: %q", a.Streaming)
	}

	a.HandleAIEvent("s1", "ai:text", map[string]any{"delta": "Hel"})
	a.HandleAIEvent("s1", "ai:text", map[string]any{"delta": "lo"})
	if a.Streaming != "Hello" {
		t.Fatalf("streaming = %q, want Hello", a.Streaming)
	}

	a.HandleAIEvent("s1", "ai:command", map[string]any{
		"command": "df -h", "why": "check disk", "assessedRisk": "low",
	})
	if a.PendingCommand == nil || a.PendingCommand.Command != "df -h" {
		t.Fatalf("pending command = %+v", a.PendingCommand)
	}
	if a.CommandStatus != AIStatusPending || a.CommandDraft != "df -h" {
		t.Fatalf("command status/draft = %q/%q", a.CommandStatus, a.CommandDraft)
	}
	if a.Streaming != "" {
		t.Fatalf("streaming should reset when a command is proposed: %q", a.Streaming)
	}

	a.HandleAIEvent("s1", "session:state", session.StateAwaitingApproval)
	if a.State != session.StateAwaitingApproval {
		t.Fatalf("state = %q", a.State)
	}

	a.HandleAIEvent("s1", "run:start", map[string]any{"command": "df -h"})
	a.HandleAIEvent("s1", "run:output", map[string]any{"delta": "/dev 10G"})
	if a.RunningCommand != "df -h" || a.RunOutput != "/dev 10G" {
		t.Fatalf("running = %q output = %q", a.RunningCommand, a.RunOutput)
	}

	a.HandleAIEvent("s1", "ai:plan", PlanSuggestion{Goal: "inspect", Steps: []string{"a", "b"}})
	if a.PendingPlan == nil || a.PendingPlan.Goal != "inspect" || a.PlanStatus != AIStatusPending {
		t.Fatalf("pending plan = %+v status = %q", a.PendingPlan, a.PlanStatus)
	}

	a.HandleAIEvent("s1", "ai:error", map[string]any{"message": "cancelled", "cancelled": true})
	if a.Err != "cancelled" || !a.ErrCancelled {
		t.Fatalf("error = %q cancelled = %v", a.Err, a.ErrCancelled)
	}

	a.HandleAIEvent("s1", "session:state", session.StateIdle)
	if a.State != session.StateIdle {
		t.Fatalf("state = %q, want Idle", a.State)
	}
}

func TestAIRunningPlanEvent(t *testing.T) {
	a, env := newAIState()
	_ = env
	a.SessionID = "s1"

	a.HandleAIEvent("s1", "run:auto", map[string]any{
		"command": "systemctl restart nginx", "plan": true,
	})
	if !a.RunningPlan {
		t.Fatal("run:auto{plan:true} 应设置计划执行标记")
	}
	a.HandleAIEvent("s1", "run:start", map[string]any{"command": "systemctl restart nginx"})
	if !a.RunningPlan {
		t.Fatal("run:start 不应清除计划执行标记")
	}
	a.HandleAIEvent("s1", "run:result", map[string]any{})
	if a.RunningPlan {
		t.Fatal("run:result 应清除计划执行标记")
	}

	// 只读自动放行不带 plan，不应误标为计划执行。
	a.HandleAIEvent("s1", "run:auto", map[string]any{"command": "ls"})
	if a.RunningPlan {
		t.Fatal("普通自动放行不应设置计划执行标记")
	}
}

func TestAISnapshotKeepsRunningPlan(t *testing.T) {
	a, env := newAIState()
	_ = env
	a.SessionID = "s1"
	a.RunningCommand = "systemctl restart nginx"
	a.RunningPlan = true
	a.saveAISnapshot()

	a.RunningCommand = ""
	a.RunningPlan = false
	a.restoreAISnapshot("s1")

	if a.RunningCommand != "systemctl restart nginx" || !a.RunningPlan {
		t.Fatalf("snapshot 未保留计划执行状态: cmds=%q plan=%v",
			a.RunningCommand, a.RunningPlan)
	}
}

func TestAIApprovalActions(t *testing.T) {
	a, env := newAIState()
	_ = env
	a.SessionID = "s1"
	a.PendingCommand = &CommandSuggestion{Command: "ls"}
	a.CommandStatus = AIStatusPending
	a.CommandDraft = "ls -la"
	a.ApproveAICommand()
	if a.CommandStatus != AIStatusApproved {
		t.Fatalf("command status = %q", a.CommandStatus)
	}

	a.PendingCommand = &CommandSuggestion{Command: "rm -rf /tmp/x"}
	a.CommandStatus = AIStatusPending
	a.RejectAICommand()
	if a.CommandStatus != AIStatusRejected {
		t.Fatalf("command status = %q", a.CommandStatus)
	}

	a.PendingPlan = &PlanSuggestion{Goal: "g", Steps: []string{"s"}}
	a.PlanStatus = AIStatusPending
	a.ApproveAIPlan()
	if a.PlanStatus != AIStatusApproved {
		t.Fatalf("plan status = %q", a.PlanStatus)
	}

	a.PendingPlan = &PlanSuggestion{Goal: "g2"}
	a.PlanStatus = AIStatusPending
	a.RejectAIPlan()
	if a.PlanStatus != AIStatusRejected {
		t.Fatalf("plan status = %q", a.PlanStatus)
	}
}

func TestSendMessageAndSlashCommands(t *testing.T) {
	a, env := newAIState()
	_ = env
	a.HostID = "h1"
	a.SessionID = "s1"
	a.Configured = true
	a.Input = "hello"
	a.SendAIMessage()
	if a.Input != "" {
		t.Fatalf("input = %q, want cleared", a.Input)
	}
	if len(a.Messages) != 1 || a.Messages[0].Role != "user" || a.Messages[0].Content != "hello" {
		t.Fatalf("messages = %+v", a.Messages)
	}

	a.Input = "/clear"
	a.SendAIMessage()
	if a.Input != "" {
		t.Fatalf("slash command left input = %q", a.Input)
	}
	a.Input = "/new"
	a.SendAIMessage()
	if a.Input != "" {
		t.Fatalf("slash command left input = %q", a.Input)
	}
}

func TestAttachAIWithoutBackend(t *testing.T) {
	a, env := newAIState()
	_ = env
	a.attachAI("h1")
	if a.HostID != "h1" || a.Loading {
		t.Fatalf("host = %q loading = %v", a.HostID, a.Loading)
	}
	env.selected = nil
	if got := a.SelectedProtocol(); got != "ssh" {
		t.Fatalf("protocol = %q, want ssh", got)
	}
}

func TestAIConversationSwitchKeepsPendingApproval(t *testing.T) {
	a, env := newAIState()
	_ = env
	a.SessionID = "s1"
	a.Configured = true
	a.State = session.StateAwaitingApproval
	a.Streaming = "partial"
	a.PendingCommand = &CommandSuggestion{Command: "rm -rf /tmp/x", Why: "cleanup"}
	a.CommandStatus = AIStatusPending
	a.CommandDraft = "rm -rf /tmp/x"

	a.SwitchAIConversation("s2")
	if a.PendingCommand != nil || a.State != "" {
		t.Fatalf("new conversation inherited state: %+v", a)
	}

	a.SwitchAIConversation("s1")
	if a.PendingCommand == nil || a.PendingCommand.Command != "rm -rf /tmp/x" {
		t.Fatalf("pending command lost: %+v", a.PendingCommand)
	}
	if a.CommandStatus != AIStatusPending || a.CommandDraft != "rm -rf /tmp/x" {
		t.Fatalf("command card state lost: %q/%q", a.CommandStatus, a.CommandDraft)
	}
	if a.State != session.StateAwaitingApproval {
		t.Fatalf("state = %q, want AwaitingApproval", a.State)
	}
}

func TestAIConversationSwitchKeepsPendingPlan(t *testing.T) {
	a, env := newAIState()
	_ = env
	a.SessionID = "s1"
	a.State = session.StateAwaitingApproval
	a.PendingPlan = &PlanSuggestion{Goal: "cleanup", Steps: []string{"a", "b"}}
	a.PlanStatus = AIStatusPending

	a.SwitchAIConversation("s2")
	a.SwitchAIConversation("s1")
	if a.PendingPlan == nil || a.PendingPlan.Goal != "cleanup" || a.PlanStatus != AIStatusPending {
		t.Fatalf("pending plan lost: %+v %q", a.PendingPlan, a.PlanStatus)
	}
}
