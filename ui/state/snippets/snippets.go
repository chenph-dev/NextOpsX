// Package snippets holds the command snippet library, command history and
// merged command picker state.
package snippets

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/plugins/terminal"

	"nextopsx/i18n"
	"nextopsx/service/backend"
	historystore "nextopsx/store/history"
	hoststore "nextopsx/store/hosts"
	snippetsstore "nextopsx/store/snippets"
)

// State is the command snippet library and picker state.
type State struct {
	Items   []snippetsstore.Snippet
	Loading bool
	Err     string

	// Settings editor.
	Selected      string
	Editing       bool
	Draft         snippetsstore.Snippet
	DraftErr      string
	ConfirmDelete string

	// Settings favorites search.
	Query string

	// Terminal command bubble: executed history and favorites, deduplicated.
	PickerOpen     bool
	PickerTab      int
	CommandQuery   string
	History        []historystore.Entry
	HistoryOpen    map[string]bool
	HistoryLoading bool
	HistoryErr     string

	// Focus returns to the terminal after the picker closes.
	PickerWasOpen bool
	FocusTerminal bool

	seq        uint64
	historySeq uint64
	env        Env
}

// Env is the host State surface the snippet and command picker needs.
type Env interface {
	Backend() *backend.Backend
	Post(fn func())
	Selected() *hoststore.TreeNode
	Term() *terminal.Terminal
	TermHostID() string
	SessionLive(hostID string) bool
	CloseCompletion()
	SuppressCompletion()
}

// Bind sets the host environment for subsequent actions.
func (s *State) Bind(env Env) { s.env = env }

// Load refreshes the command snippet list.
func (s *State) Load() {
	s.seq++
	seq := s.seq
	s.Loading = true
	s.Err = ""
	if s.env.Backend() == nil {
		s.Loading = false
		s.Err = i18n.T("settings.err.backendNotInitialized")
		return
	}
	b := s.env.Backend()
	go func() {
		list, err := b.Snippets.ListCommandSnippets()
		s.env.Post(func() {
			if seq != s.seq {
				return
			}
			s.Loading = false
			if err != nil {
				s.Err = i18n.Tf("snippets.err.loadFailed", err.Error())
				return
			}
			s.Items = list
			if s.Selected != "" {
				if _, ok := s.byID(s.Selected); !ok {
					s.Selected = ""
					s.Editing = false
					s.Draft = snippetsstore.Snippet{}
				}
			}
		})
	}()
}

// LoadHistory refreshes the selected host's executed command history.
func (s *State) LoadHistory() {
	s.historySeq++
	seq := s.historySeq
	if s.env.Selected() == nil || s.env.Selected().NodeType != "host" {
		s.History = nil
		s.HistoryLoading = false
		s.HistoryErr = ""
		return
	}
	hostID := s.env.Selected().ID
	s.HistoryLoading = true
	s.HistoryErr = ""
	if s.env.Backend() == nil {
		s.HistoryLoading = false
		s.HistoryErr = i18n.T("settings.err.backendNotInitialized")
		return
	}
	b := s.env.Backend()
	go func() {
		list, err := b.History.ListCommandHistory(hostID, 200)
		s.env.Post(func() {
			if seq != s.historySeq || s.env.Selected() == nil || s.env.Selected().ID != hostID {
				return
			}
			s.HistoryLoading = false
			if err != nil {
				s.HistoryErr = i18n.Tf("history.err.load", err.Error())
				return
			}
			s.History = list
		})
	}()
}

func (s *State) historyByID(id string) (historystore.Entry, bool) {
	for _, e := range s.History {
		if e.ID == id {
			return e, true
		}
	}
	return historystore.Entry{}, false
}

// ToggleHistoryOutput expands or collapses one history entry's output.
func (s *State) ToggleHistoryOutput(id string) {
	if s.HistoryOpen == nil {
		s.HistoryOpen = map[string]bool{}
	}
	s.HistoryOpen[id] = !s.HistoryOpen[id]
}

