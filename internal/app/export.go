package app

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/connection"
	"github.com/magalab/dbl/internal/safefile"
	"github.com/magalab/dbl/internal/sqlstream"
)

func (app *workbench) exportResult(format sqlstream.ExportFormat) {
	workspace := app.activeQuery
	if app.busy || app.exporting || app.dialogOpen || app.store == nil || workspace == nil {
		return
	}
	statement := strings.TrimSpace(workspace.resultSQL)
	if statement == "" {
		app.status = app.localized("当前结果没有可导出的 SQL。")
		return
	}
	if workspace.resultConnectionID == "" || workspace.resultConnectionID != app.openedConnectionID {
		app.status = app.localized("结果来自另一连接；请先重新连接来源数据库，再导出。")
		return
	}
	if app.openedDriver == connection.DriverSQLite && (workspace.resultPath == "" || workspace.resultPath != app.openedPath) {
		app.status = app.localized("结果来自另一 SQLite 文件；请先重新打开来源文件，再导出。")
		return
	}
	if len(workspace.columns) == 0 {
		app.status = app.localized("当前结果没有可导出的列。")
		return
	}
	store, connectionID, driver, resultPath, openedPath := app.store, app.openedConnectionID, app.openedDriver, workspace.resultPath, app.openedPath
	name := workspace.title
	if workspace.dataView && workspace.dataObject.Name != "" {
		name = workspace.dataObject.Name
	}
	defaultPath := safeExportName(name) + exportExtension(format)
	filterName := strings.TrimPrefix(exportExtension(format), ".")
	dialogTitle := app.localized("导出") + " " + strings.ToUpper(filterName)
	dialogButton := app.localized("导出")
	app.dialogOpen = true
	app.status = app.localized("请选择导出文件保存位置…")
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      app.window,
			Title:       dialogTitle,
			ButtonLabel: dialogButton,
			DefaultPath: defaultPath,
			Filters:     []mygo.FileFilter{{Name: strings.ToUpper(filterName), Extensions: []string{filterName}}},
		})
		app.updateUI(func() {
			app.dialogOpen = false
			if err != nil {
				app.reportError("选择导出文件位置失败", err)
				return
			}
			if path == "" {
				app.status = app.localized("已取消导出。")
				return
			}
			if app.activeQuery != workspace || app.store != store || app.openedConnectionID != connectionID || app.openedDriver != driver || driver == connection.DriverSQLite && (resultPath == "" || resultPath != openedPath || app.openedPath != openedPath) {
				app.status = app.localized("导出来源已变化，请重新选择结果后导出。")
				return
			}
			if filepath.Ext(path) == "" {
				path += exportExtension(format)
			}
			app.exportResultToPath(store, statement, path, format)
		})
	}()
}

func (app *workbench) exportResultToPath(store connection.SQL, statement, path string, format sqlstream.ExportFormat) {
	ctx, cancel := app.withTaskTimeout(exportTimeout)
	app.cancelExport = cancel
	app.exporting = true
	app.status = app.localized("正在只读重跑查询并导出完整结果…")
	go func() {
		file, err := safefile.CreateExport(path)
		var count int64
		var cleanupErr error
		if err == nil {
			count, err = store.Export(ctx, statement, format, file.File())
			if err == nil {
				err = file.Commit()
			}
			if err != nil {
				cleanupErr = file.Abort()
				if cleanupErr != nil {
					err = errors.Join(err, fmt.Errorf("清理临时导出文件失败: %w", cleanupErr))
				}
			}
		}
		canceled := err != nil && cleanupErr == nil && (errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled))
		timedOut := err != nil && cleanupErr == nil && (errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded))
		cancel()
		app.updateUI(func() {
			app.cancelExport = nil
			app.exporting = false
			switch {
			case canceled:
				app.status = app.localized("导出已取消，临时文件已清理。")
			case timedOut:
				app.status = fmt.Sprintf("导出超过 %s，临时文件已清理。", exportTimeout)
			case err != nil && safefile.IsPublished(err):
				app.status = fmt.Sprintf("导出文件已完整生成到 %s，但目录同步失败，断电后是否保留无法确认。", path)
			case err != nil:
				app.reportError("导出失败", err)
			default:
				app.status = fmt.Sprintf("已导出 %d 行到 %s", count, path)
			}
		})
	}()
}

