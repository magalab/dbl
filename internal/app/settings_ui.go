package app

import (
	"runtime"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/preferences"
)

func (app *workbench) openSettings() {
	if app.window == nil {
		return
	}
	if app.settingsWindow != nil {
		app.settingsWindow.Show()
		app.settingsWindow.Focus()
		return
	}
	app.interfaceDraft = app.interfaceSettings
	if app.fontFamilies == nil {
		app.fontFamilies = ui.FontFamilies()
	}
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:     app.localized("设置"),
		Width:     520,
		Height:    500,
		MinWidth:  480,
		MinHeight: 420,
		Parent:    app.window,
		// Reset the old oversized settings-window frame once; subsequent
		// user resizing is remembered under this key.
		StateKey:      "dbl-settings-v2",
		TitleBarStyle: mygo.TitleBarHiddenInset,
		Content:       ui.View(app.settingsView),
	})
	app.settingsWindow = win
	win.OnClosed(func() {
		if app.settingsWindow == win {
			app.settingsWindow = nil
		}
	})
	win.Show()
	win.Focus()
}

func (app *workbench) openAISettings() {
	app.settingsTab = "ai"
	app.refreshUI()
	app.openSettings()
}

func (app *workbench) invalidateSettingsWindow() {
	app.refreshUI()
	if app.settingsWindow != nil {
		app.settingsWindow.Invalidate()
	}
}

func (app *workbench) settingsView() {
	c := ui.Current()
	closeSettings := func() {
		if app.settingsWindow != nil {
			app.settingsWindow.Close()
		}
	}
	ui.Shortcut(0, ui.KeyEscape, closeSettings)
	ui.Shortcut(ui.Cmd, ui.KeyW, closeSettings)
	defaultFontSize := currentTheme().FontSize
	ui.Effect(func() {
		_ = app.uiRevision()
		app.applyInterfaceTheme()
	})
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		app.dynamic(func() {
			bar := c.TitleBar().Get()
			ui.Row().Style(s.Width(s.Fill), s.Height(max(bar.Height, currentTheme().FontSize+18)), s.Padding(0, bar.Right+12, 0, bar.Left+12), s.Gap(8), s.Align(s.Center)).DragWindow().Children(func() {
				for _, tab := range [...]struct{ id, label, icon string }{
					{"general", "常规", "settings"},
					{"interface", "界面", "win-maximize"},
					{"shortcuts", "快捷键", "keyboard"},
					{"ai", "AI 助手", "sparkle"},
				} {
					tabID := tab.id
					button := iconButton(app.localized(tab.label), actionIcons[tab.icon]).
						Style(s.Width(34), s.Height(30), s.Padding(6), s.NoShrink(true)).Role(ui.RoleTab).Selected(app.settingsTab == tabID)
					button.OnClick(func() {
						app.settingsTab = tabID
						app.refreshUI()
					})
				}
			})
			ui.ScrollView().Style(s.Grow(1)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(10)).Children(func() {
					switch app.settingsTab {
					case "interface":
						app.interfaceSettingsUI(defaultFontSize)
					case "ai":
						app.aiProviderSettings()
					case "shortcuts":
						app.settingsShortcut("新建连接…", "N")
						app.settingsShortcut("打开 SQLite 文件…", "O")
						app.settingsShortcut("新建查询工作区", "T")
						app.settingsShortcut("执行 SQL", "Enter")
						app.settingsShortcut("打开设置…", ",")
						app.settingsShortcut("左侧边栏", "B")
						app.settingsShortcut("AI 助手", "Shift + B")
					default:
						app.generalSettings()
					}
				})
			})
		})
	})
}

func (app *workbench) settingRow(label string, controls func()) {
	ui.Row().Style(s.Width(s.Fill), s.MinHeight(32), s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Text(app.localized(label)).Style(s.Grow(1), s.MinWidth(0))
		controls()
	})
}

