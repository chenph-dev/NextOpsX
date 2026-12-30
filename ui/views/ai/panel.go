package ai

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"nextopsx/agent/session"
	"nextopsx/i18n"
	"nextopsx/ui/assets"
	"nextopsx/ui/components"
	"nextopsx/ui/primitives/text"
	"nextopsx/ui/state"
	"nextopsx/ui/theme"
)

// Panel is the native ops assistant: header, message stream, composer.
func Panel(c *ui.Context, a *state.State) {
	t := c.Theme()
	ui.Column(c).Fill().Children(func() {
		aiHeader(c, a, t)
		if a.AI.Loading {
			ui.Row(c).Padding(24).Center().Children(func() {
				ui.Spinner(c)
				ui.Text(c, i18n.T("ai.loading")).TextColor(t.TextMuted)
			})
			return
		}
		aiMessageStream(c, a, t)
		aiComposer(c, a, t)
	})
}

func aiHeader(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Row(c).Padding(4, 10).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
		if s := assets.SVG("spark"); s != nil {
			ui.Icon(c, s).Size(13, 13).TextColor(t.Accent)
		}
		ui.Text(c, i18n.T("ai.conversation.defaultTitle")).FontSize(theme.TextBodySmall()).Bold()
		if label, color := StateBadge(a, t); label != "" {
			ui.Text(c, label).FontSize(theme.TextBodySmall()).TextColor(color)
		}
		// 会话加载期间供应商信息尚未就绪，先不展示，避免显示上一个资产的数据。
		if !a.AI.Loading {
			if a.AI.Configured {
				aiProviderSelect(c, a, t)
				if a.AI.Model != "" {
					ui.Text(c, a.AI.Model).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
				}
			} else {
				ui.Text(c, i18n.T("ai.header.unconfigured")).FontSize(theme.TextBodySmall()).TextColor(t.Warning)
			}
		}
		ui.Spacer(c)

		ui.Toolbar(c, func() {
			if a.AI.Busy() {
				ui.Button(c, i18n.T("ai.action.cancel")).OnClick(a.CancelAIRun)
			}
			components.IconButtonWith(c, t, "plus", i18n.T("ai.action.newConversation"),
				components.IconButtonOptions{Style: components.IconButtonCompact}, a.NewAIConversation)

			history := components.IconButtonWith(c, t, "clock", i18n.T("ai.action.history"),
				components.IconButtonOptions{Style: components.IconButtonCompact},
				func() { a.AI.HistoryOpen = !a.AI.HistoryOpen })
			ui.Popover(c, history, &a.AI.HistoryOpen, func() {
				aiHistoryPanel(c, a, t)
			})

			clearDisabled := a.AI.Busy() || a.AI.State == session.StateAwaitingApproval || len(a.AI.Messages) == 0
			components.IconButtonWith(c, t, "trash", i18n.T("ai.action.clear"),
				components.IconButtonOptions{Style: components.IconButtonCompact, Disabled: clearDisabled},
				a.ClearAIConversation)

			components.IconButtonWith(c, t, "sliders", i18n.T("ai.action.settings"),
				components.IconButtonOptions{Style: components.IconButtonCompact},
				func() { a.OpenSettings(state.SettingsModel) })

			aiDrawerIcon(c, t, "chevron-down", i18n.T("ai.drawer.collapse"), a.CloseAIDrawer)
			aiDrawerIcon(c, t, "close", i18n.T("ai.drawer.close"), a.CloseAIDrawer)
		}).Padding(0, 0).Label(i18n.T("ai.conversation.defaultTitle"))
	})
	ui.Divider(c)
}

// aiDrawerIcon is a quiet icon button in the drawer header.
func aiDrawerIcon(c *ui.Context, t *ui.Theme, icon, label string, onClick func()) {
	components.IconButtonWith(c, t, icon, label,
		components.IconButtonOptions{Style: components.IconButtonSmall}, onClick)
}

// aiProviderSelect lets the user pick the provider used by this conversation.
// The next message takes effect; while a turn runs or an approval is pending
// the choice is disabled and the previous provider stays selected.
func aiProviderSelect(c *ui.Context, a *state.State, t *ui.Theme) {
	if len(a.AI.Providers) == 0 || a.AI.ProviderID == "" {
		return
	}
	sel := ui.SelectBase(c, &a.AI.ProviderChoice)
	trigger := sel.Trigger.Padding(3, 8).Border(1, t.Border).Radius(4)
	if a.AI.Busy() || a.AI.State == session.StateAwaitingApproval {
		trigger = trigger.Disabled(true)
	}
	trigger.Children(func() {
		ui.Text(c, a.AI.ProviderName).FontSize(theme.TextBodySmall()).SingleLine()
	})
	if sel.Trigger.Changed() {
		a.SwitchAIProvider(a.AI.ProviderChoice)
	}
	sel.Popup(func(panel ui.Element) {
		panel.Padding(4).Background(t.Surface).Border(1, t.Border).Radius(6)
		for _, p := range a.AI.Providers {
			item := sel.Item(p.ID).Padding(5, 9)
			if item.Highlighted() {
				item = item.Background(t.SurfaceHover)
			}
			item.Children(func() {
				ui.Text(c, p.Name).FontSize(theme.TextBodySmall())
			})
		}
	})
}

