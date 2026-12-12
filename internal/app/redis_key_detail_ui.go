package app

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/connection"
)

func (app *workbench) redisKeyDetailPane() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
		if app.redisSelectedKey == "" {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center), s.Padding(20)).Children(func() {
				ui.Text(app.localized("选择一个键查看类型、TTL 和分页值内容。")).Style(s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		ui.Row().Style(s.Padding(7, 10), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Text(app.redisSelectedKey).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.Grow(1)).Role(ui.RoleHeading).Level(2)
			refresh := iconButton(app.localized("刷新键详情"), actionIcons["refresh"]).Style(s.Width(32), s.Height(30), s.Padding(4))
			refresh.Disabled(app.busy || app.dialogOpen)
			refresh.OnClick(func() {
				defer app.refreshUI()
				app.inspectRedisKey(app.redisSelectedKey)
			})
			remove := iconButton(app.localized("删除此键…"), actionIcons["trash"]).Style(s.Width(32), s.Height(30), s.Padding(4))
			remove.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
			remove.OnClick(func() {
				defer app.refreshUI()
				app.confirmDeleteRedisKey()
			})
		})
		ui.Row().Style(s.Padding(0, 10, 7, 10), s.Gap(8)).Children(func() {
			kind := app.redisInfo.Type
			if kind == "" {
				kind = app.localized("读取中")
			}
			ui.Text(strings.ToUpper(kind)).Style(s.TextColor(redisTypeColor(kind)))
			if app.redisInfo.Type != "" {
				ui.Text(app.localized("大小") + " " + app.localized(redisMemoryLabel(app.redisInfo.Length))).Style(s.TextColor(s.Palette.TextMuted))
			}
			ttl, expiringSoon, expired := app.redisKeyTTLPresentation(app.redisSelectedKey, app.redisInfo.TTL)
			if app.redisInfo.Type != "" {
				color := s.Palette.TextMuted
				if expiringSoon || expired {
					color = s.Palette.Danger
				}
				ui.Text(ttl).Style(s.TextColor(color))
			}
		})
		if app.redisInfo.Type == "string" || app.redisInfo.Type == "json" {
			app.redisStringValuePane()
			return
		}
		app.redisStructuredValuePane()
	})
}

func (app *workbench) redisStringValuePane() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 10, 10, 10), s.Gap(6)).Children(func() {
		value := app.textArea(&app.redisValueDraft).Lines(2, 5).Placeholder(app.localized("值")).Style(s.Width(s.Fill)).Label(app.localized("值"))
		value.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
		if app.redisPage.StringValueTruncated {
			ui.Text(app.localized("值超过 1 MiB，已截断显示。")).Style(s.TextColor(s.Palette.Warning))
		}
		ui.Row().Children(func() {
			ui.Spacer().Style(s.Grow(1))
			save := iconPrimaryButton(app.localized("保存值…"), actionIcons["save"]).Style(s.Width(34), s.Height(32), s.Padding(4))
			save.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || app.redisInfo.Type == "")
			save.OnClick(func() {
				defer app.refreshUI()
				app.writeRedisKey()
			})
		})
	})
}

func (app *workbench) redisStructuredValuePane() {
	entries := make([]connection.KeyValueEntry, 0, len(app.redisPage.Entries))
	filter := strings.ToLower(strings.TrimSpace(app.redisEntryFilter))
	for _, entry := range app.redisPage.Entries {
		searchable := strings.ToLower(strings.Join([]string{entry.Field, entry.Value, fmt.Sprintf("%g", entry.Score)}, " "))
		if filter == "" || strings.Contains(searchable, filter) {
			entries = append(entries, entry)
		}
	}
	ui.Row().Style(s.Padding(4, 10, 7, 10), s.Gap(6)).Children(func() {
		search := app.textInput(&app.redisEntryFilter).Placeholder(app.localized("搜索字段或值")).Style(s.Height(32), s.Padding(4, 8), s.Grow(1)).Label(app.localized("搜索字段或值"))
		search.Disabled(app.busy || app.dialogOpen)
		search.OnChange(func() { app.refreshUI() })
		ui.Textf(app.localized("已加载 %d 项"), len(entries)).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		add := iconButton(app.localized("添加条目"), actionIcons["add"]).Style(s.Width(32), s.Height(30), s.Padding(4))
		add.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || app.redisInfo.Type == "")
		add.OnClick(func() {
			defer app.refreshUI()
			app.redisEntryEditorOpen = true
			app.redisEntryField = ""
			app.redisValueDraft = ""
			app.redisEntryScore = "0"
		})
	})
	if app.redisEntryEditorOpen {
		app.redisEntryComposer()
	}
	if len(entries) == 0 {
		message := "此页没有元素。可能需要继续分页或键已被并发修改。"
		if filter != "" {
			message = "没有匹配的条目。"
		}
		ui.Text(app.localized(message)).Style(s.TextColor(s.Palette.TextMuted), s.Padding(12, 14))
	}
	type indexedEntry struct {
		index int
		entry connection.KeyValueEntry
	}
	tableItems := make([]indexedEntry, len(entries))
	for i, e := range entries {
		tableItems[i] = indexedEntry{index: i, entry: e}
	}
	columns := redisEntryColumns(app, app.redisInfo.Type)
	ui.Table(tableItems, func(it indexedEntry) int { return it.index }, columns, func(it indexedEntry, col int) {
		row, entry := it.index, it.entry
		switch app.redisInfo.Type {
		case "hash":
			switch col {
			case 0:
				ui.Text(entry.Field).Style(s.SingleLine(true))
			case 1:
				ui.Text(entry.Value).Style(s.SingleLine(true))
			case 2:
				ttl, expiringSoon, expired := app.redisKeyTTLPresentation(app.redisSelectedKey, app.redisInfo.TTL)
				color := s.Palette.TextMuted
				if expiringSoon || expired {
					color = s.Palette.Danger
				}
				ui.Text(ttl).Style(s.TextColor(color), s.SingleLine(true))
			case 3:
				edit := iconButton(app.localized("编辑条目"), actionIcons["edit"]).Style(s.Width(32), s.Height(28), s.Padding(4))
				edit.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				edit.OnClick(func() {
					defer app.refreshUI()
					app.redisEntryEditorOpen = true
					app.redisEntryField = entry.Field
					app.redisValueDraft = entry.Value
				})
			}
		case "list":
			if col == 0 {
				ui.Text(strconv.Itoa(row + 1)).Style(s.TextColor(s.Palette.TextMuted))
			} else {
				ui.Text(entry.Value).Style(s.SingleLine(true))
			}
		case "set":
			ui.Text(entry.Value).Style(s.SingleLine(true))
		case "zset":
			if col == 0 {
				ui.Text(entry.Value).Style(s.SingleLine(true))
			} else {
				ui.Textf("%g", entry.Score).Style(s.SingleLine(true))
			}
		case "stream":
			if col == 0 {
				ui.Text(entry.Field).Style(s.SingleLine(true))
			} else {
				ui.Text(entry.Value).Style(s.SingleLine(true))
			}
		default:
			ui.Text(entry.Value).Style(s.SingleLine(true))
		}
	}).Style(s.Grow(1))
	if app.redisValueCursor != "" {
		more := ui.Button(app.localized("加载更多值")).Style(s.Padding(8, 14))
		more.Disabled(app.busy || app.dialogOpen)
		more.OnClick(func() {
			defer app.refreshUI()
			app.readMoreRedisValue()
		})
	}
}