func (app *workbench) addResultExportMenu(menu *ui.Menu, workspace *queryWorkspace) {
	menu.Submenu(app.localized("导出结果"), func(submenu *ui.Menu) {
		app.addResultExportFormats(submenu, workspace)
	})
}

func (app *workbench) addResultExportFormats(menu *ui.Menu, workspace *queryWorkspace) {
	disabled := app.resultExportDisabled(workspace)
	menu.Item(app.localized("导出为 CSV…")).Disabled(disabled).OnClick(func() {
		defer app.refreshUI()
		app.exportResult(sqlstream.CSV)
	})
	menu.Item(app.localized("导出为 JSON…")).Disabled(disabled).OnClick(func() {
		defer app.refreshUI()
		app.exportResult(sqlstream.JSON)
	})
	menu.Item(app.localized("导出为 Markdown…")).Disabled(disabled).OnClick(func() {
		defer app.refreshUI()
		app.exportResult(sqlstream.Markdown)
	})
	menu.Item(app.localized("导出为 SQL INSERT…")).Disabled(disabled).OnClick(func() {
		defer app.refreshUI()
		app.exportResult(sqlstream.SQLInsert)
	})
	loadedDisabled := app.busy || app.exporting || app.dialogOpen || workspace == nil || len(workspace.columns) == 0 || workspace.resultWindow.Len() == 0
	menu.Submenu(app.localized("仅导出当前已加载行"), func(submenu *ui.Menu) {
		submenu.Item(app.localized("导出为 CSV…")).Disabled(loadedDisabled).OnClick(func() {
			defer app.refreshUI()
			app.exportLoadedResult(sqlstream.CSV)
		})
		submenu.Item(app.localized("导出为 JSON…")).Disabled(loadedDisabled).OnClick(func() {
			defer app.refreshUI()
			app.exportLoadedResult(sqlstream.JSON)
		})
		submenu.Item(app.localized("导出为 Markdown…")).Disabled(loadedDisabled).OnClick(func() {
			defer app.refreshUI()
			app.exportLoadedResult(sqlstream.Markdown)
		})
		submenu.Item(app.localized("导出为 SQL INSERT…")).Disabled(loadedDisabled).OnClick(func() {
			defer app.refreshUI()
			app.exportLoadedResult(sqlstream.SQLInsert)
		})
	})
}

