// Package state is the public facade over the core state and its feature
// subpackages. Views, shell and main keep importing only this package.
package state

import (
	"nextopsx/domain/dbexec"
	"nextopsx/service/backend"
	"nextopsx/ui/state/core"
)

// Core types.
type (
	State           = core.State
	Updater         = core.Updater
	MainView        = core.MainView
	SettingsTab     = core.SettingsTab
	SettingsState   = core.SettingsState
	CompletionState = core.CompletionState
	LayoutState     = core.LayoutState
	TerminalSession = core.TerminalSession
	TerminalStatus  = core.TerminalStatus
	StateAlias      = core.State
)

// Feature types.
type (
	AIState           = core.AIState
	CommandSuggestion = core.CommandSuggestion
	PlanSuggestion    = core.PlanSuggestion
	AboutState        = core.AboutState
	AuditState        = core.AuditState
	PolicyState       = core.PolicyState
	SkillsState       = core.SkillsState
	HostForm          = core.HostForm
	HostParamField    = core.HostParamField
	HostsState        = core.HostsState
	ProtocolOption    = core.ProtocolOption
	TunnelOption      = core.TunnelOption
	DBState           = core.DBState
	DBTab             = core.DBTab
	ESState           = core.ESState
	ESMetric          = core.ESMetric
	RedisState        = core.RedisState
	RedisDetail       = core.RedisDetail
	RedisMetric       = core.RedisMetric
	SFTPState         = core.SFTPState
	EditorState       = core.EditorState
	EditorFile        = core.EditorFile
	SnippetState      = core.SnippetState
	CommandItem       = core.CommandItem
	WinRMState        = core.WinRMState
	WinRMLine         = core.WinRMLine
)

// Core constants.
const (
	ViewAssets   = core.ViewAssets
	ViewSettings = core.ViewSettings
)

const (
	SettingsGeneral  = core.SettingsGeneral
	SettingsModel    = core.SettingsModel
	SettingsSkills   = core.SettingsSkills
	SettingsSnippets = core.SettingsSnippets
	SettingsPolicy   = core.SettingsPolicy
	SettingsAudit    = core.SettingsAudit
	SettingsAbout    = core.SettingsAbout
)

const (
	TerminalConnecting = core.TerminalConnecting
	TerminalLive       = core.TerminalLive
	TerminalClosed     = core.TerminalClosed
)

const MaxTerminalSessions = core.MaxTerminalSessions

const (
	AIStatusPending  = core.AIStatusPending
	AIStatusApproved = core.AIStatusApproved
	AIStatusRejected = core.AIStatusRejected
	AIStatusAuto     = core.AIStatusAuto
	AIStatusPlan     = core.AIStatusPlan
)

const (
	DBTabQuery = core.DBTabQuery
	DBTabTable = core.DBTabTable
)

const (
	PickerTabAll       = core.PickerTabAll
	PickerTabFavorites = core.PickerTabFavorites
	PickerTabHistory   = core.PickerTabHistory
)

const (
	SFTPTasksRunning   = core.SFTPTasksRunning
	SFTPTasksQueued    = core.SFTPTasksQueued
	SFTPTasksPaused    = core.SFTPTasksPaused
	SFTPTasksCancelled = core.SFTPTasksCancelled
	SFTPTasksDone      = core.SFTPTasksDone
)

const (
	WinRMStatusConnecting = core.WinRMStatusConnecting
	WinRMStatusReady      = core.WinRMStatusReady
	WinRMStatusFailed     = core.WinRMStatusFailed
)

const (
	AuditPageSize     = core.AuditPageSize
	ESDefaultDSL      = core.ESDefaultDSL
	ESIndicesPageSize = core.ESIndicesPageSize
	RedisKeysPageSize = core.RedisKeysPageSize
)

// New loads the asset tree and creates the app state.
func New(b *backend.Backend) (*State, error) { return core.New(b) }

// Helper functions.
func DBQuoteIdent(protocol, name string) string { return core.DBQuoteIdent(protocol, name) }
func DBTableKey(t dbexec.Table) string          { return core.DBTableKey(t) }
func DBTablePageSQL(protocol, table, orderBy string, limit, offset int) string {
	return core.DBTablePageSQL(protocol, table, orderBy, limit, offset)
}
func RedisQuote(s string) string          { return core.RedisQuote(s) }
func RedisTTLText(ttl int64) string       { return core.RedisTTLText(ttl) }
func SFTPFormatSize(n int64) string       { return core.SFTPFormatSize(n) }
func SFTPStatusText(status string) string { return core.SFTPStatusText(status) }
func ScaleAt(index int) int               { return core.ScaleAt(index) }
func ScaleIndex(scale int) int            { return core.ScaleIndex(scale) }
func ThemeAt(index int) string            { return core.ThemeAt(index) }
func ThemeIndex(theme string) int         { return core.ThemeIndex(theme) }
