package redis

import (
	"github.com/egoist/mygo/ui"

	"nextopsx/i18n"
	"nextopsx/ui/components"
	"nextopsx/ui/state"
	"nextopsx/ui/theme"
)

// Panel is the Redis key browser, key detail/info and command terminal.
func Panel(c *ui.Context, a *state.State) {
	t := c.Theme()
	ui.Column(c).Fill().MinWidth(0).Children(func() {
		ui.Row(c).Grow(1).FillHeight().MinWidth(0).Children(func() {
			redisKeysPane(c, a, t)
			ui.Column(c).Grow(1).FillHeight().MinWidth(0).Children(func() {
				ui.Row(c).Padding(4, 8).Background(t.Surface).Children(func() {
					tabs := ui.Tabs(c, &a.Redis.MainTab,
						i18n.T("redis.tab.detail"), i18n.T("redis.tab.info"))
					if tabs.Changed() && a.Redis.MainTab == 1 {
						a.RedisLoadInfo()
					}
				})
				ui.Divider(c)
				redisMain(c, a, t)
				redisCommandTerminal(c, a, t)
			})
		})
		redisNoticeBar(c, a, t)
	})
	redisDialogs(c, a, t)
}

func redisKeysPane(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Column(c).Width(280).FillHeight().Background(t.Surface).
		Border(1, t.Border).Children(func() {
		ui.Row(c).Padding(6, 8).Gap(4).AlignItems(ui.Center).Children(func() {
			ui.Text(c, i18n.Tf("redis.keys.title", len(a.Redis.Keys))).FontSize(theme.TextBody()).Bold()
			ui.Spacer(c)
			ui.Text(c, i18n.Tf("redis.keys.cursor", a.Redis.Cursor)).FontSize(theme.TextSmall()).TextColor(t.TextMuted)
			components.IconButton(c, t, "refresh", i18n.T("redis.action.refreshKeys"),
				false, false, a.RedisReloadKeys)
		})
		ui.Row(c).Padding(0, 6).Gap(4).Children(func() {
			c.Key("redis-pattern")
			ui.TextInput(c, &a.Redis.Pattern).Grow(1).FontSize(theme.TextBodySmall()).
				Placeholder(i18n.T("redis.keys.patternPlaceholder")).OnSubmit(a.RedisSearch)
			ui.Button(c, i18n.T("redis.action.search")).FontSize(theme.TextBodySmall()).OnClick(a.RedisSearch)
		})
		ui.Divider(c)
		ui.Column(c).Grow(1).MinHeight(0).Children(func() {
			switch {
			case a.Redis.KeysLoading:
				ui.Row(c).Grow(1).Padding(16).Center().Children(func() {
					ui.Spinner(c)
					ui.Text(c, i18n.T("redis.keys.scanning")).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
				})
			case a.Redis.KeysErr != "":
				ui.Column(c).Padding(8).Gap(6).Children(func() {
					components.ErrorText(c, a.Redis.KeysErr, t)
					ui.Button(c, i18n.T("redis.action.retry")).OnClick(a.RedisReloadKeys)
				})
			case len(a.Redis.Keys) == 0:
				ui.Text(c, i18n.T("redis.keys.empty")).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted).Padding(8)
			default:
				ui.Scroll(c).Grow(1).Children(func() {
					ui.Column(c).Gap(1).Children(func() {
						for _, key := range a.Redis.Keys {
							redisKeyRow(c, a, key, t)
						}
					})
				})
			}
		})
		ui.Divider(c)
		redisPager(c, a, t)
	})
}

func redisPager(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Row(c).Padding(4, 6).Gap(4).AlignItems(ui.Center).Children(func() {
		components.IconButton(c, t, "chevron-left", i18n.T("redis.action.prevPage"),
			false, a.Redis.KeysLoading || !a.RedisHasPrev(), a.RedisPrevPage)
		ui.Text(c, i18n.Tf("redis.pager.page", a.Redis.Page+1)).
			FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
		components.IconButton(c, t, "chevron-right", i18n.T("redis.action.nextPage"),
			false, a.Redis.KeysLoading || !a.RedisHasNext(), a.RedisNextPage)
		ui.Spacer(c)
		ui.Text(c, i18n.Tf("redis.pager.pageSize", state.RedisKeysPageSize)).
			FontSize(theme.TextSmall()).TextColor(t.TextMuted)
	})
}

func redisKeyRow(c *ui.Context, a *state.State, key string, t *ui.Theme) {
	selected := key == a.Redis.SelectedKey
	row := ui.Row(c).Padding(4, 8).Radius(4).AlignItems(ui.Center)
	if selected {
		row = row.Background(t.SurfaceHover)
	}
	row.Tooltip(key).OnClick(func() { a.RedisSelectKey(key) })
	row.Children(func() {
		text := ui.Text(c, key).FontSize(theme.TextBody()).SingleLine()
		if selected {
			text.Bold()
		}
	})
}

