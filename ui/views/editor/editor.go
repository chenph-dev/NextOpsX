// Package editor renders the standalone online editor window: remote files
// opened from the SFTP list in tabs, with save and dirty-close prompts.
package editor

import (
	"github.com/egoist/mygo/ui"
	uieditor "github.com/egoist/mygo/ui/editor"

	"nextopsx/i18n"
	"nextopsx/ui/assets"
	"nextopsx/ui/components"
	"nextopsx/ui/state"
	"nextopsx/ui/theme"
)

// View is the content of the standalone editor window.
func View(a *state.State) func(*ui.Context) {
	return func(c *ui.Context) {
		theme.Apply(c, a.Settings.Theme, a.Settings.Scale)
		if a.EditorCustomTitleBar() && !a.EditorWindowFullScreen() {
			ui.Column(c).Fill().Children(func() {
				editorTitleBar(c, a, c.Theme())
				ui.Box(c).Grow(1).FillWidth().MinHeight(0).Children(func() {
					editorBody(c, a)
				})
			})
		} else {
			editorBody(c, a)
		}
		closeTabDialog(c, a)
		closeWindowDialog(c, a)
		conflictDialog(c, a)
		reloadDialog(c, a)
	}
}

func editorTitleBar(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Row(c).Height(theme.Scaled(32)).Shrink(0).FillWidth().Padding(0, 8).Gap(4).
		AlignItems(ui.Center).Background(t.Surface).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).
		DragWindow().Children(func() {
		if b := assets.AppBitmap(); b != nil {
			ui.Image(c, b).Size(16, 16)
		}
		ui.Text(c, i18n.T("editor.windowTitle")).FontSize(theme.TextBodySmall()).Bold().
			TextColor(t.TextMuted).SingleLine()
		ui.Spacer(c)
		components.IconButtonWith(c, t, "minimize", i18n.T("window.minimize"),
			components.IconButtonOptions{Style: components.IconButtonCompact}, a.EditorMinimizeWindow)
		components.IconButtonWith(c, t, "maximize", i18n.T("window.maximize"),
			components.IconButtonOptions{Style: components.IconButtonCompact}, a.EditorToggleMaximizeWindow)
		components.IconButtonWith(c, t, "close", i18n.T("window.close"),
			components.IconButtonOptions{Style: components.IconButtonCompact}, a.EditorCloseWindow)
	})
}

func editorBody(c *ui.Context, a *state.State) {
	t := c.Theme()
	if len(a.Editor.Files) == 0 {
		ui.Row(c).Fill().Center().Children(func() {
			ui.Text(c, i18n.T("editor.empty")).FontSize(theme.TextBody()).TextColor(t.TextMuted)
		})
		return
	}
	editorTabBar(c, a, t)
	ui.Divider(c)
	f := a.EditorActiveFile()
	if f == nil {
		return
	}
	renderActiveFile(c, a, f, t)
}

func editorTabBar(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Row(c).Height(34).Shrink(0).FillWidth().Padding(0, 8).Gap(4).
		AlignItems(ui.Center).Background(t.Surface).Children(func() {
		ui.ScrollHorizontal(c).Grow(1).Children(func() {
			ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
				for i := range a.Editor.Files {
					f := &a.Editor.Files[i]
					fileTab(c, a, f, i, t)
				}
			})
		})
	})
}

