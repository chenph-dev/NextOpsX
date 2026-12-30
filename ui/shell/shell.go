// Package shell composes the feature views into the window layout. It is the
// only composition root for ui/views: it applies the theme, routes the
// selected asset to its protocol panel and hosts the tabs and drawers. It
// performs no I/O: actions go through *state.State.
package shell

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"nextopsx/i18n"
	"nextopsx/ui/assets"
	"nextopsx/ui/components"
	"nextopsx/ui/state"
	"nextopsx/ui/theme"
	"nextopsx/ui/views/ai"
	"nextopsx/ui/views/db"
	"nextopsx/ui/views/es"
	"nextopsx/ui/views/hosts"
	"nextopsx/ui/views/redis"
	"nextopsx/ui/views/settings"
	"nextopsx/ui/views/sftp"
	"nextopsx/ui/views/terminal"
	"nextopsx/ui/views/winrm"
)

// Shell is the window layout: the asset tree on the left, the protocol's
// workbench on the right, with the ops assistant and file drawers around it.
// On Linux a frameless title bar is drawn above the rest so it follows the
// app theme instead of the compositor's.
func Shell(a *state.State) func(*ui.Context) {
	return func(c *ui.Context) {
		theme.Apply(c, a.Settings.Theme, a.Settings.Scale)
		if a.CustomTitleBar() && !a.WindowFullScreen() {
			ui.Column(c).Fill().Children(func() {
				titleBar(c, a, c.Theme())
				ui.Box(c).Grow(1).FillWidth().MinHeight(0).Children(func() {
					shellBody(c, a)
				})
			})
			return
		}
		shellBody(c, a)
	}
}

func titleBar(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Row(c).Height(theme.Scaled(32)).Shrink(0).FillWidth().Padding(0, 8).Gap(4).
		AlignItems(ui.Center).Background(t.Surface).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).
		DragWindow().Children(func() {
		if b := assets.AppBitmap(); b != nil {
			ui.Image(c, b).Size(16, 16)
		}
		ui.Text(c, "NextOpsX").FontSize(theme.TextBodySmall()).Bold().
			TextColor(t.TextMuted).SingleLine()
		ui.Spacer(c)
		themeIcon := "moon"
		if t.Dark {
			themeIcon = "sun"
		}
		components.IconButtonWith(c, t, themeIcon, i18n.T("window.theme"),
			components.IconButtonOptions{Style: components.IconButtonCompact}, func() {
				if t.Dark {
					a.SetTheme(theme.ModeLight)
				} else {
					a.SetTheme(theme.ModeDark)
				}
			})
		components.IconButtonWith(c, t, "minimize", i18n.T("window.minimize"),
			components.IconButtonOptions{Style: components.IconButtonCompact}, a.MinimizeWindow)
		components.IconButtonWith(c, t, "maximize", i18n.T("window.maximize"),
			components.IconButtonOptions{Style: components.IconButtonCompact}, a.ToggleMaximizeWindow)
		components.IconButtonWith(c, t, "close", i18n.T("window.close"),
			components.IconButtonOptions{Style: components.IconButtonCompact}, a.CloseWindow)
	})
}