func redisMain(c *ui.Context, a *state.State, t *ui.Theme) {
	if a.Redis.MainTab == 1 {
		redisInfo(c, a, t)
		return
	}
	redisDetail(c, a, t)
}

func redisDetail(c *ui.Context, a *state.State, t *ui.Theme) {
	if a.Redis.SelectedKey == "" {
		ui.Column(c).Grow(1).Padding(24).Center().Children(func() {
			ui.Text(c, i18n.T("redis.detail.empty")).FontSize(theme.TextBody()).TextColor(t.TextMuted)
		})
		return
	}
	d := a.Redis.Detail
	ui.Column(c).Grow(1).MinWidth(0).Padding(8).Gap(6).Children(func() {
		ui.Row(c).MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, d.Key).FontSize(theme.TextBody()).Bold().SingleLine().MaxWidth(420)
			if d.Type != "" {
				ui.Text(c, i18n.Tf("redis.detail.type", d.Type)).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
			}
			switch {
			case d.Loading:
			case d.TTLKnown:
				ui.Text(c, "TTL "+state.RedisTTLText(d.TTL)).
					FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
			default:
				ui.Text(c, "TTL ?").FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
			}
			if d.Truncated {
				ui.Text(c, i18n.T("redis.detail.truncated")).FontSize(theme.TextBodySmall()).TextColor(t.Warning)
			}
			ui.Spacer(c)
			if d.Type == "string" && !d.Loading {
				ui.Button(c, i18n.T("redis.action.editValue")).FontSize(theme.TextBodySmall()).OnClick(a.RedisOpenEditValue)
			}
			ttl := ui.Button(c, i18n.T("redis.action.setTTL")).FontSize(theme.TextBodySmall())
			if d.Loading || d.Type == "" {
				ttl = ttl.Disabled(true)
			}
			ttl.OnClick(a.RedisOpenTTL)
			ui.Button(c, i18n.T("redis.action.delete")).FontSize(theme.TextBodySmall()).OnClick(a.RedisOpenDelete)
		})
		switch {
		case d.Loading:
			ui.Row(c).Padding(20).Center().Children(func() {
				ui.Spinner(c)
				ui.Text(c, i18n.T("redis.detail.loading")).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
			})
		case d.Err != "":
			components.ErrorText(c, d.Err, t)
		case d.Result != nil:
			components.GridView(c, &a.Redis.DetailGrid, d.Result, t)
		default:
			components.Hint(c, i18n.T("redis.detail.unsupported"), t)
		}
	})
}

func redisInfo(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Column(c).Grow(1).MinWidth(0).Padding(8).Gap(6).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, i18n.T("redis.info.title")).FontSize(theme.TextBody()).Bold()
			ui.Spacer(c)
			ui.Button(c, i18n.T("redis.action.refresh")).FontSize(theme.TextBodySmall()).OnClick(a.RedisLoadInfo)
		})
		switch {
		case a.Redis.InfoLoading:
			ui.Row(c).Padding(20).Center().Children(func() {
				ui.Spinner(c)
				ui.Text(c, i18n.T("redis.info.loading")).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
			})
		case a.Redis.InfoErr != "":
			components.ErrorText(c, a.Redis.InfoErr, t)
		case len(a.Redis.Info) == 0:
			components.Hint(c, i18n.T("redis.info.empty"), t)
		default:
			ui.Scroll(c).Grow(1).Children(func() {
				ui.Column(c).Gap(2).Children(func() {
					for _, m := range a.Redis.Info {
						ui.Row(c).Padding(2, 4).Gap(12).Children(func() {
							ui.Text(c, m.Name).Width(220).FontSize(theme.TextBodySmall()).
								TextColor(t.TextMuted).SingleLine()
							ui.Text(c, m.Value).FontSize(theme.TextBodySmall()).SingleLine().
								Selectable()
						})
					}
				})
			})
		}
	})
}