func fileTab(c *ui.Context, a *state.State, f *state.EditorFile, index int, t *ui.Theme) {
	active := index == a.Editor.Active
	key := f.Key
	tab := ui.Row(c).Height(26).Radius(theme.RadiusMedium()).AlignItems(ui.Center)
	if active {
		tab = tab.Background(t.Background).Border(1, t.Border)
	}
	tab.Children(func() {
		title := ui.ButtonBase(c).Height(26).Padding(3, 7).Radius(theme.RadiusSmall()).
			Gap(5).AlignItems(ui.Center).Cursor(ui.CursorPointer).
			Tooltip(f.HostName + ":" + f.Path)
		title.OnClick(func() { a.EditorSetActive(index) })
		title.Children(func() {
			if s := assets.ObjectSVG("file"); s != nil {
				ui.Icon(c, s).Size(12, 12).TextColor(t.TextMuted)
			}
			label := f.Name
			if f.Dirty() {
				label += " ●"
			}
			if f.RemoteChanged || f.RemoteMissing {
				label += " !"
			}
			text := ui.Text(c, label).FontSize(theme.TextBodySmall()).SingleLine().MaxWidth(180)
			if active {
				text.Bold()
			} else {
				text.TextColor(t.TextMuted)
			}
		})
		components.GlyphButton(c, t, "×", i18n.T("editor.tab.close"),
			components.IconButtonOptions{Style: components.IconButtonTiny},
			func() { a.EditorCloseFile(key) })
	})
}

func renderActiveFile(c *ui.Context, a *state.State, f *state.EditorFile, t *ui.Theme) {
	key := f.Key
	ui.Column(c).Fill().MinWidth(0).Children(func() {
		ui.Row(c).Padding(4, 10).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
			ui.Text(c, f.HostName+":"+f.Path).Font("monospace").FontSize(theme.TextSmall()).
				TextColor(t.TextMuted).Grow(1).MinWidth(0).SingleLine().Tooltip(f.Path)
			switch {
			case f.RemoteMissing:
				ui.Text(c, i18n.T("editor.remote.missing")).FontSize(theme.TextSmall()).
					TextColor(t.Danger).SingleLine()
			case f.RemoteChanged:
				ui.Text(c, i18n.T("editor.remote.changed")).FontSize(theme.TextSmall()).
					TextColor(t.Warning).SingleLine()
				components.Button(c, t, i18n.T("editor.action.reload"),
					func() { a.EditorRequestReload(key) }, components.WithSmall())
			}
			if f.ReadOnly {
				ui.Text(c, i18n.T("editor.readOnly")).FontSize(theme.TextCaption()).
					TextColor(t.Warning)
			}
			if f.Err != "" {
				ui.Text(c, f.Err).FontSize(theme.TextSmall()).TextColor(t.Danger).
					SingleLine().MaxWidth(360).Tooltip(f.Err)
			} else if f.Saving {
				ui.Text(c, i18n.T("editor.saving")).FontSize(theme.TextSmall()).
					TextColor(t.TextMuted)
			} else if f.Notice != "" {
				ui.Text(c, f.Notice).FontSize(theme.TextSmall()).TextColor(t.TextMuted)
			}
			disabled := f.Loading || f.Saving || f.ReadOnly || f.Editor == nil ||
				f.Editor.Buffer == nil || !f.Editor.Buffer.Modified()
			components.Button(c, t, i18n.T("editor.action.save"),
				func() { a.EditorSaveFile(key, false) },
				components.WithSmall(), components.WithDisabled(disabled))
		})
		ui.Divider(c)
		switch {
		case f.Loading:
			ui.Row(c).Grow(1).Center().Gap(8).Children(func() {
				ui.Spinner(c)
				ui.Text(c, i18n.T("editor.loading")).FontSize(theme.TextBody()).
					TextColor(t.TextMuted)
			})
		case f.Editor == nil && f.Err != "":
			ui.Column(c).Grow(1).Center().Gap(10).Padding(24).Children(func() {
				components.ErrorText(c, f.Err, t)
				components.Button(c, t, i18n.T("editor.action.retry"),
					func() { a.EditorReloadFile(key) })
			})
		case f.Editor == nil:
			ui.Row(c).Grow(1).Center().Children(func() {
				ui.Text(c, i18n.T("editor.empty")).FontSize(theme.TextBody()).
					TextColor(t.TextMuted)
			})
		default:
			c.OnShortcut(ui.Ctrl, ui.KeyS, a.EditorSaveActive)
			c.OnShortcut(ui.Super, ui.KeyS, a.EditorSaveActive)
			ui.Box(c).Grow(1).FillWidth().MinHeight(0).Children(func() {
				uieditor.View(c, f.Editor).Fill()
			})
		}
	})
}

