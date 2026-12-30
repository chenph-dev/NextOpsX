package es

import (
	"github.com/egoist/mygo/ui"

	"nextopsx/i18n"
	"nextopsx/ui/components"
	"nextopsx/ui/state"
	"nextopsx/ui/theme"
)

// Panel is the Elasticsearch index browser, DSL query, cluster info and
// REST command terminal.
func Panel(c *ui.Context, a *state.State) {
	t := c.Theme()
	ui.Column(c).Fill().MinWidth(0).Children(func() {
		ui.Row(c).Grow(1).FillHeight().MinWidth(0).Children(func() {
			esIndexPane(c, a, t)
			ui.Column(c).Grow(1).FillHeight().MinWidth(0).Children(func() {
				ui.Row(c).Padding(4, 8).Background(t.Surface).Children(func() {
					tabs := ui.Tabs(c, &a.ES.MainTab, i18n.T("es.tab.query"), i18n.T("es.tab.info"))
					if tabs.Changed() && a.ES.MainTab == 1 {
						a.ESLoadInfo()
					}
				})
				ui.Divider(c)
				if a.ES.MainTab == 1 {
					esInfo(c, a, t)
				} else {
					esQuery(c, a, t)
				}
				esCommandTerminal(c, a, t)
			})
		})
	})
}

func esIndexPane(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Column(c).Width(260).FillHeight().Background(t.Surface).
		Border(1, t.Border).Children(func() {
		ui.Row(c).Padding(6, 8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, i18n.Tf("es.indices.title", len(a.ES.Indices))).FontSize(theme.TextBody()).Bold()
			ui.Spacer(c)
			components.IconButton(c, t, "refresh", i18n.T("es.action.refreshIndices"),
				false, false, a.ESRefreshIndices)
		})
		ui.Divider(c)
		ui.Column(c).Grow(1).MinHeight(0).Children(func() {
			switch {
			case a.ES.IndicesLoading:
				ui.Row(c).Grow(1).Padding(16).Center().Children(func() {
					ui.Spinner(c)
					ui.Text(c, i18n.T("es.indices.loading")).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
				})
			case a.ES.IndicesErr != "":
				ui.Column(c).Padding(8).Gap(6).Children(func() {
					components.ErrorText(c, a.ES.IndicesErr, t)
					ui.Button(c, i18n.T("es.action.retry")).OnClick(a.ESRefreshIndices)
				})
			case len(a.ES.Indices) == 0:
				ui.Text(c, i18n.T("es.indices.empty")).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted).Padding(8)
			default:
				start, end := a.ESIndicesPageBounds()
				page := a.ES.Indices[start:end]
				a.ES.IndexGrid.Selected = &a.ES.IndexPageRow
				list := ui.List(c, &a.ES.IndexGrid, len(page), func(row int) {
					if row < 0 || row >= len(page) {
						return
					}
					idx := page[row]
					ui.Text(c, idx).FontSize(theme.TextBody()).SingleLine().
						Padding(5, 10).Tooltip(idx)
				}).Grow(1).MinWidth(0)
				if list.Changed() && a.ES.IndexPageRow >= 0 && a.ES.IndexPageRow < len(page) {
					a.ESSelectIndex(page[a.ES.IndexPageRow])
				}
			}
		})
		ui.Divider(c)
		esPager(c, a, t)
	})
}

func esPager(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Row(c).Padding(4, 6).Gap(4).AlignItems(ui.Center).Children(func() {
		components.IconButton(c, t, "chevron-left", i18n.T("es.action.prevPage"),
			false, a.ES.IndicesLoading || !a.ESHasPrev(), a.ESPrevPage)
		ui.Text(c, i18n.Tf("es.pager.page", a.ES.Page+1)).
			FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
		components.IconButton(c, t, "chevron-right", i18n.T("es.action.nextPage"),
			false, a.ES.IndicesLoading || !a.ESHasNext(), a.ESNextPage)
		ui.Spacer(c)
		ui.Text(c, i18n.Tf("es.pager.pageSize", state.ESIndicesPageSize)).
			FontSize(theme.TextSmall()).TextColor(t.TextMuted)
	})
}