func (app *workbench) generalSettings() {
	app.settingRow("外观", func() {
		for _, option := range []struct{ value, label, icon string }{
			{"system", "外观：跟随系统", "system"},
			{"light", "外观：浅色", "sun"},
			{"dark", "外观：深色", "moon"},
		} {
			button := iconButton(app.localized(option.label), actionIcons[option.icon])
			button.Selected(app.appearance == option.value)
			button.Disabled(app.busy || app.exporting || app.dialogOpen || app.preferences == nil)
			button.OnClick(func() {
				defer app.refreshUI()
				app.setAppearance(option.value)
			})
		}
	})
	app.settingRow("语言", func() {
		label, current, next := "切换语言 · English", "简体中文", "en"
		if app.language == "en" {
			label, current, next = "切换语言 · 中文", "English", "zh"
		}
		ui.Text(current).Style(s.TextColor(s.Palette.TextMuted))
		button := iconButton(app.localized(label), actionIcons["languages"]).Style(s.BorderWidth(0))
		button.Disabled(app.busy || app.exporting || app.dialogOpen || app.preferences == nil)
		button.OnClick(func() {
			app.setLanguage(next)
		})
	})
	app.settingRow("SQL 草稿", func() {
		enabled := ui.NewSignal(app.queryDraftsEnabled)
		ui.Switch(enabled, "").Label(app.localized("自动保存并恢复 SQL 草稿")).
			Tooltip(app.localized("SQL 草稿保存详情")).Disabled(app.queryDraftsSaving || app.preferences == nil).
			OnChange(func() {
				app.setQueryDraftsEnabled(enabled.Peek())
				app.refreshUI()
			})
	})
	app.settingRow("查询历史", func() {
		detail := app.localized("默认关闭。开启后会把 SQL 文本、时间、行数和状态写入本机设置文件；SQL 可能包含敏感值。关闭会删除已保存历史。")
		app.switchToggle(&app.queryHistoryEnabled, "").Label(app.localized("将最近查询 SQL 保存在本机")).Tooltip(detail).
			Disabled(app.busy || app.exporting || app.dialogOpen || app.queryHistorySaving || app.cursor != nil || app.preferences == nil).
			OnChange(func() {
				app.setQueryHistoryEnabled(app.queryHistoryEnabled)
			})
	})
	app.settingRow("表格写入", func() {
		enabled := ui.NewSignal(!app.skipTableChangeConfirmation)
		detail := app.localized("提交前核对目标、事务和变更预览；关闭后点击提交修改将直接写入数据库。默认开启。")
		ui.Switch(enabled, "").Label(app.localized("提交表格修改前确认")).Tooltip(detail).
			Disabled(app.tableChangeConfirmationSaving || app.preferences == nil).
			OnChange(func() {
				app.setTableChangeConfirmationEnabled(enabled.Peek())
				app.refreshUI()
			})
	})
	app.settingRow("连接超时", func() {
		options := []int{5, 10, 15, 30, 60}
		labels := localizedOptions(app, []string{"5 秒", "10 秒", "15 秒", "30 秒", "60 秒"})
		selected := labels[2]
		for i, sec := range options {
			if sec == app.connectTimeoutSeconds {
				selected = labels[i]
				break
			}
		}
		sig := ui.NewSignal(selected)
		sel := ui.Select(sig, labels).Label(app.localized("连接超时")).Style(s.Width(140))
		sel.Disabled(app.timeoutSaving || app.preferences == nil)
		sel.OnChange(func() {
			chosen := sig.Peek()
			for i, lbl := range labels {
				if lbl == chosen {
					app.setTimeoutPreferences(options[i], app.queryTimeoutSeconds)
					break
				}
			}
		})
	})
	app.settingRow("查询超时", func() {
		options := []int{30, 60, 120, 300, 600}
		labels := localizedOptions(app, []string{"30 秒", "60 秒", "120 秒", "300 秒", "600 秒"})
		selected := labels[2]
		for i, sec := range options {
			if sec == app.queryTimeoutSeconds {
				selected = labels[i]
				break
			}
		}
		sig := ui.NewSignal(selected)
		sel := ui.Select(sig, labels).Label(app.localized("查询超时")).Style(s.Width(140))
		sel.Disabled(app.timeoutSaving || app.preferences == nil)
		sel.OnChange(func() {
			chosen := sig.Peek()
			for i, lbl := range labels {
				if lbl == chosen {
					app.setTimeoutPreferences(app.connectTimeoutSeconds, options[i])
					break
				}
			}
		})
	})
	app.settingRow("凭据存储", func() {
		enabled := ui.NewSignal(app.useSystemKeychain)
		detail := app.localized("开启后下次启动优先使用系统钥匙串保存密码、API key 和客户端私钥；不可用时自动回退到本机加密凭据库。")
		ui.Switch(enabled, "").Label(app.localized("优先使用系统钥匙串（重启生效）")).Tooltip(detail).
			Disabled(app.keychainSaving || app.preferences == nil).
			OnChange(func() {
				app.setUseSystemKeychain(enabled.Peek())
				app.refreshUI()
			})
	})
	app.updateSettingsUI()
}