func shellBody(c *ui.Context, a *state.State) {
	if a.View == state.ViewSettings {
		settings.View(c, a)
		// 资产表单可能从菜单打开；设置页也渲染对话框，避免弹窗被隐藏后残留。
		hosts.Dialogs(c, a)
		return
	}
	t := c.Theme()
	c.OnShortcut(ui.Ctrl|ui.Shift, ui.KeyJ, a.ToggleAIDrawer)
	c.OnShortcut(ui.Super|ui.Shift, ui.KeyJ, a.ToggleAIDrawer)
	c.OnShortcut(ui.Ctrl|ui.Shift, ui.KeyE, a.ToggleSFTPDrawer)
	c.OnShortcut(ui.Super|ui.Shift, ui.KeyE, a.ToggleSFTPDrawer)
	c.OnShortcut(ui.Ctrl, ui.KeyTab, a.NextTab)
	c.OnShortcut(ui.Ctrl|ui.Shift, ui.KeyTab, a.PrevTab)
	c.OnShortcut(ui.Super, ui.KeyTab, a.NextTab)
	c.OnShortcut(ui.Super|ui.Shift, ui.KeyTab, a.PrevTab)
	ui.Row(c).Fill().Children(func() {
		ui.Column(c).Width(280).FillHeight().Background(t.Surface).
			Border(1, t.Border).Children(func() {
			ui.Row(c).Padding(12).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, i18n.T("shell.assets")).FontSize(theme.TextTitle()).Bold()
				ui.Text(c, fmt.Sprintf("%d", hosts.Count(a.Roots))).TextColor(t.TextMuted)
				ui.Spacer(c)
				components.IconButtonWith(c, t, "plus", i18n.T("hosts.form.title.new"),
					components.IconButtonOptions{}, a.OpenNewHostForm)
				components.IconButtonWith(c, t, "folder-plus", i18n.T("hosts.form.title.newFolder"),
					components.IconButtonOptions{}, a.OpenNewFolderForm)
				recent := components.IconButtonWith(c, t, "clock", i18n.T("hosts.recent.title"),
					components.IconButtonOptions{Disabled: len(a.RecentAssets()) == 0},
					func() { a.Hosts.RecentOpen = !a.Hosts.RecentOpen })
				ui.Popover(c, recent, &a.Hosts.RecentOpen, func() {
					hosts.RecentPopover(c, a)
				})
			})
			ui.Row(c).Padding(4, 10).Gap(4).AlignItems(ui.Center).Children(func() {
				c.Key("host-search")
				ui.TextInput(c, &a.Hosts.Search).Grow(1).
					Label(i18n.T("shell.search.label")).
					Placeholder(i18n.T("shell.search.placeholder"))
				if a.Hosts.Search != "" {
					components.IconButtonWith(c, t, "close", i18n.T("shell.search.clear"),
						components.IconButtonOptions{Style: components.IconButtonCompact},
						a.ClearAssetSearch)
				}
			})
			tree := ui.Scroll(c).Grow(1)
			tree.ContextMenu(func(m *ui.Menu) {
				if m.Item(i18n.T("shell.newAssetMenu")).Chosen() {
					a.Select(nil)
					a.OpenNewHostForm()
				}
				if m.Item(i18n.T("shell.newFolderMenu")).Chosen() {
					a.Select(nil)
					a.OpenNewFolderForm()
				}
				m.Separator()
				if m.Item(i18n.T("shell.refresh")).Chosen() {
					a.RefreshHosts()
				}
			})
			tree.Children(func() {
				hosts.Tree(c, a)
			})
			ui.Divider(c)
			ui.Row(c).Padding(8).Children(func() {
				ui.Button(c, i18n.T("shell.settings")).Grow(1).
					OnClick(func() { a.OpenSettings(a.Settings.Tab) })
			})
		})

		ui.Column(c).Grow(1).FillHeight().MinWidth(0).Children(func() {
			Tabs(c, a)
			if a.Selected == nil {
				hosts.Welcome(c, a)
				return
			}
			ui.Row(c).Padding(10, 16).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, a.Selected.Name).FontSize(theme.TextSubtitle()).Bold()
				if a.Selected.NodeType == "host" {
					ui.Text(c, fmt.Sprintf("%s@%s:%d", a.Selected.User, a.Selected.Addr, a.Selected.Port)).
						FontSize(theme.TextBody()).TextColor(t.TextMuted)
					ui.Spacer(c)
					if a.Selected.Protocol == "winrm" {
						ui.Button(c, i18n.T("shell.remoteDesktop")).FontSize(theme.TextBodySmall()).OnClick(a.OpenRDP)
					}
					shellToggle(c, t, a.Layout.AIOpen, i18n.T("shell.tab.ai"), "spark", a.ToggleAIDrawer)
					if label, color := ai.StateBadge(a, t); label != "" {
						ui.Box(c).Size(6, 6).Radius(3).Background(color)
					}
					if a.IsSSHProtocol(a.Selected.Protocol) {
						shellToggle(c, t, a.Layout.SFTPOpen, "SFTP", "folder", a.ToggleSFTPDrawer)
						snippets := components.IconButtonWith(c, t, "clock",
							i18n.T("shell.history"),
							components.IconButtonOptions{
								Style:    components.IconButtonCompact,
								Disabled: !a.CanUseSnippet(),
							},
							a.ToggleSnippetPicker)
						ui.Popover(c, snippets, &a.Snippets.PickerOpen, func() {
							terminal.SnippetPicker(c, a, t)
						})
					}
					return
				}
				ui.Text(c, i18n.T("shell.folder")).FontSize(theme.TextBody()).TextColor(t.TextMuted)
			})
			if a.ErrMsg != "" {
				ui.Row(c).Padding(0, 16).Children(func() {
					ui.Text(c, a.ErrMsg).FontSize(theme.TextBodySmall()).TextColor(t.Danger).Wrap()
				})
			}
			ui.Divider(c)
			if a.Selected.NodeType != "host" {
				hosts.Welcome(c, a)
				return
			}
			hostWorkbench(c, a, t)
		})
	})
	hosts.Dialogs(c, a)
}

// shellToggle is the header's pane switch: an icon button that highlights
// while its drawer is open.
func shellToggle(c *ui.Context, t *ui.Theme, active bool, label, icon string, onClick func()) {
	components.IconButtonWith(c, t, icon, label,
		components.IconButtonOptions{Style: components.IconButtonCompact, Active: active}, onClick)
}