// InsertHistory pastes a historical command into the terminal without running it.
func (s *State) InsertHistory(id string) {
	e, ok := s.historyByID(id)
	if !ok {
		return
	}
	if !s.CanUse() {
		s.Err = i18n.T("snippets.err.notConnected")
		return
	}
	s.env.SuppressCompletion()
	s.env.Term().Paste(e.Command)
	s.PickerOpen = false
	s.Err = ""
}

// RunHistory pastes a historical command and presses Enter.
func (s *State) RunHistory(id string) {
	e, ok := s.historyByID(id)
	if !ok {
		return
	}
	if !s.CanUse() {
		s.Err = i18n.T("snippets.err.notConnected")
		return
	}
	s.env.SuppressCompletion()
	s.env.Term().Paste(e.Command)
	s.env.Term().Send([]byte("\r"))
	s.PickerOpen = false
	s.Err = ""
}

// FavoriteHistory saves a history entry as an editable favorite.
func (s *State) FavoriteHistory(id string) {
	e, ok := s.historyByID(id)
	if !ok {
		return
	}
	if s.env.Backend() == nil {
		s.Err = i18n.T("settings.err.backendNotInitialized")
		return
	}
	name := SnippetName(e.Command)
	b := s.env.Backend()
	go func() {
		saved, err := b.Snippets.SaveCommandSnippet(snippetsstore.Snippet{
			Name: name, Group: i18n.T("history.favoriteGroup"),
			Command: e.Command, Description: i18n.T("history.favoriteDescription"),
		})
		s.env.Post(func() {
			if err != nil {
				s.Err = i18n.Tf("snippets.err.saveFailed", err.Error())
				return
			}
			s.Selected = saved.ID
			s.Draft = saved
			s.Editing = false
			s.Err = ""
			s.Load()
		})
	}()
}

func SnippetName(command string) string {
	line := strings.TrimSpace(command)
	if i := strings.IndexByte(line, '\n'); i >= 0 {
		line = strings.TrimSpace(line[:i])
	}
	if line == "" {
		return i18n.T("history.favoriteFallback")
	}
	r := []rune(line)
	if len(r) > 40 {
		line = string(r[:39]) + "…"
	}
	return line
}

// recordCommand records an app-triggered command for the selected host.
func (s *State) recordCommand(source, command string) {
	if s.env.Backend() == nil || s.env.Selected() == nil || s.env.Selected().NodeType != "host" {
		return
	}
	hostID := s.env.Selected().ID
	b := s.env.Backend()
	go func() {
		if err := b.History.SaveCommandHistory(hostID, source, command, nil, ""); err != nil {
			s.env.Post(func() {
				s.HistoryErr = i18n.Tf("history.err.save", err.Error())
			})
		}
	}()
}

func (s *State) byID(id string) (snippetsstore.Snippet, bool) {
	for _, s := range s.Items {
		if s.ID == id {
			return s, true
		}
	}
	return snippetsstore.Snippet{}, false
}

// OpenNew starts an empty snippet in the settings editor.
func (s *State) OpenNew() {
	s.Selected = ""
	s.Editing = true
	s.Draft = snippetsstore.Snippet{}
	s.DraftErr = ""
}

// Select opens an existing snippet in the settings editor.
func (s *State) Select(id string) {
	item, ok := s.byID(id)
	if !ok {
		return
	}
	s.Selected = id
	s.Editing = true
	s.Draft = item
	s.DraftErr = ""
}

// CancelEdit discards the current editor draft.
func (s *State) CancelEdit() {
	s.Editing = false
	s.DraftErr = ""
	if item, ok := s.byID(s.Selected); ok {
		s.Draft = item
	} else {
		s.Draft = snippetsstore.Snippet{}
	}
}

