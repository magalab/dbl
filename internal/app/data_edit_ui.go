package app

import (
	"fmt"
	"sort"

	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/connection"
)

func (app *workbench) dataEditToolbar(workspace *queryWorkspace) {
	editable := app.canEditDataWorkspace(workspace)
	if workspace.dataCellEditing {
		isNull := ui.NewSignal(workspace.dataEditNull)
		null := ui.Checkbox(isNull, app.localized("NULL"))
		null.Disabled(!editable)
		null.OnChange(func() {
			workspace.dataEditNull = isNull.Peek()
			app.refreshUI()
		})
		apply := iconPrimaryButton(app.localized("应用单元格修改"), actionIcons["check"]).Style(s.Width(32), s.Height(32), s.Padding(5))
		apply.Disabled(!editable)
		apply.OnClick(func() {
			app.applyDataCellEdit(workspace)
			app.refreshUI()
		})
		cancel := iconButton(app.localized("取消单元格修改"), actionIcons["close"]).Style(s.Width(32), s.Height(32), s.Padding(5)).Tooltip(app.localized("按 Esc 取消单元格编辑"))
		cancel.OnClick(func() {
			app.cancelDataCellEdit(workspace)
			app.refreshUI()
		})
	}
	add := iconButton(app.localized("新增行"), actionIcons["add"]).Style(s.Width(32), s.Height(32), s.Padding(5))
	add.Disabled(!editable || !dataWorkspaceColumnsReady(workspace) || workspace.dataInsertEditing || len(workspace.dataChanges) >= connection.MaxTableChangeBatch)
	add.OnClick(func() {
		workspace.dataInsertEditing = true
		workspace.dataInsertDraft = make(map[int]string)
		workspace.dataInsertIncluded = make(map[int]bool)
		workspace.dataInsertNull = make(map[int]bool)
		workspace.dataPage = workspace.resultWindow.Len() / resultWorkspacePageSize(workspace)
		workspace.dataSelectedRow = -1
		app.refreshUI()
	})
	selectedSourceRow, selectedValues, hasSelection := app.selectedDataRow(workspace)
	selectedChange := (*dataRowChange)(nil)
	if hasSelection {
		selectedChange = findDataRowChange(workspace, selectedSourceRow)
	}
	deleteLabel := "删除行"
	deleteIcon := actionIcons["trash"]
	if selectedChange != nil && selectedChange.kind == connection.DeleteRow {
		deleteLabel = "取消标记删除"
		deleteIcon = actionIcons["undo"]
	}
	deleteRow := iconButton(app.localized(deleteLabel), deleteIcon).Style(s.Width(32), s.Height(32), s.Padding(5), s.TextColor(s.Palette.Danger))
	deleteRow.Tooltip(app.localized(deleteLabel))
	deleteRow.Disabled(!editable || !hasSelection || !dataRowHasPrimaryKeyValues(workspace, selectedValues) || (len(workspace.dataChanges) >= connection.MaxTableChangeBatch && selectedChange == nil))
	deleteRow.OnClick(func() {
		if selectedChange != nil && selectedChange.kind == connection.DeleteRow {
			app.unstageDeleteDataRow(workspace, selectedSourceRow)
		} else {
			app.stageDeleteDataRow(workspace, selectedSourceRow)
		}
		app.refreshUI()
	})
	if count := len(workspace.dataChanges); count > 0 {
		ui.Spacer()
		saveLabel := fmt.Sprintf(app.localized("提交修改 (%d)"), count)
		save := iconPrimaryButton(saveLabel, actionIcons["save"]).Style(s.Width(32), s.Height(32), s.Padding(5))
		save.Disabled(!editable)
		save.OnClick(func() {
			app.saveDataWorkspaceChanges(workspace)
			app.refreshUI()
		})
		ui.Text(dataSaveShortcutLabel()).Style(s.TextColor(s.Palette.TextMuted)).Tooltip(app.localized("快捷键保存"))
		discard := iconButton(app.localized("回滚"), actionIcons["undo"]).Style(s.Width(32), s.Height(32), s.Padding(5)).Tooltip(app.localized("撤销所有尚未提交的修改"))
		discard.Disabled(app.busy || app.dialogOpen || app.exporting)
		discard.OnClick(func() {
			workspace.dataChanges = nil
			workspace.dataCellEditing = false
			workspace.dataEditOriginal = nil
			workspace.dataInsertEditing = false
			workspace.dataInsertDraft = nil
			workspace.dataInsertIncluded = nil
			workspace.dataInsertNull = nil
			app.status = app.localized("已丢弃待提交的数据修改。")
			app.refreshUI()
		})
	}
}

func (app *workbench) dataInsertToolbar(workspace *queryWorkspace) {
	if workspace == nil || !workspace.dataInsertEditing {
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Spacer()
		stage := iconPrimaryButton(app.localized("加入待提交修改"), actionIcons["check"]).Style(s.Width(32), s.Height(32), s.Padding(5))
		stage.Disabled(!app.canEditDataWorkspace(workspace) || len(workspace.dataChanges) >= connection.MaxTableChangeBatch)
		stage.OnClick(func() {
			app.stageDataInsert(workspace)
			app.refreshUI()
		})
		ui.Text(dataSaveShortcutLabel()).Style(s.TextColor(s.Palette.TextMuted)).Tooltip(app.localized("快捷键保存"))
		cancel := iconButton(app.localized("取消新增行"), actionIcons["close"]).Style(s.Width(32), s.Height(32), s.Padding(5))
		cancel.OnClick(func() {
			workspace.dataInsertEditing = false
			workspace.dataInsertDraft = nil
			workspace.dataInsertIncluded = nil
			workspace.dataInsertNull = nil
			app.refreshUI()
		})
	})
}

