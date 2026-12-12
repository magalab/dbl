package app

import (
	"fmt"
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/connection"
	"github.com/magalab/dbl/internal/sqlstream"
)

type pinnedDataResultScroll struct {
	header *ui.ScrollState
	footer *ui.ScrollState
	rows   map[int]*ui.ScrollState
	synced float32
	page   int
}

func (app *workbench) resultTable() {
	c := ui.Current()
	ui.Column().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		if !app.activeQuery.dataView {
			ui.Row().Style(s.Width(s.Fill), s.Padding(6, 10), s.Gap(8), s.Align(s.Center)).Role(ui.RoleTabList).Label(app.localized("查询结果面板")).Children(func() {
				resultsButton := ui.Button(app.localized("结果")).Role(ui.RoleTab).Selected(!app.activeQuery.showHistory)
				resultsButton.OnClick(func() {
					defer app.refreshUI()
					app.activeQuery.showHistory = false
				})
				historyButton := ui.Button(fmt.Sprintf(app.localized("历史 (%d)"), len(app.activeQuery.history))).Role(ui.RoleTab).Selected(app.activeQuery.showHistory)
				historyButton.OnClick(func() {
					app.activeQuery.showHistory = true
				})
				if app.activeQuery.showHistory {
					ui.Spacer()
					clearButton := iconButton(app.localized("清空此工作区历史"), actionIcons["trash"]).Style(s.Width(30), s.Height(30), s.Padding(4))
					clearButton.Disabled(app.busy || app.exporting || app.dialogOpen || app.cursor != nil || app.queryHistorySaving)
					clearButton.OnClick(func() {
						app.activeQuery.history = nil
						app.persistQueryHistory()
						app.status = app.localized("当前工作区的查询历史已清空。")
						app.refreshUI()
					})
					clearAllButton := iconButton(app.localized("清空所有工作区及已保存历史"), actionIcons["trashAll"]).Style(s.Width(30), s.Height(30), s.Padding(4))
					clearAllButton.Disabled(app.busy || app.exporting || app.dialogOpen || app.cursor != nil || app.queryHistorySaving)
					clearAllButton.OnClick(func() {
						for _, workspace := range app.workspaces {
							workspace.history = nil
							workspace.activeHistoryID = 0
						}
						app.persistQueryHistory()
						app.status = app.localized("所有工作区和已保存的查询历史已清空。")
						app.refreshUI()
					})
				}
			})
		}
		if app.activeQuery.showHistory && !app.activeQuery.dataView {
			ui.Row().Style(s.Width(s.Fill), s.Padding(0, 10), s.Gap(8), s.Align(s.Center)).Children(func() {
				historyPersistence := app.checkbox(&app.queryHistoryEnabled, app.localized("在本机保存查询历史"))
				historyPersistence.Disabled(app.busy || app.exporting || app.dialogOpen || app.queryHistorySaving || app.cursor != nil || app.preferences == nil)
				historyPersistence.OnChange(func() {
					app.setQueryHistoryEnabled(app.queryHistoryEnabled)
				})
				ui.Text(app.localized("仅保存在本机；SQL 可能包含敏感值。")).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				iconButton(app.localized("查询历史保存说明"), actionIcons["info"]).Style(s.Width(26), s.Height(26), s.Padding(3)).Tooltip(app.localized("默认关闭。开启后会把 SQL 文本、时间、行数和状态写入本机设置文件；SQL 可能包含敏感值。关闭会删除已保存历史。"))
			})
			ui.List(app.activeQuery.history, func(r queryRecord) uint64 { return r.ID }, func(record queryRecord, _ ui.ListRow) {
				ui.Row().Style(s.Width(s.Fill), s.Padding(4, 8), s.Gap(10), s.Align(s.Center)).Children(func() {
					statement := ui.Button(shortSQL(record.SQL)).Style(s.Background(s.Transparent), s.BorderWidth(0), s.Padding(4, 6), s.Grow(1)).Tooltip(app.localized("加载此 SQL 到编辑器"))
					statement.OnClick(func() {
						app.activeQuery.query.Buffer.Set(record.SQL)
						app.activeQuery.showHistory = false
						app.refreshUI()
					})
					ui.Text(record.Started.Format("15:04:05")).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					ui.Textf(app.localized("%d 行 · %s · %s"), record.Rows, record.Duration.Round(time.Millisecond), app.localized(record.Outcome)).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				})
			}).RowLabel(func(r queryRecord) string { return r.SQL }).Style(s.Grow(1)).Label(app.localized("查询历史"))
			return
		}
		if len(app.activeQuery.columns) == 0 {
			placeholder := "执行查询后，结果会按页显示在这里。"
			if app.activeQuery.dataView {
				placeholder = "刷新数据后，表格内容会显示在这里。"
			}
			ui.Text(app.localized(placeholder)).Style(s.TextColor(s.Palette.TextMuted), s.Padding(12))
			return
		}
		columns := make([]ui.TableColumn, 0, len(app.activeQuery.columns)+1)
		columns = append(columns, ui.TableColumn{ID: "row-number", Title: "#", Width: 48, Fixed: true, RowHeader: true})
		for i, column := range app.activeQuery.columns {
			headerWidth := measureTextWidth(column.Name, s.Font(c.Theme().Font), s.FontSize(c.Theme().FontSize), s.FontWeight(600))
			minWidth := max(float32(88), headerWidth+30) // Include cell padding and the sort indicator.
			width := float32(160)
			if app.activeQuery.dataView {
				width = 0 // Share the available table width, like a spreadsheet grid.
			}
			columns = append(columns, ui.TableColumn{ID: strconv.Itoa(i), Title: column.Name, Width: width, MinWidth: minWidth, Sortable: true})
		}
		filterSig := app.sigString(&app.activeQuery.resultFilter)
		if !app.activeQuery.dataView {
			ui.Row().Style(s.Width(s.Fill), s.Padding(6, 10), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Dynamic(func() {
						_ = filterSig.Get()
						app.updateResultOrder()
						caption := fmt.Sprintf(app.localized("查询完成，共 %d 行。"), app.activeQuery.resultWindow.Total)
						if app.cursor != nil {
							caption = app.localized("结果还在读取；下一页可继续加载。")
						}
						if app.activeQuery.resultPath != "" {
							caption += " · " + app.localized("来源") + " " + app.activeQuery.resultPath
						}
						if app.activeQuery.resultWindow.OmittedRows > 0 {
							caption += fmt.Sprintf(app.localized(" · %d 行内容过大，未显示"), app.activeQuery.resultWindow.OmittedRows)
						}
						if app.activeQuery.resultWindow.FirstRow > 0 {
							caption += " · " + app.localized("较早的结果已释放")
						}
						if app.activeQuery.resultSort.Column != "" {
							caption += " · " + app.localized("排序仅作用于已读取的结果")
						}
						if strings.TrimSpace(app.activeQuery.resultFilter) != "" {
							caption += fmt.Sprintf(app.localized(" · 筛选匹配 %d 行"), len(app.activeQuery.resultOrder))
						}
						ui.Text(caption).Style(s.Width(s.Fill), s.SingleLine(true))
					})
				})
				filterInput := app.textInput(&app.activeQuery.resultFilter).
					Placeholder(app.localized("搜索已加载结果…")).
					Label(app.localized("搜索已加载结果")).
					Style(s.Width(200))
				filterInput.OnChange(func() {
					app.activeQuery.resultOrderDirty = true
					app.activeQuery.resultPage = 0
					app.activeQuery.pageJumpInput = "1"
				})
			})
		}
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				_ = filterSig.Get()
				app.updateResultOrder()
				rowCount := app.activeQuery.resultWindow.Len()
				filteredActive := !app.activeQuery.dataView && strings.TrimSpace(app.activeQuery.resultFilter) != ""
				if filteredActive {
					rowCount = len(app.activeQuery.resultOrder)
				}
				pageSize := resultWorkspacePageSize(app.activeQuery)
				pageStart, pageEnd := 0, rowCount
				pageCount := 1
				if app.activeQuery.dataView {
					pageCount = resultPageCount(rowCount, pageSize)
					if app.activeQuery.dataInsertEditing {
						pageCount = resultPageCount(rowCount+1, pageSize)
					}
					if app.activeQuery.dataPage >= pageCount {
						app.activeQuery.dataPage = pageCount - 1
						app.activeQuery.dataSelectedRow = -1
					}
					if app.activeQuery.dataPage < 0 {
						app.activeQuery.dataPage = 0
					}
					pageStart = dataWorkspacePageStart(app.activeQuery)
					pageEnd = min(pageStart+pageSize, rowCount)
					if pageStart > rowCount {
						pageStart, pageEnd = rowCount, rowCount
					}
				} else {
					pageCount = resultPageCount(rowCount, pageSize)
					if app.activeQuery.resultPage >= pageCount {
						app.activeQuery.resultPage = pageCount - 1
					}
					if app.activeQuery.resultPage < 0 {
						app.activeQuery.resultPage = 0
					}
					pageStart = app.activeQuery.resultPage * pageSize
					pageEnd = min(pageStart+pageSize, rowCount)
				}
				columns[0].Width = app.resultRowNumberColumnWidth(pageStart, pageEnd)
				tableRows := rowCount
				if app.activeQuery.dataView || rowCount > pageSize {
					tableRows = pageEnd - pageStart
				}
				insertRowVisible := app.activeQuery.dataView && app.activeQuery.dataInsertEditing && pageEnd == rowCount
				if insertRowVisible {
					tableRows++
				}
				renderCell := func(row, col int) {
					pageRowCount := pageEnd - pageStart
					if insertRowVisible && row == pageRowCount {
						app.dataInsertCell(app.activeQuery, col)
						return
					}
					displayRow := row + pageStart
					sourceRow := app.resultSourceIndex(displayRow)
					if col == 0 {
						ui.Text(strconv.FormatInt(app.activeQuery.resultWindow.SourceRow(sourceRow)+1, 10)).Style(s.SingleLine(true), s.Padding(0, 8), s.Grow(1), s.TextAlign(s.Center))
						return
					}
					dataColumn := col - 1
					values := make([]string, len(app.activeQuery.columns))
					for i, value := range app.activeQuery.resultWindow.Row(sourceRow) {
						if i < len(values) {
							values[i] = formatCell(value, resultColumnDatabaseType(app.activeQuery, i))
						}
					}
					cellText := values[dataColumn]
					rowText := sqlstream.FormatClipboardRow(values)
					var cell ui.Element
					if app.activeQuery.dataView {
						dataRowID := app.activeQuery.resultWindow.SourceRow(sourceRow)
						original := any(nil)
						if dataColumn >= 0 && dataColumn < len(app.activeQuery.resultWindow.Row(sourceRow)) {
							original = app.activeQuery.resultWindow.Row(sourceRow)[dataColumn]
						}
						shown := app.displayedDataCell(app.activeQuery, dataRowID, dataColumn, original)
						if change := findDataRowChange(app.activeQuery, dataRowID); change != nil && change.kind == connection.DeleteRow {
							cellText = "「" + cellText + "」 · " + app.localized("待删除")
						} else {
							cellText = formatCell(shown, resultColumnDatabaseType(app.activeQuery, dataColumn))
						}
						if app.activeQuery.dataCellEditing && app.activeQuery.dataEditSourceRow == dataRowID && app.activeQuery.dataEditColumn == dataColumn {
							workspace := app.activeQuery
							input := app.textInput(&workspace.dataEditDraft).Style(s.Width(s.Fill)).Label(app.activeQuery.columns[dataColumn].Name)
							input.Disabled(!app.canEditDataWorkspace(app.activeQuery) || app.activeQuery.dataEditNull)
							cell = input.OnShortcut(0, ui.KeyEscape, func() {
								app.cancelDataCellEdit(workspace)
								app.refreshUI()
							})
						} else {
							columnInfo, hasColumnInfo := dataColumnInfoForResult(app.activeQuery, dataColumn)
							rowHasKey := dataRowHasPrimaryKeyValues(app.activeQuery, app.activeQuery.resultWindow.Row(sourceRow))
							editButton := ui.Button(cellText).Style(s.Width(s.Fill), s.SingleLine(true), s.Background(s.Transparent), s.BorderWidth(0), s.Padding(4, 6), s.TextColor(s.Palette.Text))
							editButton.Disabled(!app.canEditDataWorkspace(app.activeQuery) || !rowHasKey || !hasColumnInfo || !dataColumnEditable(columnInfo))
							editButton.Tooltip(app.localized("点击单元格即可暂存修改"))
							editButton.OnClick(func() {
								app.beginDataCellEdit(app.activeQuery, dataRowID, dataColumn, shown)
								app.refreshUI()
							})
							cell = editButton
						}
					} else {
						cell = ui.Text(cellText).Style(s.SingleLine(true))
					}
					cell.ContextMenu(func(menu *ui.Menu) {
						menu.Item(app.localized("复制单元格")).OnClick(func() {
							defer app.refreshUI()
							mygo.Clipboard.WriteText(cellText)
						})
						menu.Item(app.localized("复制整行")).OnClick(func() {
							mygo.Clipboard.WriteText(rowText)
						})
						menu.Separator()
						app.addResultExportMenu(menu, app.activeQuery)
						if app.activeQuery.dataView {
							menu.Separator()
							rowHasKey := dataRowHasPrimaryKeyValues(app.activeQuery, app.activeQuery.resultWindow.Row(sourceRow))
							dataRowID := app.activeQuery.resultWindow.SourceRow(sourceRow)
							currentChange := findDataRowChange(app.activeQuery, dataRowID)
							if currentChange != nil && currentChange.kind == connection.DeleteRow {
								menu.Item(app.localized("取消标记删除")).OnClick(func() {
									app.unstageDeleteDataRow(app.activeQuery, dataRowID)
									app.refreshUI()
								})
							} else {
								menu.Item(app.localized("标记为删除")).Disabled(!app.canEditDataWorkspace(app.activeQuery) || !rowHasKey || len(app.activeQuery.dataChanges) >= connection.MaxTableChangeBatch).OnClick(func() {
									app.stageDeleteDataRow(app.activeQuery, dataRowID)
									app.refreshUI()
								})
							}
						}
						menu.Separator()
						menu.EditItems()
					})
				}
				app.pinnedResultTable(app.activeQuery, columns, tableRows, renderCell)
				if app.activeQuery.dataView {
					app.dataWorkspaceResultFooter(app.activeQuery, rowCount, pageStart, pageEnd, pageCount)
				} else {
					app.sqlResultFooter(app.activeQuery, rowCount, pageStart, pageEnd, pageCount)
				}
			})
		})
	})
}