func esQuery(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Column(c).Grow(1).MinWidth(0).Padding(8).Gap(6).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			label := i18n.T("es.query.noIndex")
			if a.ES.SelectedIndex != "" {
				label = i18n.Tf("es.query.index", a.ES.SelectedIndex)
			}
			ui.Text(c, label).FontSize(theme.TextBody()).TextColor(t.TextMuted).SingleLine().MaxWidth(420)
			ui.Spacer(c)
			run := ui.PrimaryButton(c, i18n.T("es.action.runQuery")).FontSize(theme.TextBodySmall())
			if a.ES.SelectedIndex == "" || a.ES.QueryRunning {
				run = run.Disabled(true)
			}
			run.OnClick(a.ESRunQuery)
		})
		c.Key("es-dsl")
		ui.TextArea(c, &a.ES.QueryDSL).Lines(4, 10).Font("monospace").
			FontSize(theme.TextBodySmall()).Label("Query DSL").Placeholder(`{"query": {"match_all": {}}}`)
		switch {
		case a.ES.QueryRunning:
			ui.Row(c).Padding(20).Center().Children(func() {
				ui.Spinner(c)
				ui.Text(c, i18n.T("es.query.running")).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
			})
		case a.ES.QueryErr != "":
			components.ErrorText(c, a.ES.QueryErr, t)
		case a.ES.QueryResult != nil:
			components.GridView(c, &a.ES.QueryGrid, a.ES.QueryResult, t)
		default:
			components.Hint(c, i18n.T("es.query.hint"), t)
		}
	})
}

func esInfo(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Column(c).Grow(1).MinWidth(0).Padding(8).Gap(6).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, i18n.T("es.info.title")).FontSize(theme.TextBody()).Bold()
			ui.Spacer(c)
			ui.Button(c, i18n.T("es.action.refresh")).FontSize(theme.TextBodySmall()).OnClick(a.ESLoadInfo)
		})
		switch {
		case a.ES.InfoLoading:
			ui.Row(c).Padding(20).Center().Children(func() {
				ui.Spinner(c)
				ui.Text(c, i18n.T("es.info.loading")).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
			})
		case a.ES.InfoErr != "":
			components.ErrorText(c, a.ES.InfoErr, t)
		case len(a.ES.Info) == 0:
			components.Hint(c, i18n.T("es.info.empty"), t)
		default:
			ui.Scroll(c).Grow(1).Children(func() {
				ui.Column(c).Gap(2).Children(func() {
					for _, m := range a.ES.Info {
						ui.Row(c).Padding(2, 4).Gap(12).Children(func() {
							ui.Text(c, m.Name).Width(220).FontSize(theme.TextBodySmall()).
								TextColor(t.TextMuted).SingleLine()
							ui.Text(c, m.Value).FontSize(theme.TextBodySmall()).SingleLine().Selectable()
						})
					}
				})
			})
		}
	})
}

func esCommandTerminal(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Divider(c)
	ui.Column(c).Height(240).MinHeight(0).Background(t.Surface).
		Border(1, t.Border).Radius(4).Children(func() {
		ui.Row(c).Padding(4, 8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, i18n.T("es.command.title")).FontSize(theme.TextBody()).Bold()
			ui.Spacer(c)
			history := ui.Button(c, i18n.Tf("es.command.historyCount", len(a.ES.CommandHistory))).
				FontSize(theme.TextSmall())
			history = history.OnClick(func() {
				a.ES.HistoryOpen = !a.ES.HistoryOpen
			})
			ui.Popover(c, history, &a.ES.HistoryOpen, func() {
				esHistory(c, a, t)
			})
		})
		ui.Divider(c)
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(6, 8).Children(func() {
				switch {
				case a.ES.CommandRunning:
					ui.Row(c).Padding(8).Children(func() {
						ui.Spinner(c)
						ui.Text(c, i18n.T("es.command.running")).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
					})
				case a.ES.CommandErr != "":
					components.ErrorText(c, a.ES.CommandErr, t)
				case a.ES.CommandResult != nil:
					components.GridView(c, &a.ES.CommandGrid, a.ES.CommandResult, t)
				default:
					components.Hint(c, i18n.T("es.command.hint"), t)
				}
			})
		})
		ui.Divider(c)
		ui.Row(c).Padding(6, 8).Gap(6).AlignItems(ui.End).Children(func() {
			c.Key("es-command")
			ui.TextArea(c, &a.ES.Command).Grow(1).Lines(2, 6).
				Font("monospace").FontSize(theme.TextBodySmall()).
				Placeholder(i18n.T("es.command.placeholder"))
			run := ui.PrimaryButton(c, i18n.T("es.action.execute")).FontSize(theme.TextBodySmall())
			if a.ES.CommandRunning {
				run = run.Disabled(true)
			}
			run.OnClick(a.ESRunCommand)
		})
	})
}

func esHistory(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Column(c).Width(500).MaxHeight(320).Padding(8).Gap(4).Children(func() {
		ui.Text(c, i18n.T("es.command.historyTitle")).FontSize(theme.TextBody()).Bold()
		if len(a.ES.CommandHistory) == 0 {
			ui.Text(c, i18n.T("es.command.historyEmpty")).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
			return
		}
		ui.Scroll(c).MaxHeight(260).Children(func() {
			ui.Column(c).Gap(2).Children(func() {
				for _, cmd := range a.ES.CommandHistory {
					command := cmd
					ui.Button(c, command).FontSize(theme.TextBodySmall()).SingleLine().OnClick(func() {
						a.ESPickHistory(command)
					})
				}
			})
		})
	})
}