// hostWorkbench is the persistent main view with the optional file drawer on
// the right and the intelligent ops drawer below.
func hostWorkbench(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Column(c).Grow(1).FillHeight().FillWidth().MinHeight(0).Children(func() {
		// 主视图区裁剪到自身边界，避免内容高度不足的资产面板溢出到智能体抽屉上。
		ui.Row(c).Grow(1).FillWidth().MinHeight(0).Clip().Children(func() {
			ui.Column(c).Grow(1).FillHeight().MinWidth(0).Children(func() {
				hostMain(c, a, t)
			})
			if a.Layout.SFTPOpen && a.Selected != nil &&
				a.IsSSHProtocol(a.Selected.Protocol) {
				handle := ui.Box(c).Width(5).FillHeight().Cursor(ui.CursorResizeEW)
				if handle.Hovered() {
					handle = handle.Background(t.Accent)
				}
				if dx, _, ok := handle.Dragged(); ok && dx != 0 {
					a.SetSFTPDrawerWidth(a.SFTPDrawerWidth() - dx)
				}
				if _, _, done := handle.DragEnded(); done {
					a.SaveLayout()
				}
				ui.Column(c).Width(a.SFTPDrawerWidth()).FillHeight().MinWidth(0).
					BorderWidth(0, 0, 0, 1).BorderColor(t.Border).Children(func() {
					sftp.Panel(c, a)
				})
			}
		})
		if a.Layout.AIOpen {
			handle := ui.Box(c).Height(5).FillWidth().Cursor(ui.CursorResizeNS)
			if handle.Hovered() {
				handle = handle.Background(t.Accent)
			}
			if _, dy, ok := handle.Dragged(); ok && dy != 0 {
				a.SetAIDrawerHeight(a.AIDrawerHeight() - dy)
			}
			if _, _, done := handle.DragEnded(); done {
				a.SaveLayout()
			}
			ui.Column(c).Height(a.AIDrawerHeight()).Shrink(0).FillWidth().MinHeight(0).
				Background(t.Background).
				BorderWidth(1, 0, 0, 0).BorderColor(t.Border).Children(func() {
				ai.Panel(c, a)
			})
		} else {
			aiDrawerBar(c, a, t)
		}
	})
}

// hostMain picks the workbench from the asset's protocol. There is no pane
// switch: the protocol's main view is always the base.
func hostMain(c *ui.Context, a *state.State, t *ui.Theme) {
	if a.Selected == nil {
		hosts.Welcome(c, a)
		return
	}
	switch {
	case a.IsRedisProtocol(a.Selected.Protocol):
		if a.Redis.HostID == a.Selected.ID {
			redis.Panel(c, a)
			return
		}
		hosts.Welcome(c, a)
	case a.IsESProtocol(a.Selected.Protocol):
		if a.ES.HostID == a.Selected.ID {
			es.Panel(c, a)
			return
		}
		hosts.Welcome(c, a)
	case a.IsSQLProtocol(a.Selected.Protocol):
		if a.DB.HostID == a.Selected.ID && a.DB.Protocol == a.Selected.Protocol {
			db.Workbench(c, a)
			return
		}
		hosts.Welcome(c, a)
	case a.IsWinRMProtocol(a.Selected.Protocol):
		if a.WinRM.HostID == a.Selected.ID {
			winrm.Panel(c, a, t)
			return
		}
		hosts.Welcome(c, a)
	case a.IsSSHProtocol(a.Selected.Protocol):
		if s := a.SessionFor(a.Selected.ID); s != nil && a.SessionLive(s) &&
			a.ActiveSessionID == a.Selected.ID {
			terminal.WithCompletion(c, a, t)
			return
		}
		hosts.Welcome(c, a)
	default:
		hosts.Welcome(c, a)
	}
}

// aiDrawerBar keeps the intelligent ops drawer one click away when collapsed.
func aiDrawerBar(c *ui.Context, a *state.State, t *ui.Theme) {
	bar := ui.Row(c).Height(34).Shrink(0).FillWidth().Padding(0, 12).Gap(8).
		AlignItems(ui.Center).Background(t.Surface).
		BorderWidth(1, 0, 0, 0).BorderColor(t.Border).
		Cursor(ui.CursorPointer).OnClick(a.ToggleAIDrawer)
	bar.Children(func() {
		if s := assets.SVG("spark"); s != nil {
			ui.Icon(c, s).Size(13, 13).TextColor(t.Accent)
		}
		ui.Text(c, i18n.T("ai.conversation.defaultTitle")).FontSize(theme.TextBodySmall()).Bold()
		if label, color := ai.StateBadge(a, t); label != "" {
			ui.Text(c, label).FontSize(theme.TextCaption()).TextColor(color)
		}
		ui.Spacer(c)
		ui.Text(c, i18n.T("ai.drawer.expand")).FontSize(theme.TextCaption()).TextColor(t.TextMuted)
	})
}