func (app *workbench) resultRowNumberColumnWidth(pageStart, pageEnd int) float32 {
	c := ui.Current()
	theme := c.Theme()
	headerWidth := measureTextWidth("#", s.Font(theme.Font), s.FontSize(theme.FontSize), s.FontWeight(600))
	maxOrdinal := int64(1)
	for row := pageStart; row < pageEnd; row++ {
		sourceRow := app.resultSourceIndex(row)
		maxOrdinal = max(maxOrdinal, app.activeQuery.resultWindow.SourceRow(sourceRow)+1)
	}
	digitCount := len(strconv.FormatInt(maxOrdinal, 10))
	numberWidth := measureTextWidth(strings.Repeat("8", digitCount), s.Font(theme.Font), s.FontSize(theme.FontSize))
	contentWidth := max(headerWidth, numberWidth)
	const horizontalPadding = float32(8)
	return max(float32(48), contentWidth+horizontalPadding*2)
}

func (app *workbench) pinnedResultTable(workspace *queryWorkspace, columns []ui.TableColumn, rowCount int, renderCell func(row, column int)) {
	if workspace == nil || len(columns) == 0 {
		return
	}
	syncDataResultHorizontalScroll(workspace)
	const rowHeight = float32(32)
	rowNumberWidth := columns[0].Width
	order := dataResultColumnOrder(workspace, columns)
	widths := make(map[int]float32, len(order))
	var contentWidth float32
	for _, index := range order {
		width := dataResultColumnWidth(workspace, columns[index])
		widths[index] = width
		contentWidth += width + 1
	}

	ui.Column().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(rowHeight), s.Gap(0), s.Align(s.Stretch), s.Background(s.Palette.Surface)).Children(func() {
			ui.Row().Style(s.Width(rowNumberWidth), s.NoShrink(true), s.Align(s.Center)).Role(ui.RoleColumnHeader).Children(func() {
				ui.Text("#").Style(s.Padding(4, 8), s.Grow(1), s.SingleLine(true), s.TextAlign(s.Center)).Role(ui.RoleColumnHeader)
				ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(s.Palette.Border))
			})
			header := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1), s.MinWidth(0)).TrackScroll(workspace.resultGridScroll.header).Scrollbars(false)
			header.Children(func() {
				ui.Row().Style(s.Height(rowHeight), s.NoShrink(true), s.Align(s.Stretch)).Children(func() {
					for _, index := range order {
						column := columns[index]
						label := column.Title
						if workspace.resultSort.Column == column.ID {
							if workspace.resultSort.Descending {
								label += " ↓"
							} else {
								label += " ↑"
							}
						}
						width := widths[index]
						ui.Row().Style(s.Width(width), s.MinWidth(width), s.MaxWidth(width), s.NoShrink(true), s.Align(s.Center)).Role(ui.RoleColumnHeader).Children(func() {
							button := ui.Button(label).Style(s.Width(s.Fill), s.SingleLine(true), s.Background(s.Transparent), s.BorderWidth(0), s.Padding(4, 6), s.TextColor(s.Palette.
								TextMuted)).Tooltip(column.Title)
							button.ContextMenu(func(menu *ui.Menu) {
								app.addResultExportMenu(menu, workspace)
							})
							button.OnClick(func() {
								if workspace.resultSort.Column == column.ID {
									workspace.resultSort.Descending = !workspace.resultSort.Descending
								} else {
									workspace.resultSort = ui.SortOrder{Column: column.ID}
								}
								workspace.resultOrderDirty = true
								app.refreshUI()
							})
						})
						ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(s.Palette.Border))
					}
				})
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
		rowIndexes := make([]int, rowCount)
		for i := range rowIndexes {
			rowIndexes[i] = i
		}
		list := ui.List(rowIndexes, func(row int) int { return row }, func(row int, _ ui.ListRow) {
			ui.Row().Style(s.Width(s.Fill), s.MinHeight(rowHeight), s.Gap(0), s.Align(s.Stretch)).Children(func() {
				ui.Row().Style(s.Width(rowNumberWidth), s.MinWidth(rowNumberWidth), s.MaxWidth(rowNumberWidth), s.NoShrink(true), s.Align(s.Center)).Role(ui.RoleRowHeader).Children(func() {
					renderCell(row, 0)
					ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(s.Palette.Border))
				})
				rowScroll := workspace.resultGridScroll.rows[row]
				if rowScroll == nil {
					rowScroll = ui.NewScrollState()
					rowScroll.ScrollTo(workspace.resultGridScroll.synced, 0)
					workspace.resultGridScroll.rows[row] = rowScroll
				}
				rowContent := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1), s.MinWidth(0)).TrackScroll(rowScroll).Scrollbars(false)
				rowContent.Children(func() {
					ui.Row().Style(s.Height(rowHeight), s.NoShrink(true), s.Align(s.Stretch)).Children(func() {
						for _, index := range order {
							width := widths[index]
							ui.Row().Style(s.Width(width), s.MinWidth(width), s.MaxWidth(width), s.NoShrink(true), s.Overflow(s.Clip), s.Padding(0, 2), s.Align(s.Center)).Children(func() {
								renderCell(row, index)
							})
							ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(s.Palette.Border))
						}
					})
				})
			})
		}).Style(s.Grow(1)).Label(app.localized("查询结果"))
		if workspace.dataView {
			sel := app.sigInt(&workspace.dataSelectedRow)
			list.Select(sel)
			ui.Effect(func() {
				workspace.dataSelectedRow = sel.Get()
			})
		}
		ui.Row().Style(s.Width(s.Fill), s.Height(12), s.Gap(0), s.Align(s.Stretch)).Children(func() {
			ui.Box().Style(s.Width(rowNumberWidth), s.NoShrink(true), s.Background(s.Palette.Surface))
			if contentWidth > 0 {
				bar := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1)).TrackScroll(workspace.resultGridScroll.footer).KeepScrollbars(true)
				bar.Children(func() {
					ui.Box().Style(s.Width(contentWidth), s.Height(1), s.NoShrink(true))
				})
			}
		})
	})
}