func (app *workbench) redisEntryComposer() {
	ui.Row().Style(s.Padding(0, 14, 8, 14), s.Gap(6)).Children(func() {
		switch app.redisInfo.Type {
		case "hash":
			field := app.textInput(&app.redisEntryField).Placeholder(app.localized("字段名")).Style(s.Height(34), s.Grow(1)).Label(app.localized("字段名"))
			field.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
		case "zset":
			score := app.textInput(&app.redisEntryScore).Placeholder(app.localized("分数")).Style(s.Height(34), s.Width(110)).Label(app.localized("分数"))
			score.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
		case "stream":
			field := app.textInput(&app.redisEntryField).Placeholder(app.localized("字段名")).Style(s.Height(34), s.Grow(1)).Label(app.localized("字段名"))
			field.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
		}
		value := app.textInput(&app.redisValueDraft).Placeholder(app.localized("值")).Style(s.Height(34), s.Grow(1)).Label(app.localized("值"))
		value.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
		save := iconPrimaryButton(app.localized("保存…"), actionIcons["save"]).Style(s.Width(34), s.Height(32), s.Padding(4))
		save.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
		save.OnClick(func() {
			defer app.refreshUI()
			app.writeRedisKey()
		})
		cancel := iconButton(app.localized("取消"), actionIcons["close"]).Style(s.Width(32), s.Height(32), s.Padding(4))
		cancel.Disabled(app.busy || app.dialogOpen)
		cancel.OnClick(func() {
			defer app.refreshUI()
			app.redisEntryEditorOpen = false
			app.redisEntryField = ""
			app.redisValueDraft = ""
		})
	})
}

func redisEntryColumns(app *workbench, kind string) []ui.TableColumn {
	switch kind {
	case "hash":
		return []ui.TableColumn{{Title: app.localized("字段"), Width: 180, MinWidth: 80}, {Title: app.localized("值"), MinWidth: 100}, {Title: "TTL", Width: 100, Fixed: true}, {Title: app.localized("操作"), Width: 64, Fixed: true}}
	case "list":
		return []ui.TableColumn{{Title: "#", Width: 54, Fixed: true}, {Title: app.localized("值"), MinWidth: 100}}
	case "set":
		return []ui.TableColumn{{Title: app.localized("成员"), MinWidth: 100}}
	case "zset":
		return []ui.TableColumn{{Title: app.localized("成员"), MinWidth: 100}, {Title: app.localized("分数"), Width: 120}}
	case "stream":
		return []ui.TableColumn{{Title: "ID", Width: 180, MinWidth: 100}, {Title: app.localized("字段 / 值"), MinWidth: 100}}
	default:
		return []ui.TableColumn{{Title: app.localized("值"), MinWidth: 100}}
	}
}

func redisTypeColor(kind string) s.Color {
	switch kind {
	case "string":
		return s.Palette.Success
	case "hash":
		return s.Palette.Warning
	case "list":
		return s.Hex("#3b82f6")
	case "set":
		return s.Hex("#a855f7")
	case "zset":
		return s.Hex("#f97316")
	case "stream":
		return s.Hex("#14b8a6")
	case "json":
		return s.Hex("#ec4899")
	default:
		return s.Palette.TextMuted
	}
}