func (app *workbench) exportLoadedResult(format sqlstream.ExportFormat) {
	workspace := app.activeQuery
	if app.busy || app.exporting || app.dialogOpen || workspace == nil || len(workspace.columns) == 0 || workspace.resultWindow.Len() == 0 {
		return
	}
	columns := append([]sqlstream.Column(nil), workspace.columns...)
	var rows [][]any
	if !workspace.dataView && strings.TrimSpace(workspace.resultFilter) != "" {
		app.updateResultOrder()
		rows = make([][]any, 0, len(workspace.resultOrder))
		for _, idx := range workspace.resultOrder {
			rows = append(rows, workspace.resultWindow.Row(idx))
		}
	} else if len(workspace.resultOrder) == workspace.resultWindow.Len() && len(workspace.resultOrder) > 0 {
		rows = make([][]any, 0, len(workspace.resultOrder))
		for _, idx := range workspace.resultOrder {
			rows = append(rows, workspace.resultWindow.Row(idx))
		}
	} else {
		rows = make([][]any, workspace.resultWindow.Len())
		for i := range rows {
			rows[i] = workspace.resultWindow.Row(i)
		}
	}
	tableName := "query_results"
	name := workspace.title
	if workspace.dataView && workspace.dataObject.Name != "" {
		name = workspace.dataObject.Name
		tableName = workspace.dataObject.Name
	}
	defaultPath := safeExportName(name) + exportExtension(format)
	filterName := strings.TrimPrefix(exportExtension(format), ".")
	dialogTitle := app.localized("导出") + " " + strings.ToUpper(filterName)
	dialogButton := app.localized("导出")
	app.dialogOpen = true
	app.status = app.localized("请选择导出文件保存位置…")
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      app.window,
			Title:       dialogTitle,
			ButtonLabel: dialogButton,
			DefaultPath: defaultPath,
			Filters:     []mygo.FileFilter{{Name: strings.ToUpper(filterName), Extensions: []string{filterName}}},
		})
		app.updateUI(func() {
			app.dialogOpen = false
			if err != nil {
				app.reportError("选择导出文件位置失败", err)
				return
			}
			if path == "" {
				app.status = app.localized("已取消导出。")
				return
			}
			if filepath.Ext(path) == "" {
				path += exportExtension(format)
			}
			app.exporting = true
			app.status = app.localized("正在导出当前已加载结果…")
			go func() {
				file, createErr := safefile.CreateExport(path)
				var count int64
				var cleanupErr error
				writeErr := createErr
				if writeErr == nil {
					count, writeErr = sqlstream.WriteExport(file.File(), format, tableName, columns, &sqlstream.SliceReader{Rows: rows})
					if writeErr == nil {
						writeErr = file.Commit()
					}
					if writeErr != nil {
						cleanupErr = file.Abort()
						if cleanupErr != nil {
							writeErr = errors.Join(writeErr, fmt.Errorf("清理临时导出文件失败: %w", cleanupErr))
						}
					}
				}
				app.updateUI(func() {
					app.exporting = false
					switch {
					case writeErr != nil && safefile.IsPublished(writeErr):
						app.status = fmt.Sprintf("导出文件已完整生成到 %s，但目录同步失败，断电后是否保留无法确认。", path)
					case writeErr != nil:
						app.reportError("导出失败", writeErr)
					default:
						app.status = fmt.Sprintf("已导出 %d 行到 %s", count, path)
					}
				})
			}()
		})
	}()
}

func (app *workbench) resultExportDisabled(workspace *queryWorkspace) bool {
	disabled := app.busy || app.exporting || app.dialogOpen || app.store == nil || workspace == nil || len(workspace.columns) == 0 || strings.TrimSpace(workspace.resultSQL) == "" || workspace.resultConnectionID == "" || workspace.resultConnectionID != app.openedConnectionID
	if workspace != nil && app.openedDriver == connection.DriverSQLite && (workspace.resultPath == "" || workspace.resultPath != app.openedPath) {
		disabled = true
	}
	return disabled
}

func exportExtension(format sqlstream.ExportFormat) string {
	switch format {
	case sqlstream.JSON:
		return ".json"
	case sqlstream.Markdown:
		return ".md"
	case sqlstream.SQLInsert:
		return ".sql"
	default:
		return ".csv"
	}
}

func safeExportName(name string) string {
	var builder strings.Builder
	for _, r := range strings.TrimSpace(name) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == '.' {
			builder.WriteRune(r)
		} else {
			builder.WriteByte('-')
		}
	}
	name = strings.Trim(builder.String(), "-. ")
	if name == "" {
		return "query-results"
	}
	return name
}

func formatCell(value any, databaseType string) string {
	switch value := value.(type) {
	case nil:
		return "NULL"
	case []byte:
		typ := strings.ToUpper(databaseType)
		if typ == "" || strings.Contains(typ, "BLOB") || strings.Contains(typ, "BINARY") || strings.Contains(typ, "BYTEA") || !utf8.Valid(value) {
			return "base64:" + base64.StdEncoding.EncodeToString(value)
		}
		return strings.ToValidUTF8(string(value), "�")
	case time.Time:
		return value.Format(time.RFC3339Nano)
	default:
		return fmt.Sprint(value)
	}
}