func syncDataResultHorizontalScroll(workspace *queryWorkspace) {
	if workspace.resultGridScroll.header == nil {
		workspace.resultGridScroll.header = ui.NewScrollState()
	}
	if workspace.resultGridScroll.footer == nil {
		workspace.resultGridScroll.footer = ui.NewScrollState()
	}
	if workspace.resultGridScroll.page != workspace.dataPage {
		workspace.resultGridScroll.rows = nil
		workspace.resultGridScroll.page = workspace.dataPage
	}
	if workspace.resultGridScroll.rows == nil {
		workspace.resultGridScroll.rows = make(map[int]*ui.ScrollState)
	}
	ui.Effect(func() {
		states := make([]*ui.ScrollState, 0, len(workspace.resultGridScroll.rows)+2)
		states = append(states, workspace.resultGridScroll.header, workspace.resultGridScroll.footer)
		for _, state := range workspace.resultGridScroll.rows {
			if state != nil {
				states = append(states, state)
			}
		}
		x := workspace.resultGridScroll.synced
		for _, state := range states {
			if sx := state.X(); sx != workspace.resultGridScroll.synced {
				x = sx
				break
			}
		}
		if x == workspace.resultGridScroll.synced {
			return
		}
		workspace.resultGridScroll.synced = x
		for _, state := range states {
			state.ScrollTo(x, 0)
		}
	})
}

