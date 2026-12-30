package core

import (
	"github.com/egoist/mygo/plugins/terminal"

	"nextopsx/service/backend"
	historystore "nextopsx/store/history"
	hoststore "nextopsx/store/hosts"
	snippetsstore "nextopsx/store/snippets"
	"nextopsx/ui/state/snippets"
)

// CommandItem is one command in the terminal bubble, merged from executed
// history and favorites by the command text.
type CommandItem = snippets.CommandItem

// Picker filters.
const (
	PickerTabAll       = snippets.PickerTabAll
	PickerTabFavorites = snippets.PickerTabFavorites
	PickerTabHistory   = snippets.PickerTabHistory
)

// SnippetState is the command snippet library and picker state.
type SnippetState = snippets.State

type snippetsEnv struct{ a *State }

func (e snippetsEnv) Backend() *backend.Backend     { return e.a.Backend }
func (e snippetsEnv) Post(fn func())                { e.a.Post(fn) }
func (e snippetsEnv) Selected() *hoststore.TreeNode { return e.a.Selected }
func (e snippetsEnv) Term() *terminal.Terminal      { return e.a.Term }
func (e snippetsEnv) TermHostID() string            { return e.a.TermHostID }
func (e snippetsEnv) SessionLive(hostID string) bool {
	if s := e.a.SessionFor(hostID); s != nil {
		return e.a.SessionLive(s)
	}
	return true
}
func (e snippetsEnv) CloseCompletion()    { e.a.CloseCompletion() }
func (e snippetsEnv) SuppressCompletion() { e.a.suppressCompletion() }

func (a *State) bindSnippets() { a.Snippets.Bind(snippetsEnv{a}) }

func (a *State) LoadSnippets() {
	a.bindSnippets()
	a.Snippets.Load()
}
func (a *State) LoadCommandHistory() {
	a.bindSnippets()
	a.Snippets.LoadHistory()
}
func (a *State) ToggleHistoryOutput(id string) { a.Snippets.ToggleHistoryOutput(id) }
func (a *State) InsertHistory(id string) {
	a.bindSnippets()
	a.Snippets.InsertHistory(id)
}
func (a *State) RunHistory(id string) {
	a.bindSnippets()
	a.Snippets.RunHistory(id)
}
func (a *State) FavoriteHistory(id string) {
	a.bindSnippets()
	a.Snippets.FavoriteHistory(id)
}
func (a *State) OpenNewSnippet()         { a.Snippets.OpenNew() }
func (a *State) SelectSnippet(id string) { a.Snippets.Select(id) }
func (a *State) CancelSnippetEdit()      { a.Snippets.CancelEdit() }
func (a *State) SaveSnippet() {
	a.bindSnippets()
	a.Snippets.Save()
}
func (a *State) OpenDeleteSnippet(id string) { a.Snippets.OpenDelete(id) }
func (a *State) CancelDeleteSnippet()        { a.Snippets.CancelDelete() }
func (a *State) ConfirmDeleteSnippet() {
	a.bindSnippets()
	a.Snippets.ConfirmDeleteSnippet()
}
func (a *State) ResolveSnippetCommand(command string) string {
	a.bindSnippets()
	return a.Snippets.ResolveCommand(command)
}
func (a *State) CanUseSnippet() bool {
	a.bindSnippets()
	return a.Snippets.CanUse()
}
func (a *State) ToggleSnippetPicker() {
	a.bindSnippets()
	a.Snippets.TogglePicker()
}
func (a *State) InsertSnippet(id string) {
	a.bindSnippets()
	a.Snippets.InsertSnippet(id)
}
func (a *State) RunSnippet(id string) {
	a.bindSnippets()
	a.Snippets.RunSnippet(id)
}
func (a *State) CommandItems() []CommandItem {
	a.bindSnippets()
	return a.Snippets.CommandItems()
}
func (a *State) CommandItemText(item CommandItem) string {
	a.bindSnippets()
	return a.Snippets.CommandItemText(item)
}
func (a *State) InsertCommandItem(item CommandItem) {
	a.bindSnippets()
	a.Snippets.InsertCommandItem(item)
}
func (a *State) RunCommandItem(item CommandItem) {
	a.bindSnippets()
	a.Snippets.RunCommandItem(item)
}
func (a *State) FavoriteCommandItem(item CommandItem) {
	a.bindSnippets()
	a.Snippets.FavoriteCommandItem(item)
}

func snippetName(command string) string { return snippets.SnippetName(command) }

// keep imports referenced for package-local tests/types
var (
	_ = historystore.Entry{}
	_ = snippetsstore.Snippet{}
)