// Save validates and persists the editor draft.
func (s *State) Save() {
	draft := s.Draft
	if strings.TrimSpace(draft.Name) == "" || strings.TrimSpace(draft.Command) == "" {
		s.DraftErr = i18n.T("snippets.err.required")
		return
	}
	if s.env.Backend() == nil {
		s.DraftErr = i18n.T("settings.err.backendNotInitialized")
		return
	}
	b := s.env.Backend()
	draft.Name = strings.TrimSpace(draft.Name)
	draft.Command = strings.TrimSpace(draft.Command)
	go func() {
		saved, err := b.Snippets.SaveCommandSnippet(draft)
		s.env.Post(func() {
			if err != nil {
				s.DraftErr = i18n.Tf("snippets.err.saveFailed", err.Error())
				return
			}
			s.Selected = saved.ID
			s.Draft = saved
			s.Editing = true
			s.DraftErr = ""
			s.Load()
		})
	}()
}

// OpenDelete asks for confirmation before deleting a snippet.
func (s *State) OpenDelete(id string) {
	s.ConfirmDelete = id
}

// CancelDelete closes the delete confirmation.
func (s *State) CancelDelete() {
	s.ConfirmDelete = ""
}

// ConfirmDeleteSnippet deletes the snippet awaiting confirmation.
func (s *State) ConfirmDeleteSnippet() {
	id := s.ConfirmDelete
	s.ConfirmDelete = ""
	if id == "" {
		return
	}
	if s.env.Backend() == nil {
		s.Err = i18n.T("settings.err.backendNotInitialized")
		return
	}
	b := s.env.Backend()
	go func() {
		err := b.Snippets.DeleteCommandSnippet(id)
		s.env.Post(func() {
			if err != nil {
				s.Err = i18n.Tf("snippets.err.deleteFailed", err.Error())
				return
			}
			if s.Selected == id {
				s.Selected = ""
				s.Editing = false
				s.Draft = snippetsstore.Snippet{}
			}
			s.Load()
		})
	}()
}

// ResolveCommand substitutes variables from the selected asset.
func (s *State) ResolveCommand(command string) string {
	if s.env.Selected() == nil {
		return command
	}
	n := s.env.Selected()
	return strings.NewReplacer(
		"{{name}}", n.Name,
		"{{host}}", n.Addr,
		"{{addr}}", n.Addr,
		"{{user}}", n.User,
		"{{port}}", fmt.Sprintf("%d", n.Port),
		"{{protocol}}", n.Protocol,
	).Replace(command)
}

// CanUse reports whether a snippet can be sent to the active terminal.
func (s *State) CanUse() bool {
	if s.env.Term() == nil || s.env.Selected() == nil || s.env.TermHostID() != s.env.Selected().ID {
		return false
	}
	return s.env.SessionLive(s.env.TermHostID())
}

// Picker filters.
const (
	PickerTabAll = iota
	PickerTabFavorites
	PickerTabHistory
)

// TogglePicker opens or closes the terminal command picker.
func (s *State) TogglePicker() {
	s.PickerOpen = !s.PickerOpen
	s.Err = ""
	if s.PickerOpen {
		// The picker takes focus; an open suggestion bubble would keep
		// refocusing the terminal underneath.
		s.env.CloseCompletion()
		s.LoadHistory()
		if len(s.Items) == 0 {
			s.Load()
		}
	}
}

// InsertSnippet pastes a snippet into the active terminal without running it.
func (s *State) InsertSnippet(id string) {
	item, ok := s.byID(id)
	if !ok {
		return
	}
	if !s.CanUse() {
		s.Err = i18n.T("snippets.err.notConnected")
		return
	}
	s.env.SuppressCompletion()
	s.env.Term().Paste(s.ResolveCommand(item.Command))
	s.PickerOpen = false
	s.Err = ""
}