func dataResultColumnOrder(_ *queryWorkspace, columns []ui.TableColumn) []int {
	order := make([]int, 0, max(0, len(columns)-1))
	for index := 1; index < len(columns); index++ {
		order = append(order, index)
	}
	return order
}

func dataResultColumnWidth(_ *queryWorkspace, column ui.TableColumn) float32 {
	width := max(float32(160), column.MinWidth)
	if column.Width > 0 {
		width = max(width, column.Width)
	}
	return width
}

func (app *workbench) sqlResultFooter(workspace *queryWorkspace, retainedRows, pageStart, pageEnd, pageCount int) {
	ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(5, 10), s.Gap(7), s.Align(s.Center)).Children(func() {
		app.resultFooterCaption(workspace, pageEnd-pageStart)
		app.resultCountButton(workspace)
		app.resultFooterDuration(workspace)
		ui.Spacer()
		app.resultPaginationControls(workspace, &workspace.resultPage, retainedRows, pageCount, false)
		app.resultExportButton(workspace)
	})
}

func (app *workbench) resultFooterCaption(workspace *queryWorkspace, shownRows int) {
	shownRows = max(shownRows, 0)
	caption := app.localized("暂无结果")
	if workspace.resultTotalKnown {
		if workspace.resultTotalCounted {
			caption = fmt.Sprintf(app.localized("当前页显示 %d 行 · 统计总数 %d 行"), shownRows, workspace.resultTotal)
			ui.Text(caption).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true)).Tooltip(app.localized("总数由单独的只读 COUNT 查询得出；数据变化时可能与当前读取结果略有差异。"))
			return
		}
		caption = fmt.Sprintf(app.localized("当前页显示 %d 行 · 查询完成，共 %d 行"), shownRows, workspace.resultTotal)
	} else if shownRows > 0 {
		caption = fmt.Sprintf(app.localized("当前页显示 %d 行"), shownRows)
		if app.activeQuery == workspace && app.cursor != nil {
			caption = fmt.Sprintf(app.localized("当前页显示 %d 行 · 已读取 %d 行"), shownRows, workspace.resultWindow.Total)
		} else if workspace.streamStopped {
			caption = fmt.Sprintf(app.localized("当前页显示 %d 行 · 已读取 %d 行（查询未完成）"), shownRows, workspace.resultWindow.Total)
		} else {
			caption = fmt.Sprintf(app.localized("当前页显示 %d 行 · 查询完成，共 %d 行"), shownRows, workspace.resultWindow.Total)
		}
	}
	ui.Text(caption).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
}