func StateBadge(a *state.State, t *ui.Theme) (string, ui.Color) {
	switch a.AI.State {
	case session.StateThinking:
		return i18n.T("ai.state.thinking"), t.Accent
	case session.StateAwaitingApproval:
		return i18n.T("ai.state.awaitingApproval"), t.Warning
	case session.StateRunning:
		return i18n.T("ai.state.running"), t.Success
	default:
		return "", t.TextMuted
	}
}

func aiMessageStream(c *ui.Context, a *state.State, t *ui.Theme) {
	// Follow the end unless the user scrolled away from it.
	if a.AI.Scroll.Y >= a.AI.Scroll.MaxY {
		a.AI.Scroll.Y = math.MaxFloat32
	}
	ui.Scroll(c).Grow(1).TrackScroll(&a.AI.Scroll).Children(func() {
		ui.Column(c).Padding(10, 14).Gap(8).Children(func() {
			if !a.AI.Configured {
				aiUnconfigured(c, a, t)
				aiErrorText(c, a, t)
				return
			}
			empty := len(a.AI.Messages) == 0 && a.AI.Streaming == "" &&
				a.AI.PendingCommand == nil && a.AI.PendingPlan == nil &&
				a.AI.RunningCommand == ""
			if empty {
				aiEmptyState(c, a, t)
				aiErrorText(c, a, t)
				return
			}
			for i := range a.AI.Messages {
				aiMessage(c, a, i, t)
			}
			if a.AI.Streaming != "" {
				aiAssistantBubble(c, a.AI.Streaming+"▌", t)
			}
			if a.AI.PendingCommand != nil {
				commandCard(c, a, a.AI.PendingCommand, a.AI.CommandDraft,
					a.AI.CommandStatus, false, t)
			}
			if a.AI.PendingPlan != nil {
				planCard(c, a, a.AI.PendingPlan, a.AI.PlanStatus, false, t)
			}
			aiErrorText(c, a, t)
			if a.AI.State == session.StateThinking && a.AI.Streaming == "" {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Spinner(c)
					ui.Text(c, i18n.T("ai.state.thinking")).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
				})
			}
			if a.AI.RunningCommand != "" {
				aiRunningBlock(c, a)
			}
		})
	})
}

func aiErrorText(c *ui.Context, a *state.State, t *ui.Theme) {
	if a.AI.Err == "" {
		return
	}
	color := t.Danger
	if a.AI.ErrCancelled {
		color = t.TextMuted
	}
	ui.Text(c, a.AI.Err).FontSize(theme.TextBody()).TextColor(color).Wrap()
}

func aiUnconfigured(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Column(c).Padding(24).Gap(10).Center().Children(func() {
		ui.Text(c, i18n.T("ai.empty.unconfiguredTitle")).FontSize(theme.TextSubtitle()).Bold()
		ui.Text(c, i18n.T("ai.empty.unconfiguredHint")).
			FontSize(theme.TextBody()).TextColor(t.TextMuted)
		ui.PrimaryButton(c, i18n.T("ai.empty.configure")).OnClick(func() { a.OpenSettings(state.SettingsModel) })
	})
}

func aiEmptyState(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Column(c).Padding(16).Gap(10).Children(func() {
		ui.Text(c, i18n.T("ai.empty.hint")).
			FontSize(theme.TextBody()).TextColor(t.TextMuted)
		ui.Grid(c).Columns(2).Gap(8).Children(func() {
			for _, s := range aiSuggestions(a.SelectedProtocol()) {
				suggestion := s
				ui.Button(c, suggestion).
					OnClick(func() { a.AI.Input = suggestion })
			}
		})
	})
}

func aiSuggestions(protocol string) []string {
	switch protocol {
	case "winrm":
		return []string{i18n.T("ai.suggestion.systemInfo"), i18n.T("ai.suggestion.diskSpace"),
			i18n.T("ai.suggestion.systemEvents")}
	case "mysql", "postgres", "sqlite", "clickhouse", "sqlserver":
		return []string{i18n.T("ai.suggestion.dbTables"), i18n.T("ai.suggestion.dbSchema"),
			i18n.T("ai.suggestion.dbRowCounts")}
	case "redis":
		return []string{i18n.T("ai.suggestion.redisInfo"), i18n.T("ai.suggestion.redisKeys"),
			i18n.T("ai.suggestion.redisMemory")}
	case "elasticsearch":
		return []string{i18n.T("ai.suggestion.esHealth"), i18n.T("ai.suggestion.esIndices"),
			i18n.T("ai.suggestion.esSearch")}
	default:
		return []string{i18n.T("ai.suggestion.diskUsage"), i18n.T("ai.suggestion.load"),
			i18n.T("ai.suggestion.logs"), i18n.T("ai.suggestion.docker")}
	}
}

