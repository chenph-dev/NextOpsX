package main

import (
	_ "embed"
	"log"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"nextopsx/i18n"
	"nextopsx/service/backend"
	configstore "nextopsx/store/config"
	"nextopsx/ui/shell"
	"nextopsx/ui/state"
	"nextopsx/ui/views/editor"
)

//go:embed tray/tray.png
var trayIcon []byte

//go:embed tray/tray-template.png
var trayTemplateIcon []byte

// appTray keeps the tray icon alive for the app's lifetime.
var appTray *mygo.Tray

func main() {
	b, err := backend.New()
	if err != nil {
		log.Fatal(err)
	}
	a, err := state.New(b)
	if err != nil {
		b.Close()
		log.Fatal(err)
	}

	// 同步原生窗口外观（标题栏、菜单等）与已保存的界面主题；
	// 未显式指定时跟随系统。
	mygo.Theme.SetSource(themeSource(a.Settings.Theme))
	a.SetThemeApplier(func(theme string) {
		mygo.Theme.SetSource(themeSource(theme))
	})

	installMenu(a)

	mygo.App.WhenReady(func() {
		var editorWin *mygo.Window
		ensureEditorWindow := func() *mygo.Window {
			if editorWin != nil && !editorWin.IsDestroyed() {
				return editorWin
			}
			eopts := mygo.WindowOptions{
				Title:           i18n.T("editor.windowTitle"),
				Width:           1000,
				Height:          720,
				MinWidth:        640,
				MinHeight:       420,
				StateKey:        "editor",
				AutoHideMenuBar: true,
				Content:         ui.View(editor.View(a)),
			}
			if runtime.GOOS == "linux" {
				eopts.Frameless = true
			}
			w := mygo.NewWindow(eopts)
			editorWin = w
			if runtime.GOOS == "linux" {
				a.SetEditorWindowControls(
					w.Minimize,
					func() {
						if w.IsMaximized() {
							w.Unmaximize()
						} else {
							w.Maximize()
						}
					},
					func() {
						a.Post(func() {
							if editorWin != nil && !editorWin.IsDestroyed() {
								editorWin.Close()
							}
						})
					},
					w.IsFullScreen,
				)
			}
			w.OnFocus(func() {
				a.Post(a.EditorCheckRemoteChanges)
			})
			w.OnClose(func(e *mygo.CloseEvent) {
				if !a.EditorWindowCloseRequested() {
					e.PreventDefault()
					w.Show()
					w.Focus()
					w.Invalidate()
				}
			})
			w.OnClosed(func() {
				if editorWin == w {
					editorWin = nil
				}
				a.Post(a.EditorWindowClosed)
			})
			return w
		}
		a.SetEditorWindowHooks(
			func() {
				// Defer creation/show until the current frame ends so the new
				// window is not created inside the main window's UI build.
				a.Post(func() {
					w := ensureEditorWindow()
					w.Show()
					w.Focus()
					w.Invalidate()
				})
			},
			func() {
				a.Post(func() {
					if editorWin != nil && !editorWin.IsDestroyed() {
						editorWin.Close()
					}
				})
			},
			func() {
				if editorWin != nil && !editorWin.IsDestroyed() {
					editorWin.Invalidate()
				}
			},
		)

		opts := mygo.WindowOptions{
			Title:     "NextOpsX",
			Width:     1200,
			Height:    800,
			MinWidth:  900,
			MinHeight: 600,
			StateKey:  "main",
			// 默认隐藏原生菜单栏，Alt / F10 可临时唤出；快捷键始终有效。
			AutoHideMenuBar: true,
			Content:         ui.View(shell.Shell(a)),
		}
		if runtime.GOOS == "linux" {
			// Linux 桌面（尤其 KDE Wayland）的原生标题栏由合成器绘制，
			// 不跟随应用主题；改为无边框窗口，由 UI 自绘标题栏。
			opts.Frameless = true
		}
		win := mygo.NewWindow(opts)
		a.Attach(win)
		if runtime.GOOS == "linux" {
			a.SetWindowControls(
				win.Minimize,
				func() {
					if win.IsMaximized() {
						win.Unmaximize()
					} else {
						win.Maximize()
					}
				},
				win.Close,
				win.IsFullScreen,
			)
		}
		a.RestoreWorkspace()

		// 桌面通知：窗口在前台时不打扰。
		a.SetNotifier(func(title, body string) {
			if win.IsFocused() || !mygo.NotificationsSupported() {
				return
			}
			n := mygo.NewNotification(mygo.NotificationOptions{Title: title, Body: body})
			if err := n.Show(); err != nil {
				log.Printf("notification: %v", err)
			}
		})

		// 托盘：Linux 需要 libayatana-appindicator3，缺失时只记录错误。
		// macOS 菜单栏使用模板图标，随系统亮暗着色；其他平台使用彩色图标。
		icon, template := trayIcon, false
		if runtime.GOOS == "darwin" {
			icon, template = trayTemplateIcon, true
		}
		tray, err := mygo.NewTray(mygo.TrayOptions{
			Icon:           icon,
			IconIsTemplate: template,
			ToolTip:        "NextOpsX",
			Menu:           trayMenu(a, win),
		})
		if err != nil {
			log.Println("tray:", err)
		} else {
			appTray = tray
		}

		// 语言切换后重建菜单栏与托盘菜单。
		a.SetChromeRebuilder(func() {
			installMenu(a)
			if appTray != nil {
				appTray.SetMenu(trayMenu(a, win))
			}
		})

		win.OnClosed(func() {
			if editorWin != nil && !editorWin.IsDestroyed() {
				editorWin.Destroy()
			}
			a.Disconnect()
			a.WaitForWrites() // 主题等短写完成后才能关闭数据库
			b.Close()
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func themeSource(theme string) mygo.ThemeSource {
	switch configstore.NormalizeTheme(theme) {
	case configstore.ThemeLight:
		return mygo.ThemeLight
	case configstore.ThemeDark:
		return mygo.ThemeDark
	default:
		return mygo.ThemeSystem
	}
}

// installMenu builds the native menu bar. Menu callbacks run on the main
// thread outside a frame, so every action goes through State.Post, which runs
// it on the UI thread and schedules a redraw.
func installMenu(a *state.State) {
	run := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { a.Post(fn) }
	}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: i18n.T("menu.file"), Submenu: []*mygo.MenuItem{
			{Label: i18n.T("menu.newAsset"), Accelerator: "CmdOrCtrl+N", Click: run(a.OpenNewHostForm)},
			{Label: i18n.T("menu.newFolder"), Accelerator: "CmdOrCtrl+Shift+N", Click: run(a.OpenNewFolderForm)},
			mygo.Separator(),
			{Label: i18n.T("menu.settings"), Accelerator: "CmdOrCtrl+,", Click: run(func() {
				a.OpenSettings(a.Settings.Tab)
			})},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		}},
		{Role: mygo.RoleEditMenu},
		{Label: i18n.T("menu.view"), Submenu: []*mygo.MenuItem{
			{Label: i18n.T("menu.assets"), Accelerator: "CmdOrCtrl+1", Click: run(a.CloseSettings)},
			mygo.Separator(),
			{Label: i18n.T("menu.settings.general"), Click: run(func() { a.OpenSettings(state.SettingsGeneral) })},
			{Label: i18n.T("menu.settings.model"), Click: run(func() { a.OpenSettings(state.SettingsModel) })},
			{Label: i18n.T("menu.settings.skills"), Click: run(func() { a.OpenSettings(state.SettingsSkills) })},
			{Label: i18n.T("menu.settings.snippets"), Click: run(func() { a.OpenSettings(state.SettingsSnippets) })},
			{Label: i18n.T("menu.settings.policy"), Click: run(func() { a.OpenSettings(state.SettingsPolicy) })},
			{Label: i18n.T("menu.settings.audit"), Click: run(func() { a.OpenSettings(state.SettingsAudit) })},
			{Label: i18n.T("menu.settings.about"), Click: run(func() { a.OpenSettings(state.SettingsAbout) })},
			mygo.Separator(),
			{Role: mygo.RoleToggleFullScreen},
		}},
		{Role: mygo.RoleWindowMenu},
	})
	mygo.App.SetMenu(menu)
}

// trayMenu builds the tray menu. It is rebuilt when the UI language changes.
func trayMenu(a *state.State, win *mygo.Window) *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: i18n.T("tray.open"), Click: func(*mygo.MenuItem, *mygo.Window) {
			win.Show()
			win.Focus()
		}},
		{Label: i18n.T("tray.settings"), Click: func(*mygo.MenuItem, *mygo.Window) {
			a.Post(func() { a.OpenSettings(a.Settings.Tab) })
			win.Show()
			win.Focus()
		}},
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	})
}