func (app *workbench) resultFooterDuration(workspace *queryWorkspace) {
	for _, record := range workspace.history {
		if record.ID != workspace.activeHistoryID || record.Started.IsZero() {
			continue
		}
		duration := record.Duration
		if app.activeQuery == workspace && !workspace.resultPageReadStarted.IsZero() {
			duration += time.Since(workspace.resultPageReadStarted)
		}
		ui.Text("·").Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		ui.Text(duration.Round(time.Millisecond).String()).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		return
	}
}

func (app *workbench) resultExportButton(workspace *queryWorkspace) {
	export := ui.MenuButton(app.localized("导出"), func(menu *ui.Menu) {
		app.addResultExportFormats(menu, workspace)
	}).Style(s.Width(78), s.Height(30), s.Padding(4, 8)).Tooltip(app.localized("导出结果"))
	export.Disabled(app.resultExportDisabled(workspace))
}

func (app *workbench) resultCountButton(workspace *queryWorkspace) {
	if workspace == nil || app.activeQuery != workspace || len(workspace.columns) == 0 || strings.TrimSpace(workspace.resultSQL) == "" {
		return
	}
	if app.resultCountWorkspace == workspace {
		if app.resultCountCancelRequested {
			if app.resultCountCancelError != "" {
				retry := ui.Button(app.localized("重试取消")).
					Style(s.Padding(4, 8), s.TextColor(s.Palette.
						Danger), s.Background(s.Palette.
						Danger.Alpha(0.12)), s.BorderWidth(1), s.BorderColor(s.Palette.
						Danger.Alpha(0.5))).
					Tooltip(fmt.Sprintf(app.localized("数据库端取消请求失败：%s"), app.resultCountCancelError))
				retry.OnClick(func() {
					defer app.refreshUI()
					app.resultCountCancelError = ""
					app.resultCountServerCancelSent = false
					app.cancelResultCountOnServer(workspace)
				})
				return
			}
			ui.Button(app.localized("正在停止…")).
				Style(s.Padding(4, 8), s.TextColor(s.Palette.
					TextMuted), s.Background(s.Palette.
					Danger.Alpha(0.08)), s.BorderWidth(1), s.BorderColor(s.Palette.
					Danger.Alpha(0.25))).
				Disabled(true).
				Tooltip(app.localized("已发送取消请求，等待数据库查询停止。"))
			return
		}
		ui.Text(app.localized("统计中…")).Style(s.TextColor(s.Palette.Accent), s.SingleLine(true))
		cancel := ui.Button(app.localized("取消统计")).
			Style(s.Padding(4, 8), s.TextColor(s.Palette.
				Danger), s.Background(s.Palette.
				Danger.Alpha(0.12)), s.BorderWidth(1), s.BorderColor(s.Palette.
				Danger.Alpha(0.5))).
			Tooltip(app.localized("取消正在后台运行的总数查询。"))
		cancel.OnClick(func() {
			defer app.refreshUI()
			app.cancelResultCountForWorkspace(workspace)
		})
		return
	}
	if workspace.resultCountCancelled {
		retry := ui.Button(app.localized("统计已取消 · 重试")).
			Style(s.Padding(4, 8), s.TextColor(s.Palette.
				TextMuted)).
			Tooltip(app.localized("重新执行总数统计。"))
		retry.Disabled(app.busy || app.exporting || app.dialogOpen || app.resultCountWorkspace != nil || app.store == nil || workspace.resultConnectionID != app.openedConnectionID)
		retry.OnClick(func() {
			defer app.refreshUI()
			workspace.resultCountCancelled = false
			app.countRemainingResultRows()
		})
		return
	}
	if workspace.resultTotalKnown {
		return
	}
	if app.store == nil || workspace.resultConnectionID == "" || workspace.resultConnectionID != app.openedConnectionID {
		return
	}
	if _, ok := resultCountStatement(workspace.resultSQL); !ok {
		return
	}
	countTooltip := "在数据库后台执行只读 COUNT 查询，不会把全部行传到界面；数据变化时统计结果可能与当前查询流略有差异。"
	if app.resultCountWorkspace != nil {
		countTooltip = "另一个工作区正在统计总数。"
	}
	count := ui.Button(app.localized("统计总数")).
		Style(s.Background(s.Transparent), s.BorderWidth(0), s.Padding(2, 4), s.TextColor(s.Palette.
			Accent)).
		Tooltip(app.localized(countTooltip))
	count.Disabled(app.busy || app.exporting || app.dialogOpen || app.resultCountWorkspace != nil || (workspace.dataView && (len(workspace.dataChanges) > 0 || workspace.dataInsertEditing || workspace.dataCellEditing)))
	count.OnClick(func() {
		defer app.refreshUI()
		app.countRemainingResultRows()
	})
}