func dataSaveShortcutLabel() string {
	if ui.Cmd == ui.Super {
		return "⌘S"
	}
	return "Ctrl+S"
}

func (app *workbench) dataInsertCell(workspace *queryWorkspace, tableColumn int) {
	if tableColumn == 0 {
		ui.Text(app.localized("新行")).Style(s.SingleLine(true), s.Padding(0, 8), s.Grow(1), s.TextAlign(s.Center), s.TextColor(s.Palette.TextMuted))
		return
	}
	columnIndex := tableColumn - 1
	if columnIndex < 0 || columnIndex >= len(dataWorkspaceResultColumns(workspace)) {
		ui.Text("—").Style(s.SingleLine(true))
		return
	}
	column, ok := dataColumnInfoForResult(workspace, columnIndex)
	if !ok || !dataColumnEditable(column) {
		ui.Text(app.localized("自动生成")).Style(s.SingleLine(true), s.TextColor(s.Palette.TextMuted))
		return
	}
	draftIndex := -1
	for index, dataColumn := range workspace.dataColumns {
		if dataColumn.Name == column.Name {
			draftIndex = index
			break
		}
	}
	if draftIndex < 0 {
		ui.Text(app.localized("不可编辑")).Style(s.SingleLine(true), s.TextColor(s.Palette.TextMuted))
		return
	}
	if workspace.dataInsertNull[draftIndex] {
		setValue := ui.Button("NULL").Tooltip(app.localized("点击改回默认值；右键可选择单元格状态"))
		setValue.Disabled(!app.canEditDataWorkspace(workspace))
		setValue.OnClick(func() {
			defer app.refreshUI()
			workspace.dataInsertNull[draftIndex] = false
			workspace.dataInsertIncluded[draftIndex] = false
		})
		setValue.ContextMenu(func(menu *ui.Menu) {
			menu.Item(app.localized("使用数据库默认值")).OnClick(func() {
				defer app.refreshUI()
				workspace.dataInsertNull[draftIndex] = false
				workspace.dataInsertIncluded[draftIndex] = false
			})
		})
		return
	}
	value := ui.NewSignal(workspace.dataInsertDraft[draftIndex])
	input := ui.TextInput(value).Placeholder(app.localized("默认值")).Label(column.Name)
	input.Disabled(!app.canEditDataWorkspace(workspace))
	input.OnChange(func() {
		workspace.dataInsertDraft[draftIndex] = value.Peek()
		workspace.dataInsertIncluded[draftIndex] = true
		workspace.dataInsertNull[draftIndex] = false
	})
	input.ContextMenu(func(menu *ui.Menu) {
		menu.Item(app.localized("写入 NULL")).Disabled(!app.canEditDataWorkspace(workspace)).OnClick(func() {
			defer app.refreshUI()
			workspace.dataInsertDraft[draftIndex] = ""
			workspace.dataInsertIncluded[draftIndex] = true
			workspace.dataInsertNull[draftIndex] = true
		})
		menu.Item(app.localized("使用数据库默认值")).OnClick(func() {
			defer app.refreshUI()
			workspace.dataInsertDraft[draftIndex] = ""
			workspace.dataInsertIncluded[draftIndex] = false
			workspace.dataInsertNull[draftIndex] = false
		})
	})
}

func (app *workbench) dataChangesPanel(workspace *queryWorkspace) {
	c := ui.Current()
	if workspace == nil || len(workspace.dataChanges) == 0 {
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(4), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Children(func() {
		ui.Text(app.localized("待提交的行修改")).Style(s.FontWeight(s.Bold))
		visible := workspace.dataChanges
		if len(visible) > 8 {
			visible = visible[:8]
		}
		for index, change := range visible {
			index, change := index, change
			label := app.localized(map[connection.TableChangeKind]string{
				connection.InsertRow: "新增",
				connection.UpdateRow: "修改",
				connection.DeleteRow: "删除",
			}[change.kind])
			if change.kind != connection.InsertRow {
				label += fmt.Sprintf(app.localized(" · 源行 %d"), change.sourceRow+1)
			}
			parts := make([]string, 0, len(change.values))
			for name, value := range change.values {
				parts = append(parts, name+"="+truncateText(dataReviewValueForColumn(workspace, name, value), 80))
			}
			if change.kind == connection.DeleteRow {
				for columnIndex, column := range dataWorkspaceResultColumns(workspace) {
					if columnIndex < len(change.original) {
						for _, key := range dataPrimaryKey(workspace) {
							if column.Name == key {
								parts = append(parts, key+"="+truncateText(dataReviewValueForColumn(workspace, key, change.original[columnIndex]), 80))
							}
						}
					}
				}
			}
			sort.Strings(parts)
			detail := strings.Join(parts, " · ")
			if detail == "" && change.kind == connection.InsertRow {
				detail = app.localized("使用数据库默认值")
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(label).Style(s.SingleLine(true))
				ui.Text(detail).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1))
				undo := ui.Button(app.localized("取消本项修改"))
				undo.Disabled(app.busy || app.exporting || app.dialogOpen)
				undo.OnClick(func() {
					defer app.refreshUI()
					if change.kind == connection.DeleteRow && len(change.deletedRowValues) > 0 {
						app.unstageDeleteDataRow(workspace, change.sourceRow)
					} else {
						workspace.dataChanges = append(workspace.dataChanges[:index], workspace.dataChanges[index+1:]...)
						app.status = app.localized("已取消一项待提交修改。")
					}
				})
			})
		}
		if remaining := len(workspace.dataChanges) - len(visible); remaining > 0 {
			ui.Textf(app.localized("另有 %d 项修改未展开。"), remaining).Style(s.TextColor(s.Palette.TextMuted))
		}
	})
}