// RunSnippet pastes a snippet into the active terminal and presses Enter.
func (s *State) RunSnippet(id string) {
	item, ok := s.byID(id)
	if !ok {
		return
	}
	if !s.CanUse() {
		s.Err = i18n.T("snippets.err.notConnected")
		return
	}
	command := s.ResolveCommand(item.Command)
	s.env.SuppressCompletion()
	s.env.Term().Paste(command)
	s.env.Term().Send([]byte("\r"))
	s.recordCommand("snippet", command)
	s.PickerOpen = false
	s.Err = ""
}

// CommandItem is one command in the terminal bubble, merged from executed
// history and favorites by the command text.
type CommandItem struct {
	Command     string // the stored text: a template for favorites, concrete for history
	Text        string // the resolved command shown and inserted
	Title       string
	Description string
	Source      string // history | favorite | both
	FavoriteID  string
	HistoryID   string
	Ts          int64
	ExitCode    *int
	Output      string
}

// CommandItems returns history and favorites deduplicated by command. Items
// that are both a favorite and previously executed come first.
func (s *State) CommandItems() []CommandItem {
	byCommand := map[string]*CommandItem{}
	for _, e := range s.History {
		cmd := strings.TrimSpace(e.Command)
		if cmd == "" {
			continue
		}
		it := byCommand[cmd]
		if it == nil {
			it = &CommandItem{Command: cmd, Text: cmd, Source: "history"}
			byCommand[cmd] = it
		}
		if e.Ts >= it.Ts {
			it.HistoryID = e.ID
			it.Ts = e.Ts
			it.ExitCode = e.ExitCode
			it.Output = e.Output
		}
	}
	for _, fav := range s.Items {
		template := strings.TrimSpace(fav.Command)
		if template == "" {
			continue
		}
		resolved := strings.TrimSpace(s.ResolveCommand(template))
		key := resolved
		if prev := byCommand[key]; prev != nil && prev.FavoriteID != "" {
			// Two favorites can resolve to the same command; keep both so
			// either name stays selectable.
			key = "favorite:" + fav.ID
		}
		it := byCommand[key]
		if it == nil {
			it = &CommandItem{Command: template, Text: resolved, Source: "favorite"}
			byCommand[key] = it
		} else {
			it.Source = "both"
		}
		it.FavoriteID = fav.ID
		it.Title = fav.Name
		it.Description = fav.Description
	}
	out := make([]CommandItem, 0, len(byCommand))
	for _, it := range byCommand {
		out = append(out, *it)
	}
	sort.Slice(out, func(i, j int) bool {
		ri, rj := commandSourceRank(out[i].Source), commandSourceRank(out[j].Source)
		if ri != rj {
			return ri < rj
		}
		if out[i].Ts != out[j].Ts {
			return out[i].Ts > out[j].Ts
		}
		return out[i].Command < out[j].Command
	})
	return out
}

func commandSourceRank(source string) int {
	switch source {
	case "both":
		return 0
	case "favorite":
		return 1
	default:
		return 2
	}
}

// CommandItemText is the command shown and inserted for an item. Favorite
// commands resolve the asset variables; executed history is already concrete.
func (s *State) CommandItemText(item CommandItem) string {
	if item.Text != "" {
		return item.Text
	}
	if item.HistoryID != "" {
		return item.Command
	}
	return s.ResolveCommand(item.Command)
}

// InsertCommandItem pastes a merged item into the terminal without running it.
func (s *State) InsertCommandItem(item CommandItem) {
	if item.HistoryID != "" {
		s.InsertHistory(item.HistoryID)
		return
	}
	s.InsertSnippet(item.FavoriteID)
}

// RunCommandItem pastes a merged item into the terminal and presses Enter.
func (s *State) RunCommandItem(item CommandItem) {
	if item.HistoryID != "" {
		s.RunHistory(item.HistoryID)
		return
	}
	s.RunSnippet(item.FavoriteID)
}

// FavoriteCommandItem saves a history-only item as a favorite.
func (s *State) FavoriteCommandItem(item CommandItem) {
	if item.FavoriteID != "" {
		return
	}
	s.FavoriteHistory(item.HistoryID)
}