func (app *workbench) resultPaginationControls(workspace *queryWorkspace, page *int, retainedRows, pageCount int, dataView bool) {
	editingData := dataView && (workspace.dataInsertEditing || workspace.dataCellEditing)
	streaming := app.activeQuery == workspace && app.cursor != nil
	ui.Text(app.localized("每页")).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	pageSizeChoice := ui.NewSignal(strconv.Itoa(resultWorkspacePageSize(workspace)))
	pageSize := ui.Select(pageSizeChoice, resultPageSizeOptions()).Style(s.Width(72)).Label(app.localized("每页行数"))
	pageSize.Disabled(app.busy || app.dialogOpen || editingData)
	pageSize.OnChange(func() {
		if size, parseErr := strconv.Atoi(pageSizeChoice.Peek()); parseErr == nil {
			app.setResultPageSize(workspace, size, page, dataView)
			app.refreshUI()
		}
	})
	firstPage := iconButton(app.localized("第一页"), actionIcons["firstPage"]).Style(s.Width(30), s.Height(30), s.Padding(4))
	firstPage.Disabled(*page <= 0 || app.busy || app.dialogOpen || editingData)
	firstPage.OnClick(func() {
		*page = 0
		workspace.pageJumpInput = "1"
		if dataView {
			workspace.dataSelectedRow = -1
		}
		app.refreshUI()
	})
	pagePrevious := iconButton(app.localized("上一页"), actionIcons["chevronLeft"]).Style(s.Width(30), s.Height(30), s.Padding(4))
	pagePrevious.Disabled(*page <= 0 || app.busy || app.dialogOpen || editingData)
	pagePrevious.OnClick(func() {
		*page = *page - 1
		workspace.pageJumpInput = strconv.Itoa(*page + 1)
		if dataView {
			workspace.dataSelectedRow = -1
		}
		app.refreshUI()
	})
	pageInput := app.textInput(&workspace.pageJumpInput).
		Placeholder(app.localized("页码")).Style(s.Width(54), s.Height(30), s.Padding(4, 6)).
		Label(app.localized("跳转到页码")).
		Tooltip(app.localized("输入页码后按回车跳转；未读取的页会按顺序加载，最多保留当前结果窗口。"))
	jumpPageLimit := pageCount
	if streaming && workspace.resultWindow.Len() < maxDisplayedRows {
		jumpPageLimit = max(jumpPageLimit, resultPageCount(maxDisplayedRows, resultWorkspacePageSize(workspace)))
	}
	pageInput.Disabled(app.busy || app.dialogOpen || editingData)
	pageInput.OnShortcut(0, ui.KeyEnter, func() {
		target, err := strconv.Atoi(strings.TrimSpace(workspace.pageJumpInput))
		valid := retainedRows > 0 && err == nil && target >= 1 && target <= jumpPageLimit
		if valid && !app.busy && !app.dialogOpen && !editingData {
			targetPage := target - 1
			if targetPage < pageCount {
				*page = targetPage
				if dataView {
					workspace.dataSelectedRow = -1
				}
				app.refreshUI()
			} else if streaming {
				app.fetchResultPage(targetPage)
			}
		}
	})
	pageLabel := fmt.Sprintf("/ %d", pageCount)
	if streaming {
		pageLabel = fmt.Sprintf("/ %d+", pageCount)
	}
	pageCountLabel := ui.Text(pageLabel).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	if streaming {
		pageCountLabel.Tooltip(app.localized("已加载页数；加号表示还有结果未读取。"))
	}
	pageNext := iconButton(app.localized("下一页"), actionIcons["chevronRight"]).Style(s.Width(30), s.Height(30), s.Padding(4))
	pageNext.Disabled((*page+1 >= pageCount && !streaming) || app.busy || app.dialogOpen || editingData)
	pageNext.OnClick(func() {
		if *page+1 < pageCount {
			*page = *page + 1
			workspace.pageJumpInput = strconv.Itoa(*page + 1)
			if dataView {
				workspace.dataSelectedRow = -1
			}
			app.refreshUI()
		} else if streaming {
			app.fetchNextResultPage()
		}
	})
	lastPage := iconButton(app.localized("最后一页"), actionIcons["lastPage"]).Style(s.Width(30), s.Height(30), s.Padding(4)).Tooltip(app.localized("跳到当前已加载结果的最后一页"))
	lastPage.Disabled(*page >= pageCount-1 || app.busy || app.dialogOpen || editingData)
	lastPage.OnClick(func() {
		*page = pageCount - 1
		workspace.pageJumpInput = strconv.Itoa(*page + 1)
		if dataView {
			workspace.dataSelectedRow = -1
		}
		app.refreshUI()
	})
}