func redisCommandTerminal(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Divider(c)
	ui.Column(c).Height(220).MinHeight(0).Background(t.Surface).
		Border(1, t.Border).Radius(4).Children(func() {
		ui.Row(c).Padding(4, 8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, i18n.T("redis.command.title")).FontSize(theme.TextBody()).Bold()
			ui.Spacer(c)
			history := ui.Button(c, i18n.Tf("redis.command.historyCount", len(a.Redis.CommandHistory))).
				FontSize(theme.TextSmall())
			history = history.OnClick(func() {
				a.Redis.HistoryOpen = !a.Redis.HistoryOpen
			})
			ui.Popover(c, history, &a.Redis.HistoryOpen, func() {
				redisHistory(c, a, t)
			})
		})
		ui.Divider(c)
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(6, 8).Children(func() {
				switch {
				case a.Redis.CommandRunning:
					ui.Row(c).Padding(8).Children(func() {
						ui.Spinner(c)
						ui.Text(c, i18n.T("redis.command.running")).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
					})
				case a.Redis.CommandErr != "":
					components.ErrorText(c, a.Redis.CommandErr, t)
				case a.Redis.CommandResult != nil:
					components.GridView(c, &a.Redis.CommandGrid, a.Redis.CommandResult, t)
				default:
					components.Hint(c, i18n.T("redis.command.hint"), t)
				}
			})
		})
		ui.Row(c).Padding(6, 8).Gap(6).AlignItems(ui.Center).Children(func() {
			c.Key("redis-command")
			ui.TextInput(c, &a.Redis.Command).Grow(1).Font("monospace").
				FontSize(theme.TextBodySmall()).Placeholder("GET key / HGETALL key / INFO …").
				OnSubmit(a.RedisRunCommand)
			run := ui.PrimaryButton(c, i18n.T("redis.action.execute")).FontSize(theme.TextBodySmall())
			if a.Redis.CommandRunning {
				run = run.Disabled(true)
			}
			run.OnClick(a.RedisRunCommand)
		})
	})
}

func redisHistory(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Column(c).Width(460).MaxHeight(320).Padding(8).Gap(4).Children(func() {
		ui.Text(c, i18n.T("redis.command.historyTitle")).FontSize(theme.TextBody()).Bold()
		if len(a.Redis.CommandHistory) == 0 {
			ui.Text(c, i18n.T("redis.command.historyEmpty")).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
			return
		}
		ui.Scroll(c).MaxHeight(260).Children(func() {
			ui.Column(c).Gap(2).Children(func() {
				for _, cmd := range a.Redis.CommandHistory {
					command := cmd
					ui.Button(c, command).FontSize(theme.TextBodySmall()).SingleLine().OnClick(func() {
						a.RedisPickHistory(command)
					})
				}
			})
		})
	})
}

// redisNoticeBar reports errors and notices, and takes no room when there
// is nothing to say.
func redisNoticeBar(c *ui.Context, a *state.State, t *ui.Theme) {
	text, color := a.Redis.Notice, t.TextMuted
	if a.Redis.Err != "" {
		text, color = a.Redis.Err, t.Danger
	}
	components.NoticeBar(c, t, text, color)
}

func redisDialogs(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Modal(c, &a.Redis.EditOpen, func() {
		ui.Column(c).Width(540).Padding(18).Gap(10).Children(func() {
			ui.Text(c, i18n.T("redis.dialog.editTitle")).FontSize(theme.TextTitle()).Bold()
			ui.Text(c, a.Redis.EditKey).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted).SingleLine()
			c.Key("redis-edit-value")
			ui.TextArea(c, &a.Redis.EditValue).Lines(3, 8).Grow(1).Font("monospace")
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				ui.Button(c, i18n.T("redis.action.cancel")).OnClick(func() { a.Redis.EditOpen = false })
				ui.PrimaryButton(c, i18n.T("redis.action.save")).OnClick(a.RedisSaveValue)
			})
		})
	})
	ui.Modal(c, &a.Redis.TTLOpen, func() {
		ui.Column(c).Width(380).Padding(18).Gap(10).Children(func() {
			ui.Text(c, i18n.T("redis.dialog.ttlTitle")).FontSize(theme.TextTitle()).Bold()
			ui.Text(c, a.Redis.TTLKey).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted).SingleLine()
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				c.Key("redis-ttl")
				ui.TextInput(c, &a.Redis.TTLValue).Width(160).Label(i18n.T("redis.dialog.ttlSeconds"))
				ui.Text(c, i18n.T("redis.dialog.ttlHint")).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
			})
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				ui.Button(c, i18n.T("redis.action.cancel")).OnClick(func() { a.Redis.TTLOpen = false })
				ui.PrimaryButton(c, i18n.T("redis.action.save")).OnClick(a.RedisSaveTTL)
			})
		})
	})
	redisDeleteDialog(c, a)
}

func redisDeleteDialog(c *ui.Context, a *state.State) {
	if a.Redis.ConfirmDeleteKey == "" {
		return
	}
	open := true
	if ui.AlertDialog(c, &open, i18n.T("redis.dialog.deleteTitle"),
		i18n.Tf("redis.dialog.deleteBody", a.Redis.ConfirmDeleteKey),
		i18n.T("redis.action.cancel"), i18n.T("redis.action.confirmDelete")) == 1 {
		a.RedisConfirmDelete()
	}
	if !open {
		a.Redis.ConfirmDeleteKey = ""
	}
}
