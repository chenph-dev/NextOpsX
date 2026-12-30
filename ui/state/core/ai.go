package core

import (
	"github.com/egoist/mygo/plugins/terminal"

	"nextopsx/service/backend"
	hoststore "nextopsx/store/hosts"
	"nextopsx/ui/state/ai"
	dbpkg "nextopsx/ui/state/db"
	"nextopsx/ui/state/winrm"
)

// AI 审批状态（与后端落库的 approval_status 一致）。
const (
	AIStatusPending  = ai.AIStatusPending
	AIStatusApproved = ai.AIStatusApproved
	AIStatusRejected = ai.AIStatusRejected
	AIStatusAuto     = ai.AIStatusAuto
	AIStatusPlan     = ai.AIStatusPlan
)

// CommandSuggestion 是模型提议执行的一条命令（审批卡数据）。
type CommandSuggestion = ai.CommandSuggestion

// PlanSuggestion 是模型提交的执行计划（create_plan）。
type PlanSuggestion = ai.PlanSuggestion

// AIState 是智能运维面板的状态。
type AIState = ai.State

type aiEnv struct{ a *State }

func (e aiEnv) Backend() *backend.Backend     { return e.a.Backend }
func (e aiEnv) Post(fn func())                { e.a.Post(fn) }
func (e aiEnv) Selected() *hoststore.TreeNode { return e.a.Selected }
func (e aiEnv) Node(hostID string) *hoststore.TreeNode {
	return findTreeNode(e.a.Roots, hostID)
}
func (e aiEnv) Notify(title, body string) { e.a.notifyUser(title, body) }
func (e aiEnv) TerminalFor(hostID string) *terminal.Terminal {
	if s := e.a.SessionFor(hostID); s != nil {
		return s.Term
	}
	return nil
}
func (e aiEnv) DB() *dbpkg.State    { return &e.a.DB }
func (e aiEnv) WinRM() *winrm.State { return &e.a.WinRM }

func (a *State) bindAI() { a.AI.Bind(aiEnv{a}) }

func (a *State) SelectedProtocol() string {
	a.bindAI()
	return a.AI.SelectedProtocol()
}
func (a *State) attachAI(hostID string) {
	a.bindAI()
	a.AI.Attach(hostID)
}
func (a *State) HandleAIEvent(sessionID, event string, data any) {
	a.bindAI()
	a.AI.HandleAIEvent(sessionID, event, data)
}
func (a *State) SendAIMessage() {
	a.bindAI()
	a.AI.SendAIMessage()
}
func (a *State) ApproveAICommand() {
	a.bindAI()
	a.AI.ApproveAICommand()
}
func (a *State) RejectAICommand() {
	a.bindAI()
	a.AI.RejectAICommand()
}
func (a *State) ApproveAIPlan() {
	a.bindAI()
	a.AI.ApproveAIPlan()
}
func (a *State) RejectAIPlan() {
	a.bindAI()
	a.AI.RejectAIPlan()
}
func (a *State) CancelAIRun() {
	a.bindAI()
	a.AI.CancelAIRun()
}
func (a *State) ClearAIConversation() {
	a.bindAI()
	a.AI.ClearAIConversation()
}
func (a *State) NewAIConversation() {
	a.bindAI()
	a.AI.NewAIConversation()
}
func (a *State) SwitchAIConversation(sid string) {
	a.bindAI()
	a.AI.SwitchAIConversation(sid)
}
func (a *State) DeleteAIConversation(sid string) {
	a.bindAI()
	a.AI.DeleteAIConversation(sid)
}
func (a *State) RenameAIConversation(sid, title string) {
	a.bindAI()
	a.AI.RenameAIConversation(sid, title)
}
func (a *State) ToggleToolOutput(messageID string) {
	a.bindAI()
	a.AI.ToggleToolOutput(messageID)
}
func (a *State) SwitchAIProvider(id string) {
	a.bindAI()
	a.AI.SwitchAIProvider(id)
}
func (a *State) refreshAIProviderContext() {
	a.bindAI()
	a.AI.RefreshProviderContext()
}
