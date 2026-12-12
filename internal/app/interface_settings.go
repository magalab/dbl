package app

import (
	"fmt"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/magalab/dbl/internal/preferences"
)

const defaultEditorFontSize = 13 // MyGo editor fallback.

func (app *workbench) applyInterfaceTheme() {
	c := ui.Current()
	if app.interfaceSettings.FontFamily == "" && app.interfaceSettings.FontSize == 0 {
		return
	}
	current := ui.Untrack(func() ui.Theme {
		return *c.Theme()
	})
	theme := current
	if app.interfaceSettings.FontFamily != "" {
		theme.Font = app.interfaceSettings.FontFamily
	}
	if app.interfaceSettings.FontSize != 0 {
		theme.FontSize = app.interfaceSettings.FontSize
	}
	if theme.Font != current.Font || theme.FontSize != current.FontSize {
		c.SetTheme(&theme)
	}
}

func (app *workbench) applyEditorFont(state *editor.State) {
	state.Font.Family = app.interfaceSettings.EditorFont
	state.Font.Size = app.interfaceSettings.EditorFontSize
	state.Refresh()
}

func (app *workbench) interfaceSettingsUI(defaultFontSize float32) {
	ui.Text(app.localized("更改会自动保存。 ")).Style(s.TextColor(s.Palette.TextMuted))
	if app.interfaceSaveFailed {
		ui.Text(app.localized("保存界面设置失败")).Style(s.TextColor(s.Palette.Danger))
	}
	app.startupModeSetting()
	if runtime.GOOS == "windows" {
		app.settingRow("关闭窗口时最小化到托盘", func() {
			closeToTray := ui.NewSignal(app.interfaceDraft.CloseToTray)
			ui.Switch(closeToTray, "").Label(app.localized("关闭窗口时最小化到托盘")).
				Tooltip(app.localized("关闭窗口后，左键点击托盘图标可恢复窗口，右键可打开菜单。")).Disabled(app.interfaceSaving).
				OnChange(func() {
					app.interfaceDraft.CloseToTray = closeToTray.Peek()
					app.saveInterfaceSettings()
				})
		})
	}
	app.fontSettingsGroup(false, defaultFontSize)
	app.fontSettingsGroup(true, defaultEditorFontSize)
}