func aiRunningBlock(c *ui.Context, a *state.State) {
	pal := theme.TerminalColors(c.Theme())
	ui.Column(c).MaxWidthPercent(100).AlignItems(ui.Stretch).
		Background(pal.Background).Border(1, pal.Border).Radius(8).
		Padding(8, 10).Gap(6).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Spinner(c)
			ui.Text(c, "$ "+text.Truncate(a.AI.RunningCommand, 72)).
				Font("monospace").FontSize(theme.TextBodySmall()).TextColor(pal.Text).
				SingleLine().Grow(1).MinWidth(0).Tooltip(a.AI.RunningCommand)
			if a.AI.RunningPlan {
				ui.Text(c, i18n.T("ai.status.plan")).FontSize(theme.TextBodySmall()).
					TextColor(pal.Text)
			}
			if !a.AI.RunStartedAt.IsZero() {
				elapsed := time.Since(a.AI.RunStartedAt).Seconds()
				ui.Text(c, fmt.Sprintf("%.0fs", elapsed)).FontSize(theme.TextBodySmall()).
					TextColor(pal.Muted)
			}
		})
		if a.AI.RunOutput != "" {
			aiLiveTerminalOutput(c, a.AI.RunOutput, 180)
		}
	})
}

func aiComposer(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Divider(c)
	ui.Row(c).Padding(8, 12).Gap(8).AlignItems(ui.Center).Children(func() {
		placeholder := i18n.T("ai.composer.placeholder")
		switch {
		case !a.AI.Configured:
			placeholder = i18n.T("ai.composer.unconfigured")
		case a.AI.State == session.StateAwaitingApproval:
			placeholder = i18n.T("ai.composer.awaitingApproval")
		case a.AI.Busy():
			placeholder = i18n.T("ai.composer.busy")
		}
		c.Key("ai-input")
		input := ui.TextInput(c, &a.AI.Input).Grow(1).
			Placeholder(placeholder)
		if a.AI.InputDisabled() {
			input = input.Disabled(true)
		}
		input.OnSubmit(a.SendAIMessage)

		send := ui.PrimaryButton(c, i18n.T("ai.action.send"))
		if a.AI.InputDisabled() || strings.TrimSpace(a.AI.Input) == "" {
			send = send.Disabled(true)
		}
		send.OnClick(a.SendAIMessage)
	})
}

func aiHistoryPanel(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Column(c).Width(340).MaxHeight(420).Padding(10).Gap(6).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, i18n.T("ai.history.title")).FontSize(theme.TextBody()).Bold()
			ui.Spacer(c)
			ui.Button(c, i18n.T("ai.action.newConversation")).OnClick(a.NewAIConversation)
		})
		if len(a.AI.Conversations) == 0 {
			ui.Text(c, i18n.T("ai.history.empty")).FontSize(theme.TextBody()).TextColor(t.TextMuted)
			return
		}
		ui.Scroll(c).MaxHeight(340).Children(func() {
			ui.Column(c).Gap(4).Children(func() {
				for _, conv := range a.AI.Conversations {
					aiHistoryRow(c, a, conv.ID, conv.Title, t)
				}
			})
		})
	})
}

func aiHistoryRow(c *ui.Context, a *state.State, id, title string, t *ui.Theme) {
	if a.AI.RenameID == id {
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			c.Key("ai-rename-" + id)
			ui.TextInput(c, &a.AI.RenameTitle).Grow(1)
			ui.Button(c, i18n.T("ai.action.save")).OnClick(func() {
				a.RenameAIConversation(id, a.AI.RenameTitle)
			})
			ui.Button(c, i18n.T("ai.action.cancel")).OnClick(func() {
				a.AI.RenameID = ""
				a.AI.RenameTitle = ""
			})
		})
		return
	}
	ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
		label := title
		if id == a.AI.SessionID {
			label = "● " + label
		}
		ui.Button(c, label).Grow(1).OnClick(func() { a.SwitchAIConversation(id) })
		ui.Button(c, i18n.T("ai.action.rename")).OnClick(func() {
			a.AI.RenameID = id
			a.AI.RenameTitle = title
			a.AI.DeleteConfirm = ""
		})
		del := ui.Button(c, i18n.T("ai.action.delete"))
		if a.AI.DeleteConfirm == id {
			del = ui.Button(c, i18n.T("ai.action.confirmDelete"))
		}
		del.OnClick(func() {
			if a.AI.DeleteConfirm != id {
				a.AI.DeleteConfirm = id
				return
			}
			a.AI.DeleteConfirm = ""
			a.DeleteAIConversation(id)
		})
	})
}