func (app *workbench) setResultPageSize(workspace *queryWorkspace, newSize int, page *int, dataView bool) {
	if workspace == nil || newSize <= 0 {
		return
	}
	oldSize := resultWorkspacePageSize(workspace)
	if newSize == oldSize {
		return
	}
	firstVisibleRow := *page*oldSize + 1
	workspace.resultPageSize = newSize
	*page = (firstVisibleRow - 1) / newSize
	workspace.pageJumpInput = strconv.Itoa(*page + 1)
	if dataView {
		workspace.dataSelectedRow = -1
	}
}

func (app *workbench) dataWorkspaceResultFooter(workspace *queryWorkspace, retainedRows, pageStart, pageEnd, pageCount int) {
	ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(5, 10), s.Gap(7), s.Align(s.Center)).Children(func() {
		if workspace.dataInsertEditing && pageStart >= pageEnd {
			ui.Textf(app.localized("新增行 · 已读取 %d 行"), workspace.resultWindow.Total).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		} else {
			app.resultFooterCaption(workspace, pageEnd-pageStart)
		}
		app.resultFooterDuration(workspace)
		app.resultCountButton(workspace)
		ui.Spacer()
		app.resultPaginationControls(workspace, &workspace.dataPage, retainedRows, pageCount, true)
		app.resultExportButton(workspace)
	})
}

func (app *workbench) updateResultOrder() {
	filterText := ""
	if !app.activeQuery.dataView {
		filterText = strings.TrimSpace(app.activeQuery.resultFilter)
	}
	if app.activeQuery.lastSortColumn != app.activeQuery.resultSort.Column ||
		app.activeQuery.lastSortDesc != app.activeQuery.resultSort.Descending ||
		app.activeQuery.lastResultFilter != filterText {
		app.activeQuery.resultOrderDirty = true
		if app.activeQuery.dataView {
			app.activeQuery.dataSelectedRow = -1
		}
	}
	column := -1
	if app.activeQuery.resultSort.Column != "" {
		if parsed, err := strconv.Atoi(app.activeQuery.resultSort.Column); err == nil && parsed >= 0 && parsed < len(app.activeQuery.columns) {
			column = parsed
		}
	}
	if column < 0 && filterText == "" {
		app.activeQuery.resultOrder = nil
		app.activeQuery.resultOrderDirty = false
		app.activeQuery.lastSortColumn = app.activeQuery.resultSort.Column
		app.activeQuery.lastSortDesc = app.activeQuery.resultSort.Descending
		app.activeQuery.lastResultFilter = filterText
		return
	}
	if !app.activeQuery.resultOrderDirty && filterText == "" && len(app.activeQuery.resultOrder) == app.activeQuery.resultWindow.Len() {
		return
	}
	if !app.activeQuery.resultOrderDirty && filterText != "" {
		return
	}
	var order []int
	if column >= 0 {
		order = sqlstream.SortWindowRowIndices(&app.activeQuery.resultWindow, column, app.activeQuery.resultSort.Descending)
	} else {
		order = make([]int, app.activeQuery.resultWindow.Len())
		for i := range order {
			order[i] = i
		}
	}
	if filterText != "" {
		needle := strings.ToLower(filterText)
		filtered := make([]int, 0, len(order))
		for _, idx := range order {
			row := app.activeQuery.resultWindow.Row(idx)
			matched := false
			for colIdx, col := range app.activeQuery.columns {
				var value any
				if colIdx < len(row) {
					value = row[colIdx]
				}
				if strings.Contains(strings.ToLower(formatCell(value, col.DatabaseType)), needle) {
					matched = true
					break
				}
			}
			if matched {
				filtered = append(filtered, idx)
			}
		}
		order = filtered
	}
	app.activeQuery.resultOrder = order
	app.activeQuery.resultOrderDirty = false
	app.activeQuery.lastSortColumn = app.activeQuery.resultSort.Column
	app.activeQuery.lastSortDesc = app.activeQuery.resultSort.Descending
	app.activeQuery.lastResultFilter = filterText
}

func (app *workbench) resultSourceIndex(displayRow int) int {
	if len(app.activeQuery.resultOrder) == 0 {
		return displayRow
	}
	return app.activeQuery.resultOrder[displayRow]
}