func (app *workbench) startupModeSetting() {
	c := ui.Current()
	modes := [...]string{"normal", "maximized", "fullscreen"}
	labels := [...]string{"正常", "最大化", "全屏"}
	icons := [...]string{"win-normal", "win-maximize", "win-fullscreen"}
	selected := ui.NewSignal(max(0, slices.Index(modes[:], app.interfaceDraft.StartupMode)))
	theme := c.Theme()
	app.settingRow("窗口启动方式", func() {
		control := ui.SegmentedBase(selected)
		track := control.Group.Style(s.Padding(2), s.Gap(2), s.Align(s.Stretch),
			s.Radius(theme.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface)).
			Label(app.localized("窗口启动方式")).Disabled(app.interfaceSaving)
		track.Children(func() {
			for i, label := range labels {
				name := app.localized(label)
				detail := app.localized("窗口启动方式在下次打开应用时生效。")
				segment := control.Segment().Style(s.Width(34), s.Height(26), s.Radius(max(0, theme.Radius-2))).
					Label(name).Tooltip(name + "\n" + detail)
				if i == selected.Peek() {
					segment.Style(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
				} else {
					segment.Style(s.Hover(s.Background(s.Palette.SurfaceHover)))
				}
				segment.Children(func() { ui.Icon(actionIcons[icons[i]]).Style(s.Width(16), s.Height(16)) })
			}
		})
		track.OnChange(func() {
			app.interfaceDraft.StartupMode = modes[selected.Peek()]
			app.saveInterfaceSettings()
		})
	})
}

func (app *workbench) fontSettingsGroup(code bool, defaultSize float32) {
	fontLabel, sizeLabel := "界面字体", "界面字号"
	family, size := &app.interfaceDraft.FontFamily, &app.interfaceDraft.FontSize
	preview, previewLabel := "DBL 数据工作台 · Aa 0123", "界面字体预览"
	if code {
		fontLabel, sizeLabel = "编辑器字体", "编辑器字号"
		family, size = &app.interfaceDraft.EditorFont, &app.interfaceDraft.EditorFontSize
		preview, previewLabel = "SELECT 名称, id FROM users;", "编辑器字体预览"
	}

	app.settingRow(fontLabel, func() { app.fontPreference(fontLabel, family, code) })
	app.settingRow(sizeLabel, func() { app.fontSizePreference(sizeLabel, size, defaultSize) })
	font := *family
	if code && font == "" {
		font = "monospace"
	}
	ui.Text(app.localized(preview)).Style(s.Font(font), s.FontSize(app.previewFontSize(code, defaultSize)), s.Width(s.Fill), s.Padding(5, 10), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(s.Palette.
		TextMuted)).Label(app.localized(previewLabel))
}

func (app *workbench) previewFontSize(code bool, defaultSize float32) float32 {
	if code {
		if app.interfaceDraft.EditorFontSize != 0 {
			return app.interfaceDraft.EditorFontSize
		}
		return defaultSize
	}
	if app.interfaceDraft.FontSize != 0 {
		return app.interfaceDraft.FontSize
	}
	return defaultSize
}

func (app *workbench) fontPreference(label string, value *string, code bool) {
	defaultLabel := app.localized("系统默认")
	if code {
		defaultLabel = app.localized("系统等宽字体")
	}
	options := []string{defaultLabel}
	for _, family := range app.fontFamilies {
		if !code || family.Monospaced {
			options = append(options, family.Name)
		}
	}
	initialSelected := *value
	if initialSelected == "" {
		initialSelected = defaultLabel
	} else if !slices.Contains(options, initialSelected) {
		options = append(options, initialSelected)
	}
	selected := ui.NewSignal(initialSelected)
	picker := ui.Combobox(selected, options).Style(s.Width(208), s.MinWidth(0)).Label(app.localized(label))
	picker.Disabled(app.interfaceSaving)
	picker.OnChange(func() {
		chosen := selected.Peek()
		*value = chosen
		if chosen == defaultLabel {
			*value = ""
		}
		app.saveInterfaceSettings()
	})
}

func (app *workbench) fontSizePreference(label string, value *float32, defaultSize float32) {
	initialText := ""
	if *value != 0 {
		initialText = strconv.FormatFloat(float64(*value), 'f', -1, 32)
	}
	textSig := ui.NewSignal(initialText)
	invalidSig := ui.NewSignal(false)
	column := ui.Column().Style(s.Width(208), s.MinWidth(0), s.Gap(4))
	column.Children(func() {
		defaultLabel := fmt.Sprintf(app.localized("系统默认（%g）"), defaultSize)
		input := ui.TextInput(textSig).
			Placeholder(defaultLabel).
			OnChange(func() {
				invalidSig.Set(false)
			}).
			OnSubmit(func() {
				text := strings.TrimSpace(textSig.Peek())
				var size int
				invalid := false
				if text != "" {
					n, err := strconv.Atoi(text)
					invalid = err != nil || n < 10 || n > 32
					size = n
				}
				invalidSig.Set(invalid)
				if !invalid && *value != float32(size) {
					*value = float32(size)
					app.saveInterfaceSettings()
				}
			})
		input.Style(s.Width(s.Fill)).Label(app.localized(label)).
			Tooltip(defaultLabel + "\n" + app.localized("输入字号后按回车保存，留空恢复系统默认。")).
			Disabled(app.interfaceSaving)
		ui.Show(invalidSig, func() {
			ui.Text(app.localized("请输入 10 到 32 之间的整数。")).Style(s.TextColor(s.Palette.Danger))
		})
	})
}

func (app *workbench) saveInterfaceSettings() {
	if app.preferences == nil || app.window == nil || app.interfaceSaving {
		return
	}
	store, settings := app.preferences, app.interfaceDraft
	if settings.StartupMode == "" {
		settings.StartupMode = "normal"
	}
	app.interfaceSaving = true
	app.interfaceSaveFailed = false
	app.preferenceRevision++
	revision := app.preferenceRevision
	go func() {
		err := store.SetInterface(settings, revision)
		mygo.RunOnMain(func() {
			if app.shuttingDown || app.preferences != store {
				return
			}
			app.finishInterfaceSettingsSave(settings, err)
			if err == nil {
				app.syncTray()
			}
			app.invalidateSettingsWindow()
			app.window.Invalidate()
		})
	}()
}

func (app *workbench) finishInterfaceSettingsSave(settings preferences.InterfaceSettings, err error) {
	app.interfaceSaving = false
	app.interfaceSaveFailed = err != nil
	if err != nil {
		app.interfaceDraft = app.interfaceSettings
		app.reportError("保存界面设置失败", err)
		return
	}
	app.interfaceSettings, app.interfaceDraft = settings, settings
	app.status = app.localized("界面设置已保存。")
}
