package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (app *workbench) redisKeyEditorModal() {
	app.dialog(&app.showRedisKeyEditor, nil, func(_ ui.Element) {
		ui.Column().Style(s.Width(440), s.MaxHeight(s.Percent(90)), s.Padding(10), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(app.localized("新增键")).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(2)
				close := iconButton(app.localized("关闭"), actionIcons["close"]).Style(s.Width(30), s.Height(30), s.Padding(4))
				close.OnClick(func() {
					app.showRedisKeyEditor = false
					app.refreshUI()
				})
			})

			usesEntries := app.redisNewType == "hash" || app.redisNewType == "list" || app.redisNewType == "set" || app.redisNewType == "zset" || app.redisNewType == "stream"
			needsScroll := usesEntries && len(app.redisNewEntries) > 4
			renderEntries := func() {
				ui.Column().Style(s.Gap(8)).Children(func() {
					for i := range app.redisNewEntries {
						i := i
						ui.Row().Style(s.Gap(6)).Children(func() {
							switch app.redisNewType {
							case "hash", "stream":
								field := app.textInput(&app.redisNewEntries[i].Field).Placeholder(app.localized("字段名")).Label(app.localized("字段名")).Style(s.Grow(1))
								field.Disabled(app.busy || app.dialogOpen)
							case "zset":
								score := app.textInput(&app.redisNewEntries[i].Score).Placeholder("0").Style(s.Width(125)).Label(app.localized("分数"))
								score.Disabled(app.busy || app.dialogOpen)
							}
							value := app.textInput(&app.redisNewEntries[i].Value).Placeholder(app.localized("值")).Label(app.localized("值")).Style(s.Grow(1))
							value.Disabled(app.busy || app.dialogOpen)
							if len(app.redisNewEntries) > 1 {
								remove := iconButton(app.localized("移除条目"), actionIcons["trash"])
								remove.Disabled(app.busy || app.dialogOpen)
								remove.OnClick(func() {
									if i >= 0 && i < len(app.redisNewEntries) && len(app.redisNewEntries) > 1 {
										app.redisNewEntries = append(app.redisNewEntries[:i], app.redisNewEntries[i+1:]...)
										app.refreshUI()
									}
								})
							}
						})
					}
				})
			}

			ui.Column().Style(s.Gap(8), s.Padding(1, 12, 1, 1)).Children(func() {
				key := app.textInput(&app.redisNewKey).Placeholder(app.localized("键名")).Label(app.localized("键名"))
				key.Disabled(app.busy || app.dialogOpen)
				typeLabels := []string{"String", "Hash", "List", "Set", "Sorted Set", "Stream", "JSON"}
				app.redisNewTypeChoice = app.redisNewTypeLabel(app.redisNewType)
				modeOptions := []string{app.localized("永不过期"), app.localized("TTL 秒数")}
				if app.redisTTLModeUsesSeconds(app.redisNewTTLMode) {
					app.redisNewTTLMode = app.localized("TTL 秒数")
				} else {
					app.redisNewTTLMode = app.localized("永不过期")
				}
				ui.Row().Style(s.Gap(8)).Children(func() {
					typeSelect := app.selectInput(&app.redisNewTypeChoice, typeLabels).Label(app.localized("键类型")).Style(s.Width(110))
					typeSelect.Disabled(app.busy || app.dialogOpen)
					typeSelect.OnChange(func() {
						app.redisNewType = app.redisNewTypeFromLabel(app.redisNewTypeChoice)
						if app.redisNewType == "json" {
							app.checkRedisJSONSupport()
						}
						app.refreshUI()
					})
					mode := app.selectInput(&app.redisNewTTLMode, modeOptions).Label(app.localized("过期时间")).Style(s.Width(122))
					mode.Disabled(app.busy || app.dialogOpen)
					if app.redisTTLModeUsesSeconds(app.redisNewTTLMode) {
						ttl := app.textInput(&app.redisNewTTLSeconds).Placeholder(app.localized("正整数秒")).Style(s.Width(88)).Label(app.localized("TTL 秒数"))
						ttl.Disabled(app.busy || app.dialogOpen)
					}
				})
				switch app.redisNewType {
				case "string":
					value := app.textArea(&app.redisNewValue).Lines(6, 12).Placeholder(app.localized("值")).Style(s.Width(s.Fill)).Label(app.localized("值"))
					value.Disabled(app.busy || app.dialogOpen)
				case "json":
					if app.redisJSONChecking {
						ui.Text(app.localized("正在检测 RedisJSON…")).Style(s.TextColor(s.Palette.TextMuted))
					} else if app.redisJSONSupportKnown && !app.redisJSONSupported {
						ui.Text(app.localized("该 Redis 服务器未加载或未授权 RedisJSON 模块。")).Style(s.TextColor(s.Palette.Danger))
						if app.redisJSONSupportError != "" {
							ui.Text(app.redisJSONSupportError).Style(s.TextColor(s.Palette.TextMuted)).Selectable()
						}
					} else {
						ui.Text(app.localized("RedisJSON 可用；输入有效 JSON 文本。")).Style(s.TextColor(s.Palette.Success))
					}
					jsonValue := app.textArea(&app.redisNewValue).Lines(6, 12).Placeholder(`{"name":"value"}`).Style(s.Width(s.Fill)).Label(app.localized("JSON 值"))
					jsonValue.Disabled(app.busy || app.dialogOpen || app.redisJSONChecking || !app.redisJSONSupported)
				case "hash", "list", "set", "zset", "stream":
					if app.redisNewType == "stream" {
						ui.Text(app.localized("Stream ID；输入 * 由 Redis 自动生成。")).Style(s.TextColor(s.Palette.TextMuted))
						streamID := app.textInput(&app.redisNewStreamID).Placeholder("*").Label(app.localized("条目 ID"))
						streamID.Disabled(app.busy || app.dialogOpen)
					}
					ui.Row().Style(s.Gap(8)).Children(func() {
						ui.Text(app.localized("条目")).Style(s.FontWeight(s.Bold), s.Grow(1))
						add := ui.Button("+ " + app.localized("添加条目"))
						add.Disabled(app.busy || app.dialogOpen)
						add.OnClick(func() {
							app.redisNewEntries = append(app.redisNewEntries, redisEntryDraft{})
							app.refreshUI()
						})
					})
					if needsScroll {
						ui.ScrollView().Style(s.MaxHeight(320), s.MinHeight(0)).Children(renderEntries)
					} else {
						renderEntries()
					}
				}
			})

			ui.Row().Style(s.Gap(6)).Children(func() {
				ui.Spacer().Style(s.Grow(1))
				cancel := ui.Button(app.localized("取消")).Style(s.Padding(5, 9))
				cancel.OnClick(func() {
					app.showRedisKeyEditor = false
					app.refreshUI()
				})
				_, validationErr := app.redisNewMutations()
				add := ui.PrimaryButton("+ " + app.localized("创建键")).Style(s.Padding(5, 9))
				add.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || validationErr != nil || app.redisNewType == "json" && (app.redisJSONChecking || !app.redisJSONSupported))
				add.OnClick(func() {
					app.createRedisKey()
					app.refreshUI()
				})
			})
		})
	})
}

func (app *workbench) redisNewTypeLabel(kind string) string {
	labels := map[string]string{
		"string": "String", "hash": "Hash", "list": "List",
		"set": "Set", "zset": "Sorted Set", "stream": "Stream", "json": "JSON",
	}
	if label := labels[kind]; label != "" {
		return label
	}
	return labels["string"]
}

func (app *workbench) redisNewTypeFromLabel(label string) string {
	for _, kind := range []string{"string", "hash", "list", "set", "zset", "stream", "json"} {
		if app.redisNewTypeLabel(kind) == label {
			return kind
		}
	}
	return "string"
}
