package app

import (
	"fmt"
	"net/url"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/credentials"
	"github.com/magalab/dbl/internal/preferences"
)

func aiProviderUsesKey(providers []preferences.AIProvider, ref string) bool {
	for _, p := range providers {
		if p.APIKeyRef == ref {
			return true
		}
	}
	return false
}

func (app *workbench) aiProviderNameDirty() bool {
	for _, p := range app.aiProviders {
		if p.ID == app.aiProviderID {
			return strings.TrimSpace(app.aiProviderName) != p.Name
		}
	}
	return strings.TrimSpace(app.aiProviderName) != ""
}

func (app *workbench) beginAIProviderAdd() {
	// Keep the saved selection visible while editing a separate new-provider draft.
	app.aiProviderNew = true
	app.aiProviderName = ""
	app.aiSettings = preferences.AISettings{}
	app.aiEnabled = false
	app.aiEndpoint, app.aiModel, app.aiAPIKey = "", "", ""
	app.aiRemoveKey = false
	app.aiModelsError = ""
	app.invalidateSettingsWindow()
}

func (app *workbench) loadAIProvider(p preferences.AIProvider) {
	app.aiModelsError = ""
	app.aiProviderID, app.aiProviderName, app.aiProviderNew = p.ID, p.Name, false
	app.aiProviderNameEditing = false
	app.aiSettings, app.aiEnabled = p.AISettings, p.Enabled
	app.aiEndpoint, app.aiModel, app.aiAPIKey, app.aiRemoveKey = p.Endpoint, p.Model, "", false
	app.invalidateSettingsWindow()
}

func aiProviderDisplayNames(providers []preferences.AIProvider) []string {
	counts := make(map[string]int, len(providers))
	for _, p := range providers {
		counts[strings.TrimSpace(p.Name)]++
	}
	result := make([]string, len(providers))
	used := make(map[string]int)
	for i, p := range providers {
		name := strings.TrimSpace(p.Name)
		if counts[name] > 1 {
			host := ""
			if endpoint, err := url.Parse(p.Endpoint); err == nil {
				host = endpoint.Hostname()
			}
			if host != "" {
				name += " · " + host
			}
		}
		used[name]++
		if used[name] > 1 {
			name += fmt.Sprintf(" (%d)", used[name])
		}
		result[i] = name
	}
	return result
}

func (app *workbench) aiProviderPicker(settings bool) {
	if !settings {
		if len(app.aiProviders) == 0 {
			ui.Text(app.localized("添加 provider 后开始对话")).Style(s.TextColor(s.Palette.TextMuted))
		} else {
			options := aiProviderDisplayNames(app.aiProviders)
			selected := ""
			for i, p := range app.aiProviders {
				if p.ID == app.aiDefaultProviderID {
					selected = options[i]
				}
			}
			previous := selected
			selectedSig := ui.NewSignal(selected)
			picker := ui.Select(selectedSig, options).Label(app.localized("AI provider")).Style(s.Grow(1), s.MinWidth(120))
			picker.Disabled(app.aiRunning || app.busy || app.exporting || app.dialogOpen || app.aiSettingsDirty())
			picker.OnChange(func() {
				chosen := selectedSig.Peek()
				if chosen != previous {
					for i, option := range options {
						if option == chosen {
							p := app.aiProviders[i]
							if app.persistAIProviders(app.aiProviders, p.ID) {
								app.loadAIProvider(p)
								app.refreshUI()
							}
							break
						}
					}
				}
			})
		}
		if len(app.aiProviders) > 0 && !app.aiSettings.Enabled {
			ui.Text(app.localized("AI 助手未启用")).Style(s.TextColor(s.Palette.TextMuted))
		}
		if app.aiSettingsDirty() {
			ui.Text(app.localized("请先保存或取消 provider 修改")).Style(s.TextColor(s.Palette.TextMuted))
		}
		return
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(app.localized("AI provider")).Role(ui.RoleHeading).Level(3).Style(s.Grow(1))
			add := iconButton(app.localized("添加 provider"), actionIcons["add"]).Style(s.Width(30), s.Height(30), s.Padding(4))
			add.Disabled(app.aiRunning || app.busy || app.exporting || app.dialogOpen || app.aiSettingsDirty() || app.aiProviderNew)
			add.OnClick(func() {
				defer app.refreshUI()
				app.beginAIProviderAdd()
			})
			if app.aiSettingsDirty() {
				cancel := iconButton(app.localized("取消修改"), actionIcons["close"]).Style(s.Width(30), s.Height(30), s.Padding(4))
				cancel.Disabled(app.aiRunning || app.busy || app.exporting || app.dialogOpen)
				cancel.OnClick(func() {
					defer app.refreshUI()
					app.cancelAIProviderEdit()
				})
			}
		})
		for _, provider := range app.aiProviders {
			provider := provider
			isDefault := provider.ID == app.aiDefaultProviderID
			isEditing := provider.ID == app.aiProviderID
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
				if isEditing && app.aiProviderNameEditing {
					name := app.textInput(&app.aiProviderName).Placeholder(app.localized("provider 名称，例如 DeepSeek"))
					name.Style(s.Grow(1), s.MinWidth(0)).Disabled(app.aiRunning || app.busy || app.exporting || app.dialogOpen)
				} else {
					selectProvider := ui.Button("").Style(s.Grow(1), s.MinWidth(0)).Selected(isEditing).Tooltip(app.localized("双击重命名 provider"))
					selectProvider.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Padding(5, 10)).Children(func() { ui.Text(provider.Name).Style(s.Grow(1)) })
					})
					selectProvider.Disabled(app.aiRunning || app.busy || app.exporting || app.dialogOpen || app.aiSettingsDirty())
					selectProvider.OnPointer(func(ev ui.PointerEvent) {
						if ev.Kind == ui.PointerPress && ev.Clicks >= 2 {
							if !isEditing {
								app.loadAIProvider(provider)
							}
							app.aiProviderNameEditing = true
							app.invalidateSettingsWindow()
						}
					})
					selectProvider.OnClick(func() {
						if !isEditing {
							app.loadAIProvider(provider)
							app.refreshUI()
						}
					})
				}

				defaultLabel := "设为默认"
				if isDefault {
					defaultLabel = "默认"
				}
				setDefault := ui.Button(app.localized(defaultLabel)).Style(s.Padding(5, 8))
				setDefault.Disabled(isDefault || app.aiRunning || app.busy || app.exporting || app.dialogOpen || app.aiSettingsDirty())
				setDefault.OnClick(func() {
					defer app.refreshUI()
					app.setDefaultAIProvider(provider)
				})
				remove := iconButton(app.localized("删除 provider")+": "+provider.Name, actionIcons["trash"]).Style(s.Width(30), s.Height(30), s.Padding(4))
				remove.Disabled(app.aiRunning || app.busy || app.exporting || app.dialogOpen || app.aiSettingsDirty())
				remove.OnClick(func() {
					defer app.refreshUI()
					app.deleteAIProvider(provider.ID)
				})
			})
		}

		if app.aiProviderNew {
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
				name := app.textInput(&app.aiProviderName).Placeholder(app.localized("provider 名称，例如 DeepSeek"))
				name.Style(s.Grow(1), s.MinWidth(0)).Disabled(app.aiRunning || app.busy || app.exporting || app.dialogOpen)
				cancel := iconButton(app.localized("取消新增 provider"), actionIcons["close"]).Style(s.Width(30), s.Height(30), s.Padding(4))
				cancel.Disabled(app.aiRunning || app.busy || app.exporting || app.dialogOpen)
				cancel.OnClick(func() {
					defer app.refreshUI()
					app.cancelAIProviderEdit()
				})
			})
		}
		if len(app.aiProviders) == 0 && !app.aiProviderNew {
			ui.Text(app.localized("尚无 provider，请添加一个。 ")).Style(s.TextColor(s.Palette.TextMuted))
		}
		if app.aiSettingsDirty() && !app.aiProviderNew {
			ui.Text(app.localized("请先保存或取消 provider 修改")).Style(s.TextColor(s.Palette.TextMuted))
		}
	})
}