func (app *workbench) inspectorView() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
		ui.Text(app.localized("检查器")).Style(s.FontWeight(s.Bold))
		if app.store == nil {
			if app.documentStore != nil {
				ui.Text(app.openedLabel + " · " + app.localized(environmentLabel(app.openedEnvironment))).Style(s.SingleLine(true))
				if app.openedReadOnly {
					ui.Text(app.localized("只读连接")).Style(s.TextColor(s.Palette.TextMuted))
				}
				if app.mongoSelectedDB != "" {
					ui.Text(app.localized("数据库 · ") + app.mongoSelectedDB)
				}
				if app.mongoSelectedColl != "" {
					ui.Text(app.localized("集合 · ") + app.mongoSelectedColl)
					ui.Text(app.localized("索引")).Role(ui.RoleHeading).Level(3)
					if app.mongoIndexesLoading {
						ui.Text(app.localized("正在读取索引…")).Style(s.TextColor(s.Palette.TextMuted))
					} else if app.mongoIndexError != "" {
						ui.Text(app.localized("索引读取失败：") + app.mongoIndexError).Style(s.TextColor(s.Palette.TextMuted))
					} else if len(app.mongoIndexes) == 0 {
						ui.Text(app.localized("未返回索引信息。 ")).Style(s.TextColor(s.Palette.TextMuted))
					} else {
						for _, index := range app.mongoIndexes {
							flags := make([]string, 0, 3)
							if index.Unique {
								flags = append(flags, app.localized("唯一"))
							}
							if index.Sparse {
								flags = append(flags, app.localized("稀疏"))
							}
							if index.HasTTL {
								flags = append(flags, fmt.Sprintf(app.localized("TTL %d 秒"), index.TTLSecond))
							}
							label := index.Name + " · " + index.KeysJSON
							if len(flags) > 0 {
								label += " · " + strings.Join(flags, " · ")
							}
							ui.Text(label).Selectable()
						}
					}
				}
				if app.mongoSelectedID != "" {
					ui.Text(app.localized("文档 ID · ") + app.mongoSelectedID).Selectable()
				}
				return
			}
			ui.Text(app.localized("连接数据库后显示对象和列信息。")).Style(s.TextColor(s.Palette.TextMuted))
			return
		}
		ui.Text(app.localized("连接")).Style(s.TextColor(s.Palette.TextMuted))
		if app.hasOpenedSQLProfile {
			profile := app.openedSQLProfile
			ui.Text(profile.Name).Style(s.FontWeight(s.Bold), s.SingleLine(true))
			ui.Text(welcomeDriverLabel(profile.Driver)+" · "+app.localized(environmentLabel(profile.Environment))).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			if profile.Host != "" {
				endpoint := profile.Host
				if profile.Port > 0 {
					endpoint = net.JoinHostPort(profile.Host, strconv.Itoa(profile.Port))
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Text(app.localized("主机")).Style(s.TextColor(s.Palette.TextMuted), s.Width(56))
					ui.Text(endpoint).Style(s.Grow(1), s.SingleLine(true)).Selectable()
				})
			}
			if profile.Database != "" {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Text(app.localized("数据库")).Style(s.TextColor(s.Palette.TextMuted), s.Width(56))
					ui.Text(profile.Database).Style(s.Grow(1), s.SingleLine(true)).Selectable()
				})
			}
		} else if app.openedPath != "" {
			ui.Text(filepath.Base(app.openedPath)).Style(s.FontWeight(s.Bold), s.SingleLine(true))
			ui.Text(welcomeDriverLabel(string(app.openedDriver))+" · "+app.localized(environmentLabel(app.openedEnvironment))).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		} else {
			ui.Text(app.openedLabel).Style(s.FontWeight(s.Bold), s.SingleLine(true))
			ui.Text(welcomeDriverLabel(string(app.openedDriver))+" · "+app.localized(environmentLabel(app.openedEnvironment))).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		}
		if app.openedReadOnly {
			ui.Text(app.localized("只读连接")).Style(s.TextColor(s.Palette.TextMuted))
		}
		if app.selectedObject != "" {
			ui.Text(app.localized(app.selectedType) + " · " + app.selectedObject).Style(s.TextColor(s.Palette.TextMuted))
			if app.objectColumnsLoading {
				ui.Text(app.localized("正在读取表结构…")).Style(s.TextColor(s.Palette.TextMuted))
			} else if app.objectColumnsError != "" {
				ui.Text(app.localized("读取表结构失败：") + app.objectColumnsError).Style(s.TextColor(s.Palette.Danger))
			} else if len(app.objectColumns) == 0 && isSQLTableOrView(app.selectedType) {
				ui.Text(app.localized("没有列信息。 ")).Style(s.TextColor(s.Palette.TextMuted))
			}
			for _, column := range app.objectColumns {
				flags := ""
				if column.PrimaryKey {
					flags = " · PK"
				}
				if column.NotNull {
					flags += " · NOT NULL"
				}
				switch column.Hidden {
				case 1:
					flags += " · HIDDEN"
				case 2:
					flags += " · GENERATED"
				case 3:
					flags += " · STORED GENERATED"
				}
				ui.Textf("%s · %s%s", column.Name, column.Type, flags).Style(s.SingleLine(true))
			}
			if app.selectedSQL != "" {
				ui.Text(app.localized("SQL 定义")).Style(s.TextColor(s.Palette.TextMuted))
				ui.Text(app.selectedSQL)
			}
		} else {
			ui.Text(app.localized("查询列")).Style(s.TextColor(s.Palette.TextMuted))
			for _, column := range app.activeQuery.columns {
				ui.Text(column.Name + " · " + column.DatabaseType).Style(s.SingleLine(true))
			}
		}
	})
}