func (app *workbench) setTimeoutPreferences(connectSec, querySec int) {
	if app.preferences == nil || app.timeoutSaving {
		return
	}
	connectSec = preferences.NormalizeConnectTimeoutSeconds(connectSec)
	querySec = preferences.NormalizeQueryTimeoutSeconds(querySec)
	prevConnect, prevQuery := app.connectTimeoutSeconds, app.queryTimeoutSeconds
	app.connectTimeoutSeconds = connectSec
	app.queryTimeoutSeconds = querySec
	app.timeoutSaving = true
	app.preferenceRevision++
	revision := app.preferenceRevision
	store := app.preferences
	go func() {
		err := store.SetTimeouts(connectSec, querySec, revision)
		app.updateUI(func() {
			app.timeoutSaving = false
			app.invalidateSettingsWindow()
			if err != nil {
				app.connectTimeoutSeconds, app.queryTimeoutSeconds = prevConnect, prevQuery
				app.reportError("保存超时设置失败", err)
				return
			}
			app.status = app.localized("超时设置已保存。")
		})
	}()
}

func (app *workbench) setUseSystemKeychain(enabled bool) {
	if app.preferences == nil || app.keychainSaving {
		return
	}
	previous := app.useSystemKeychain
	app.useSystemKeychain = enabled
	app.keychainSaving = true
	app.preferenceRevision++
	revision := app.preferenceRevision
	store := app.preferences
	go func() {
		err := store.SetUseSystemKeychain(enabled, revision)
		app.updateUI(func() {
			app.keychainSaving = false
			app.invalidateSettingsWindow()
			if err != nil {
				app.useSystemKeychain = previous
				app.reportError("保存凭据存储设置失败", err)
				return
			}
			app.status = app.localized("凭据存储设置已保存；重启后生效。")
		})
	}()
}

func (app *workbench) settingsShortcut(label, keys string) {
	ui.Row().Style(s.Width(s.Fill), s.MinHeight(28), s.Gap(12), s.Align(s.Center)).Children(func() {
		modifier := "Ctrl"
		if runtime.GOOS == "darwin" {
			modifier = "⌘"
		}
		ui.Text(app.localized(label)).Style(s.Grow(1), s.SingleLine(true))
		ui.Text(modifier+" + "+keys).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	})
}

func (app *workbench) aiProviderSettings() {
	app.aiProviderPicker(true)
	app.settingRow("HTTPS endpoint", func() {
		app.textInput(&app.aiEndpoint).
			Placeholder(app.localized("https://provider.example/v1/chat/completions")).Style(s.Width(260), s.MinWidth(0)).
			Label(app.localized("HTTPS endpoint")).
			Disabled(app.aiRunning || app.aiPrepared || app.busy || app.exporting || app.dialogOpen)
	})
	app.aiModelSelector()
	app.settingRow("API key", func() {
		app.textInput(&app.aiAPIKey).Placeholder(app.localized("留空保留已保存 key")).Password(true).Style(s.Width(260), s.MinWidth(0)).
			Label(app.localized("API key（仅存入本机加密凭据库）")).
			Disabled(app.aiRunning || app.aiPrepared || app.busy || app.exporting || app.dialogOpen || app.aiRemoveKey).
			OnChange(func() {
				delete(app.aiModelCache, app.aiModelCacheKey())
			})
	})
	if app.aiAPIKey != "" {
		clearKey := ui.Button(app.localized("清除未保存 API key"))
		clearKey.Disabled(app.aiRunning || app.aiPrepared || app.busy || app.exporting || app.dialogOpen)
		clearKey.OnClick(func() {
			app.aiAPIKey = ""
			app.status = app.localized("未保存的 AI API key 已清除。 ")
			app.refreshUI()
		})
	}
	if app.aiSettings.APIKeyRef != "" {
		ui.Text(app.localized("已保存 API key 将保留；配置文件只保存引用。")).Style(s.TextColor(s.Palette.TextMuted))
		app.settingRow("保存时移除已保存 API key", func() {
			app.switchToggle(&app.aiRemoveKey, "").Label(app.localized("保存时移除已保存 API key")).
				Disabled(app.aiRunning || app.aiPrepared || app.busy || app.exporting || app.dialogOpen || app.aiEnabled || app.aiAPIKey != "")
		})
	}
	app.settingRow("启用 AI", func() {
		detail := app.localized("启用 AI（请求会发送到上方 provider）")
		app.switchToggle(&app.aiEnabled, "").Label(detail).Tooltip(detail).
			Disabled(app.aiRunning || app.aiPrepared || app.busy || app.exporting || app.dialogOpen)
	})

	save := ui.PrimaryButton(app.localized("保存 AI 设置"))
	save.Disabled(app.aiRunning || app.aiPrepared || app.busy || app.exporting || app.dialogOpen || app.preferences == nil)
	save.OnClick(func() {
		app.saveAISettings()
		app.refreshUI()
	})
}

func setAppearanceSource(appearance string) {
	switch appearance {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}