func (app *workbench) setDefaultAIProvider(provider preferences.AIProvider) {
	if app.aiSettingsDirty() || !app.persistAIProviders(app.aiProviders, provider.ID) {
		return
	}
	app.aiDefaultProviderID = provider.ID
	app.loadAIProvider(provider)
}

func (app *workbench) persistAIProviders(providers []preferences.AIProvider, activeID string) bool {
	if app.preferences == nil {
		return false
	}
	app.preferenceRevision++
	if err := app.preferences.SaveAIProviders(providers, activeID, app.preferenceRevision); err != nil {
		app.reportError("保存 AI 设置失败", err)
		return false
	}
	app.aiProviders = providers
	app.aiDefaultProviderID = activeID
	return true
}

func (app *workbench) cancelAIProviderEdit() {
	id := app.aiDefaultProviderID
	if app.preferences != nil {
		id = app.preferences.Settings().ActiveAIProviderID
	}
	for _, p := range app.aiProviders {
		if p.ID == id {
			app.loadAIProvider(p)
			return
		}
	}
	app.loadAIProvider(preferences.AIProvider{})
}

func (app *workbench) deleteAIProvider(id string) {
	if app.aiRunning || app.busy || app.aiSettingsDirty() {
		return
	}
	providers := make([]preferences.AIProvider, 0, len(app.aiProviders))
	var removed preferences.AIProvider
	for _, p := range app.aiProviders {
		if p.ID == id {
			removed = p
			continue
		}
		providers = append(providers, p)
	}
	if removed.ID == "" {
		return
	}
	wasDefault := app.aiDefaultProviderID == id
	wasEditing := app.aiProviderID == id
	activeID := app.aiDefaultProviderID
	if activeID == id {
		activeID = ""
		if len(providers) > 0 {
			activeID = providers[0].ID
		}
	}
	if !app.persistAIProviders(providers, activeID) {
		return
	}
	if wasDefault || wasEditing {
		next := preferences.AIProvider{}
		for _, p := range providers {
			if p.ID == app.aiDefaultProviderID {
				next = p
				break
			}
		}
		if next.ID == "" && len(providers) > 0 {
			next = providers[0]
		}
		app.loadAIProvider(next)
	}
	if removed.APIKeyRef != "" && !aiProviderUsesKey(providers, removed.APIKeyRef) && app.vault != nil {
		if err := app.vault.Delete(credentials.Reference(removed.APIKeyRef)); err != nil {
			app.reportError("清理 AI 密钥失败", err)
		}
	}
}
