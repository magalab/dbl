package app

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/assistant"
	"github.com/magalab/dbl/internal/credentials"
	"github.com/magalab/dbl/internal/preferences"
)

func (app *workbench) aiModelCacheKey() string {
	return app.aiProviderID + "\n" + strings.TrimRight(strings.TrimSpace(app.aiEndpoint), "/")
}

func (app *workbench) fetchAIModels() {
	if app.busy || app.aiRunning || app.aiModelsLoading || app.aiRemoveKey {
		return
	}
	key := []byte(app.aiAPIKey)
	ref, endpoint, cacheKey := app.aiSettings.APIKeyRef, app.aiEndpoint, app.aiModelCacheKey()
	app.aiModelsLoading, app.busy, app.aiModelsError = true, true, ""
	ctx, cancel := app.withTaskTimeout(20 * time.Second)
	go func() {
		defer cancel()
		var err error
		if len(key) == 0 {
			key, err = app.vault.Load(credentials.Reference(ref))
		}
		defer clear(key)
		var models []string
		if err == nil {
			models, err = (assistant.OpenAICompatible{Endpoint: endpoint, APIKey: key}).Models(ctx)
		}
		app.updateUI(func() {
			app.aiModelsLoading, app.busy = false, false
			if err != nil {
				app.aiModelsError = app.localized("获取失败，可手动填写模型名称")
			} else {
				if app.aiModelCache == nil {
					app.aiModelCache = make(map[string][]string)
				}
				app.aiModelCache[cacheKey] = models
			}
			app.invalidateSettingsWindow()
			if app.window != nil {
				app.window.Invalidate()
			}
		})
	}()
}

func (app *workbench) aiModelSelector() {
	models := app.aiModelCache[app.aiModelCacheKey()]
	app.settingRow("模型名称", func() {
		ui.Row().Style(s.Width(260), s.Gap(8), s.Align(s.Center)).Children(func() {
			app.autocompleteInput(&app.aiModel, models).Placeholder(app.localized("输入或选择模型")).Label(app.localized("模型名称")).Style(s.Grow(1), s.MinWidth(0)).Disabled(app.busy || app.aiRunning || app.exporting || app.dialogOpen)
			app.aiModelFetchButton()
		})
	})
	if app.aiModelsError != "" {
		ui.Text(app.aiModelsError).Style(s.TextColor(s.Palette.TextMuted))
	}
}

func (app *workbench) aiWorkspaceModelSelector() {
	models := app.aiModelCache[app.aiModelCacheKey()]
	options := append([]string(nil), models...)
	selected := app.aiModel
	if selected != "" {
		found := false
		for _, model := range options {
			if model == selected {
				found = true
				break
			}
		}
		if !found {
			options = append([]string{selected}, options...)
		}
	} else if len(options) == 0 {
		selected = app.localized("刷新模型列表后选择")
		options = []string{selected}
	}
	previous := selected

	selectedSig := ui.NewSignal(selected)
	ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
		picker := ui.Select(selectedSig, options).Label(app.localized("模型")).Style(s.Grow(1), s.MinWidth(100))
		picker.Disabled(len(models) == 0 || app.busy || app.aiRunning || app.exporting || app.dialogOpen || app.aiSettingsDirty())
		picker.OnChange(func() {
			chosen := selectedSig.Peek()
			if chosen != previous {
				app.switchAIModel(chosen)
				app.refreshUI()
			}
		})

		refreshLabel := "刷新模型列表"
		if app.aiModelsLoading {
			refreshLabel = "正在获取模型…"
		}
		refresh := iconButton(app.localized(refreshLabel), actionIcons["refresh"]).Style(s.Width(30), s.Height(30), s.Padding(4))
		refresh.Disabled(app.busy || app.aiRunning || app.exporting || app.dialogOpen || app.aiRemoveKey || strings.TrimSpace(app.aiEndpoint) == "" || (app.aiAPIKey == "" && app.aiSettings.APIKeyRef == ""))
		refresh.OnClick(func() {
			app.fetchAIModels()
			app.refreshUI()
		})
	})
	if app.aiModelsError != "" {
		ui.Text(app.aiModelsError).Style(s.TextColor(s.Palette.TextMuted))
	}
}

func (app *workbench) aiModelFetchButton() {
	label := "获取模型"
	if app.aiModelsLoading {
		label = "正在获取模型…"
	}
	fetch := iconButton(app.localized(label), actionIcons["refresh"]).Style(s.Width(30), s.Height(30), s.Padding(4))
	fetch.Disabled(app.busy || app.aiRunning || app.exporting || app.dialogOpen || app.aiRemoveKey || strings.TrimSpace(app.aiEndpoint) == "" || (app.aiAPIKey == "" && app.aiSettings.APIKeyRef == ""))
	fetch.OnClick(func() {
		defer app.refreshUI()
		app.fetchAIModels()
	})
}

func (app *workbench) switchAIModel(model string) {
	if app.busy || app.aiRunning || app.aiSettingsDirty() {
		return
	}
	providers := append([]preferences.AIProvider(nil), app.aiProviders...)
	for i := range providers {
		if providers[i].ID == app.aiProviderID {
			providers[i].Model = model
			if app.persistAIProviders(providers, app.aiDefaultProviderID) {
				app.loadAIProvider(providers[i])
			}
			return
		}
	}
}