func closeTabDialog(c *ui.Context, a *state.State) {
	if !a.Editor.CloseTabOpen {
		return
	}
	name := ""
	if f := a.EditorFileByKey(a.Editor.CloseTabKey); f != nil {
		name = f.Name
	}
	components.Modal(c, &a.Editor.CloseTabOpen, 400, func(t *ui.Theme) {
		components.DialogTitle(c, t, i18n.T("editor.closeTab.title"))
		ui.Text(c, i18n.Tf("editor.closeTab.message", name)).
			FontSize(theme.TextBody()).Wrap()
		ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
			components.Button(c, t, i18n.T("editor.closeTab.cancel"), a.EditorCancelCloseTab)
			components.Button(c, t, i18n.T("editor.closeTab.discard"), a.EditorDiscardCloseTab)
			components.PrimaryButton(c, t, i18n.T("editor.closeTab.save"), a.EditorSaveAndCloseTab)
		})
	})
}

func closeWindowDialog(c *ui.Context, a *state.State) {
	if !a.Editor.CloseWindowOpen {
		return
	}
	components.Modal(c, &a.Editor.CloseWindowOpen, 400, func(t *ui.Theme) {
		components.DialogTitle(c, t, i18n.T("editor.closeWindow.title"))
		ui.Text(c, i18n.Tf("editor.closeWindow.message", a.EditorDirtyCount())).
			FontSize(theme.TextBody()).Wrap()
		ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
			components.Button(c, t, i18n.T("editor.closeWindow.cancel"), a.EditorCancelCloseWindow)
			components.DangerButton(c, t, i18n.T("editor.closeWindow.discard"), a.EditorDiscardCloseWindow)
		})
	})
}

func conflictDialog(c *ui.Context, a *state.State) {
	if !a.Editor.ConflictOpen {
		return
	}
	name := ""
	if f := a.EditorFileByKey(a.Editor.ConflictKey); f != nil {
		name = f.Name
	}
	deleted := a.Editor.ConflictKind == "deleted"
	titleKey, messageKey := "editor.conflict.changedTitle", "editor.conflict.changedMessage"
	if deleted {
		titleKey, messageKey = "editor.conflict.deletedTitle", "editor.conflict.deletedMessage"
	}
	components.Modal(c, &a.Editor.ConflictOpen, 440, func(t *ui.Theme) {
		components.DialogTitle(c, t, i18n.T(titleKey))
		ui.Text(c, i18n.Tf(messageKey, name)).FontSize(theme.TextBody()).Wrap()
		ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
			components.Button(c, t, i18n.T("editor.conflict.cancel"), a.EditorCancelConflict)
			components.Button(c, t, i18n.T("editor.conflict.reload"), a.EditorReloadConflict)
			components.DangerButton(c, t, i18n.T("editor.conflict.overwrite"), a.EditorOverwriteConflict)
		})
	})
}

func reloadDialog(c *ui.Context, a *state.State) {
	if !a.Editor.ReloadOpen {
		return
	}
	components.Modal(c, &a.Editor.ReloadOpen, 400, func(t *ui.Theme) {
		components.DialogTitle(c, t, i18n.T("editor.reload.title"))
		ui.Text(c, i18n.T("editor.reload.message")).FontSize(theme.TextBody()).Wrap()
		ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
			components.Button(c, t, i18n.T("editor.reload.cancel"), a.EditorCancelReload)
			components.PrimaryButton(c, t, i18n.T("editor.reload.confirm"), a.EditorConfirmReload)
		})
	})
}
