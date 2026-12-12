package app

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/magalab/dbl/internal/connection"
	"github.com/magalab/dbl/internal/preferences"

	"github.com/magalab/dbl/internal/sqlformat"

	"github.com/magalab/dbl/internal/sqlstream"
)

func (app *workbench) formatSQL() {
	formatted, err := sqlformat.Format(app.activeQuery.query.Buffer.String())
	if err != nil {
		app.reportError("格式化 SQL 失败", err)
		return
	}
	app.activeQuery.query.Buffer.Set(formatted)
	app.errorSummary, app.errorDetails, app.showErrorDetails = "", "", false
	app.status = app.localized("SQL 已格式化。")
}

func (app *workbench) activeQueryRunning() bool {
	return app.activeQuery != nil && app.activeQuery.queryRunning
}

func (app *workbench) activeQueryCancel() context.CancelFunc {
	if app.activeQuery != nil && app.activeQuery.queryCancel != nil {
		return app.activeQuery.queryCancel
	}
	return app.cancelQuery
}

func (app *workbench) cancelWorkspaceQuery(workspace *queryWorkspace) {
	if workspace == nil {
		return
	}
	if workspace.queryCancel != nil {
		workspace.queryCancel()
	}
	workspace.queryRunning = false
	workspace.queryCancel = nil
	workspace.queryCtx = nil
}

func (app *workbench) cancelAllWorkspaceQueries() {
	for _, workspace := range app.workspaces {
		app.cancelWorkspaceQuery(workspace)
	}
}

func (app *workbench) executeSQL() {
	if app.activeQuery == nil || app.activeQuery.query == nil || app.activeQuery.query.Buffer == nil {
		app.status = app.localized("请先新建查询工作区。")
		return
	}
	statement, _ := selectedOrFullSQL(app.activeQuery.query)
	app.executeSQLStatement(statement)
}

func (app *workbench) executeStatementAtCursor() {
	if app.activeQuery == nil || app.activeQuery.query == nil || app.activeQuery.query.Buffer == nil {
		app.status = app.localized("请先新建查询工作区。")
		return
	}
	statement := statementAtCursor(app.activeQuery.query.Buffer.String(), app.activeQuery.query.Cursor())
	app.executeSQLStatement(statement)
}

func (app *workbench) explainActiveSQL() {
	if app.activeQuery == nil || app.activeQuery.query == nil || app.activeQuery.query.Buffer == nil {
		app.status = app.localized("请先新建查询工作区。")
		return
	}
	target := strings.TrimSpace(app.activeQuery.query.SelectedText())
	if target == "" {
		target = statementAtCursor(app.activeQuery.query.Buffer.String(), app.activeQuery.query.Cursor())
	}
	explained, err := explainStatementForDriver(app.openedDriver, target)
	if err != nil {
		app.status = app.localized(err.Error())
		return
	}
	app.executeSQLStatement(explained)
}

func (app *workbench) executeSQLStatement(statement string) {
	if app.busy || app.exporting || app.dialogOpen || app.queryHistorySaving {
		return
	}
	if app.activeQuery == nil {
		app.status = app.localized("请先新建查询工作区。")
		return
	}
	if app.activeQuery.queryRunning {
		return
	}
	if app.store == nil {
		app.status = app.localized("请先打开数据库文件或连接数据库。")
		return
	}
	if app.activeQuery.queryConnectionID != "" && app.activeQuery.queryConnectionID != app.openedConnectionID {
		app.status = app.localized("请先连接此 SQL 草稿所属的数据库。")
		return
	}
	app.activeQuery.implicitQuery = false
	if !app.queryWorkspaceRequested {
		app.queryWorkspaceRequested = true
	}
	statement = strings.TrimSpace(statement)
	if statement == "" {
		app.status = app.localized("SQL 语句为空。")
		return
	}
	if app.aiDraftPending {
		if statement != strings.TrimSpace(app.aiDraftStatement) {
			app.aiDraftStatement, app.aiDraftApproved = statement, false
			app.status = app.localized("AI 草稿已编辑，请先重新审阅目标、语句与风险。")
			return
		}
		if !app.aiDraftApproved {
			app.status = app.localized("请先审阅 AI 草稿并明确确认执行。")
			return
		}
		app.aiDraftPending, app.aiDraftApproved = false, false
	}
	spans := splitSQLStatements(statement)
	needsConfirm := requiresSQLConfirmation(statement, app.openedReadOnly)
	if !needsConfirm {
		for _, span := range spans {
			if requiresSQLConfirmation(span.Text, app.openedReadOnly) {
				needsConfirm = true
				break
			}
		}
	}
	if needsConfirm {
		approval := app.openedConnectionID + "\n" + statement
		if app.sqlConfirmationApproved != approval {
			if app.sqlConfirmationPending == approval {
				return
			}
			app.sqlConfirmationPending = approval
			connectionLabel, driverLabel, environment, selectedObject := app.openedLabel, app.openedDriver, environmentLabel(app.openedEnvironment), app.selectedObject
			riskClass := sqlBatchRiskSummary(statement, spans)
			risk := app.localized(riskClass)
			title := "SQL 写操作确认"
			message := "此语句将在当前数据库连接执行。请核对目标对象和影响范围。"
			if strings.HasPrefix(riskClass, "未知") {
				title = "SQL 执行确认"
				message = "无法确认此语句为只读操作。请检查自定义函数或其他潜在副作用。"
			}
			if app.openedEnvironment == preferences.EnvironmentProduction {
				title = "生产环境 SQL 确认"
			}
			if selectedObject == "" {
				selectedObject = app.localized("无当前选中对象；请从完整 SQL 核对影响对象")
			}
			app.requestConfirmation(
				title,
				message,
				fmt.Sprintf(app.localized("环境：%s\n驱动：%s\n连接：%s\n当前选中对象：%s\n类型估计：%s\n\nSQL：\n%s"), app.localized(environment), welcomeDriverLabel(string(driverLabel)), connectionLabel, selectedObject, risk, statement),
				[]string{"取消", "执行"}, 1,
				func(choice int) {
					app.sqlConfirmationPending = ""
					if choice != 1 {
						app.status = app.localized("已取消 SQL 执行。")
						if app.activeQuery != nil && app.activeQuery.schemaApplyPending {
							app.completeSchemaWorkspaceApply(app.activeQuery, false)
						}
						return
					}
					app.sqlConfirmationApproved = approval
					app.executeSQLStatement(statement)
				},
			)
			return
		}
		app.sqlConfirmationApproved = ""
	}
	if app.activeQuery.schemaApplyPending {
		app.executeSchemaDDL(statement)
		return
	}
	workspace := app.activeQuery
	store := app.store
	app.cancelResultCountForWorkspace(workspace)

	oldCursor, oldCancel, oldCursorWorkspace := app.cursor, app.cancelQuery, app.cursorWorkspace
	if oldCursor != nil {
		owner := oldCursorWorkspace
		if owner == nil {
			owner = workspace
		}
		app.updateWorkspaceHistory(owner, owner.activeHistoryID, time.Time{}, "新查询已启动，停止后续读取")
		owner.streamStopped = true
	}
	if oldCancel != nil {
		oldCancel()
	}
	timeout := app.queryTimeoutDuration()
	ctx, cancel := app.withTaskTimeout(timeout)
	app.cancelQuery = nil
	app.queryContext = nil
	app.cursor = nil
	app.cursorWorkspace = nil
	workspace.queryRunning = true
	workspace.queryCancel = cancel
	workspace.queryCtx = ctx
	workspace.columns = nil
	workspace.resultSQL = statement
	workspace.resultPath = app.openedPath
	workspace.resultConnectionID = app.openedConnectionID
	workspace.resultTotal = 0
	workspace.resultTotalKnown = false
	workspace.resultTotalCounted = false
	workspace.resultCountCancelled = false
	workspace.resultWindow = sqlstream.Window{MaxRows: maxDisplayedRows, MaxBytes: maxRetainedResultBytes}
	workspace.resultPage = 0
	workspace.pageJumpInput = "1"
	workspace.streamStopped = false
	app.resetResultOrder()
	workspace.showHistory = false
	workspace.queryConnectionID = app.openedConnectionID
	workspace.queryNamespace = app.sqlNamespace
	app.status = app.localized("正在执行查询…")
	initialPageSize := resultWorkspacePageSize(workspace)
	started := time.Now()
	app.nextQueryHistoryID++
	workspace.history = append(workspace.history, queryRecord{ID: app.nextQueryHistoryID, SQL: statement, Started: started, Outcome: "执行中"})
	if len(workspace.history) > maxHistoryEntries {
		workspace.history = workspace.history[1:]
	}
	historyID := app.nextQueryHistoryID
	workspace.activeHistoryID = historyID
	app.persistQueryHistory()
	go func() {
		if oldCursor != nil {
			_ = oldCursor.Close()
		}
		finalStatement := statement
		var prefixAffected int64
		if len(spans) > 1 {
			for idx := 0; idx < len(spans)-1; idx++ {
				part := spans[idx].Text
				if _, eligible := dmlStatementVerb(part); eligible {
					if executor, ok := store.(connection.SQLExecutor); ok {
						n, execErr := executor.ExecStatement(ctx, part)
						if execErr != nil {
							timedOut := errors.Is(ctx.Err(), context.DeadlineExceeded)
							cancelled := errors.Is(ctx.Err(), context.Canceled)
							cancel()
							app.updateUI(func() {
								if workspace.queryCtx == ctx {
									workspace.queryRunning = false
									workspace.queryCancel = nil
									workspace.queryCtx = nil
								}
								var outcome string
								if timedOut {
									outcome = fmt.Sprintf("查询超过 %s，已停止。", timeout)
								} else if cancelled {
									outcome = app.localized("查询已取消。")
								} else {
									if app.activeQuery == workspace {
										app.reportError("查询失败", fmt.Errorf("statement %d/%d: %w", idx+1, len(spans), execErr))
									}
									outcome = app.localized("查询失败")
								}
								if app.activeQuery == workspace && (timedOut || cancelled) {
									app.status = outcome
								}
								app.updateWorkspaceHistory(workspace, historyID, started, outcome)
							})
							return
						}
						prefixAffected += n
						continue
					}
				}
				partCursor, partErr := store.StartQuery(ctx, part)
				if partErr != nil {
					timedOut := errors.Is(ctx.Err(), context.DeadlineExceeded)
					cancelled := errors.Is(ctx.Err(), context.Canceled)
					cancel()
					app.updateUI(func() {
						if workspace.queryCtx == ctx {
							workspace.queryRunning = false
							workspace.queryCancel = nil
							workspace.queryCtx = nil
						}
						var outcome string
						if timedOut {
							outcome = fmt.Sprintf("查询超过 %s，已停止。", timeout)
						} else if cancelled {
							outcome = app.localized("查询已取消。")
						} else {
							if app.activeQuery == workspace {
								app.reportError("查询失败", fmt.Errorf("statement %d/%d: %w", idx+1, len(spans), partErr))
							}
							outcome = app.localized("查询失败")
						}
						if app.activeQuery == workspace && (timedOut || cancelled) {
							app.status = outcome
						}
						app.updateWorkspaceHistory(workspace, historyID, started, outcome)
					})
					return
				}
				_ = partCursor.Close()
			}
			finalStatement = spans[len(spans)-1].Text
		}
		if _, eligible := dmlStatementVerb(finalStatement); eligible {
			if executor, ok := store.(connection.SQLExecutor); ok {
				count, execErr := executor.ExecStatement(ctx, finalStatement)
				timedOut := errors.Is(ctx.Err(), context.DeadlineExceeded)
				cancelled := errors.Is(ctx.Err(), context.Canceled)
				cancel()
				app.updateUI(func() {
					if workspace.queryCtx == ctx {
						workspace.queryRunning = false
						workspace.queryCancel = nil
						workspace.queryCtx = nil
					}
					var outcome string
					if timedOut {
						outcome = fmt.Sprintf("查询超过 %s，已停止。", timeout)
					} else if cancelled {
						outcome = app.localized("查询已取消。")
					} else if execErr != nil {
						if app.activeQuery == workspace {
							app.reportError("查询失败", execErr)
						}
						outcome = app.localized("查询失败")
					} else {
						outcome = fmt.Sprintf(app.localized("SQL 执行完成 · 影响 %d 行"), count+prefixAffected)
					}
					if app.activeQuery == workspace && execErr == nil {
						app.status = outcome
					}
					app.updateWorkspaceHistory(workspace, historyID, started, outcome)
				})
				return
			}
		}
		cursor, err := store.StartQuery(ctx, finalStatement)
		if err != nil {
			timedOut := errors.Is(ctx.Err(), context.DeadlineExceeded)
			cancelled := errors.Is(ctx.Err(), context.Canceled)
			cancel()
			app.updateUI(func() {
				if workspace.queryCtx == ctx {
					workspace.queryRunning = false
					workspace.queryCancel = nil
					workspace.queryCtx = nil
				}
				var outcome string
				if timedOut {
					outcome = fmt.Sprintf("查询超过 %s，已停止。", timeout)
				} else if cancelled {
					outcome = app.localized("查询已取消。")
				} else {
					if app.activeQuery == workspace {
						app.reportError("查询失败", err)
					}
					outcome = app.localized("查询失败")
				}
				if app.activeQuery == workspace && err == nil {
					app.status = outcome
				} else if app.activeQuery == workspace && (timedOut || cancelled) {
					app.status = outcome
				}
				app.updateWorkspaceHistory(workspace, historyID, started, outcome)
			})
			return
		}
		columns := cursor.Columns()
		rows, done, err := cursor.NextBatch(initialPageSize)
		timedOut := errors.Is(ctx.Err(), context.DeadlineExceeded)
		cancelled := errors.Is(ctx.Err(), context.Canceled)
		terminal := done || err != nil || cancelled || timedOut
		if terminal {
			_ = cursor.Close()
			cancel()
		}
		app.updateUI(func() {
			if workspace.queryCtx == ctx {
				workspace.queryRunning = false
				workspace.queryCancel = nil
				workspace.queryCtx = nil
			}
			workspace.columns = columns
			if workspace.dataView {
				workspace.dataResultColumns = append([]sqlstream.Column(nil), columns...)
			}
			app.appendWorkspaceResultRows(workspace, rows)
			var outcome string
			if terminal {
				workspace.streamStopped = !done || err != nil || cancelled || timedOut
				if done && err == nil && !cancelled && !timedOut {
					workspace.resultTotal = workspace.resultWindow.Total
					workspace.resultTotalKnown = true
					workspace.resultTotalCounted = false
				}
				if timedOut {
					outcome = fmt.Sprintf("查询超过 %s，已停止 · 已读取 %d 行", timeout, workspace.resultWindow.Total)
				} else if cancelled {
					outcome = fmt.Sprintf("查询已取消 · 已读取 %d 行", workspace.resultWindow.Total)
				} else if err != nil {
					if app.activeQuery == workspace {
						app.reportError("查询失败", err)
					}
					outcome = app.localized("查询失败")
				} else if len(columns) == 0 {
					outcome = app.localized("SQL 执行完成 · 此语句没有返回结果集")
				} else {
					outcome = fmt.Sprintf("查询完成 · %d 行", workspace.resultWindow.Total)
				}
			} else if app.activeQuery == workspace {
				app.cursor = cursor
				app.cursorWorkspace = workspace
				app.queryContext = ctx
				app.cancelQuery = cancel
				outcome = app.localized("查询结果还有后续页。")
			} else {
				// Workspace is no longer active; keep initial rows and release the cursor.
				go func() {
					_ = cursor.Close()
					cancel()
				}()
				workspace.streamStopped = true
				outcome = fmt.Sprintf("查询完成 · %d 行", workspace.resultWindow.Total)
			}
			if app.activeQuery == workspace && (err == nil || timedOut || cancelled) {
				app.status = outcome
			}
			app.updateWorkspaceHistory(workspace, historyID, started, outcome)
		})
	}()
}

// dmlStatementVerb conservatively recognizes direct DML without RETURNING.
// CTE-prefixed and uncommon dialect statements remain on the query path.
func dmlStatementVerb(statement string) (string, bool) {
	rest := strings.TrimSpace(statement)
	for {
		switch {
		case strings.HasPrefix(rest, "--"):
			if end := strings.IndexByte(rest, '\n'); end >= 0 {
				rest = strings.TrimSpace(rest[end+1:])
			} else {
				return "", false
			}
		case strings.HasPrefix(rest, "/*"):
			if end := strings.Index(rest[2:], "*/"); end >= 0 {
				rest = strings.TrimSpace(rest[end+4:])
			} else {
				return "", false
			}
		default:
			goto verb
		}
	}
verb:
	// Only one direct statement can use Exec: a following SELECT must retain
	// its result set. Even semicolons in literals conservatively use Query.
	rest = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(rest), ";"))
	if strings.Contains(rest, ";") {
		return "", false
	}
	fields := strings.Fields(rest)
	if len(fields) == 0 || strings.Contains(strings.ToUpper(rest), "RETURNING") {
		return "", false
	}
	verb := strings.ToUpper(strings.Trim(fields[0], ";"))
	switch verb {
	case "INSERT", "UPDATE", "DELETE", "REPLACE":
		return verb, true
	default:
		return "", false
	}
}

func (app *workbench) fetchNextResultPage() {
	if app.activeQuery == nil {
		return
	}
	workspace := app.activeQuery
	currentPage := workspace.resultPage
	if workspace.dataView {
		currentPage = workspace.dataPage
	}
	app.fetchResultPage(currentPage + 1)
}

func (app *workbench) fetchResultPage(targetPage int) {
	if app.busy || app.exporting || app.dialogOpen || app.activeQuery == nil || app.cursor == nil || app.queryContext == nil || targetPage < 0 {
		return
	}
	workspace := app.activeQuery
	cursor, ctx, historyID := app.cursor, app.queryContext, workspace.activeHistoryID
	pageSize := resultWorkspacePageSize(workspace)
	rowsToRead := (targetPage+1)*pageSize - workspace.resultWindow.Len()
	if rowsToRead <= 0 {
		return
	}
	rowsToRead = min(rowsToRead, sqlstream.MaxBatchSize)
	retainedRowsBefore := workspace.resultWindow.Len()
	pageReadStarted := time.Now()
	workspace.resultPageReadStarted = pageReadStarted
	app.busy = true
	app.status = app.localized("正在加载下一页…")
	go func() {
		rows, done, err := cursor.NextBatch(rowsToRead)
		pageReadDuration := time.Since(pageReadStarted)
		timedOut := errors.Is(ctx.Err(), context.DeadlineExceeded)
		cancelled := errors.Is(ctx.Err(), context.Canceled)
		terminal := done || err != nil || cancelled || timedOut
		if terminal {
			_ = cursor.Close()
		}
		app.updateUI(func() {
			app.busy = false
			workspace.resultPageReadStarted = time.Time{}
			for i := range workspace.history {
				if workspace.history[i].ID == historyID {
					workspace.history[i].Duration += pageReadDuration
					break
				}
			}
			if len(rows) > 0 {
				workspace.resultWindow.Append(rows)
				workspace.resultOrderDirty = true
			}
			if len(rows) > 0 {
				lastLoadedPage := resultPageCount(workspace.resultWindow.Len(), pageSize) - 1
				pageToShow := min(targetPage, lastLoadedPage)
				if workspace.dataView {
					workspace.dataPage = pageToShow
					workspace.dataSelectedRow = -1
				} else {
					workspace.resultPage = pageToShow
				}
				workspace.pageJumpInput = strconv.Itoa(pageToShow + 1)
			}
			if terminal {
				app.cursor = nil
				if app.cancelQuery != nil {
					app.cancelQuery()
				}
				app.cancelQuery = nil
				app.queryContext = nil
				workspace.streamStopped = !done || err != nil || cancelled || timedOut
				if done && err == nil && !cancelled && !timedOut {
					workspace.resultTotal = workspace.resultWindow.Total
					workspace.resultTotalKnown = true
					workspace.resultTotalCounted = false
				}
				if timedOut {
					app.status = fmt.Sprintf("读取结果超过 %s，已停止。", app.queryTimeoutDuration())
				} else if cancelled {
					app.status = app.localized("后续结果读取已取消。")
				} else if err != nil {
					app.reportError("查询失败", err)
				} else {
					app.status = fmt.Sprintf("查询完成 · 共读取 %d 行", workspace.resultWindow.Total)
				}
			} else {
				app.status = app.localized("查询结果还有后续页。")
			}
			app.updateWorkspaceHistory(workspace, historyID, time.Time{}, app.status)
			if !terminal && targetPage >= resultPageCount(workspace.resultWindow.Len(), pageSize) &&
				workspace.resultWindow.Len() > retainedRowsBefore && workspace.resultWindow.Len() < maxDisplayedRows {
				app.fetchResultPage(targetPage)
			} else if !terminal && targetPage >= resultPageCount(workspace.resultWindow.Len(), pageSize) &&
				workspace.resultWindow.Len() <= retainedRowsBefore && app.activeQuery == workspace {
				app.status = app.localized("当前结果窗口无法保留更多行，已跳转到最远可用页。")
			}
		})
	}()
}

func (app *workbench) countRemainingResultRows() {
	if app.activeQuery == nil {
		return
	}
	workspace := app.activeQuery
	if app.resultCountWorkspace == workspace {
		app.cancelResultCountForWorkspace(workspace)
		return
	}
	if app.busy || app.exporting || app.dialogOpen || app.store == nil || app.resultCountWorkspace != nil ||
		workspace.resultConnectionID == "" || workspace.resultConnectionID != app.openedConnectionID ||
		workspace.resultTotalKnown || len(workspace.columns) == 0 || (workspace.dataView && (len(workspace.dataChanges) > 0 || workspace.dataCellEditing || workspace.dataInsertEditing)) {
		return
	}
	countStatement, ok := resultCountStatement(workspace.resultSQL)
	if !ok {
		app.status = app.localized("此查询不支持安全的总数统计。")
		return
	}
	store := app.store
	cancelable, supportsServerCancel := store.(connection.QueryCancellation)
	connectionID := workspace.resultConnectionID
	countedSQL := workspace.resultSQL
	historyID := workspace.activeHistoryID
	timeout := app.queryTimeoutDuration()
	ctx, cancel := app.withTaskTimeout(timeout)
	app.resultCountGeneration++
	generation := app.resultCountGeneration
	app.resultCountWorkspace = workspace
	app.cancelResultCount = cancel
	app.cancelResultCountServer = nil
	app.resultCountCancelRequested = false
	app.resultCountServerCancelReady = supportsServerCancel
	app.resultCountServerCancelSent = false
	app.resultCountCancelError = ""
	app.resultCountServerCancelDone = nil
	app.resultCountServerCancelMu.Lock()
	app.resultCountServerCancelTask = nil
	app.resultCountServerCancelMu.Unlock()
	cancelSignal := &atomic.Bool{}
	app.resultCountCancelSignal = cancelSignal
	workspace.resultCountCancelled = false
	if app.activeQuery == workspace {
		app.status = app.localized("正在数据库中统计总数…")
	}
	go func() {
		defer cancel()
		var total int64
		registerServerCancel := func(serverCancel connection.QueryCancel) {
			app.resultCountServerCancelMu.Lock()
			app.resultCountServerCancelTask = serverCancel
			app.resultCountServerCancelMu.Unlock()
			app.updateUI(func() {
				if app.resultCountGeneration != generation || app.resultCountWorkspace != workspace {
					return
				}
				app.cancelResultCountServer = serverCancel
				if app.resultCountCancelRequested {
					app.cancelResultCountOnServer(workspace)
				}
			})
		}
		var cursor *sqlstream.Cursor
		var err error
		if supportsServerCancel {
			cursor, err = cancelable.StartQueryWithCancellation(ctx, countStatement, registerServerCancel)
		} else {
			cursor, err = store.StartQuery(ctx, countStatement)
		}
		if cursor == nil && err == nil {
			err = fmt.Errorf("count query returned no cursor")
		}
		if cursor != nil {
			if err == nil {
				var rows [][]any
				rows, _, err = cursor.NextBatch(1)
				if err == nil {
					if len(rows) != 1 || len(rows[0]) != 1 {
						err = fmt.Errorf("count query returned an unexpected result")
					} else {
						total, err = resultCountValue(rows[0][0])
					}
				}
				if err == nil {
					var extra [][]any
					var done bool
					extra, done, err = cursor.NextBatch(1)
					if err == nil && (len(extra) > 0 || !done) {
						err = fmt.Errorf("count query returned more than one row")
					}
				}
			}
			if closeErr := cursor.Close(); err == nil && closeErr != nil {
				err = closeErr
			}
		}
		timedOut := errors.Is(ctx.Err(), context.DeadlineExceeded)
		cancelled := errors.Is(ctx.Err(), context.Canceled) || cancelSignal.Load()
		app.updateUI(func() {
			if app.resultCountGeneration != generation || app.resultCountWorkspace != workspace {
				return
			}
			app.resultCountWorkspace = nil
			app.cancelResultCount = nil
			app.cancelResultCountServer = nil
			app.resultCountCancelRequested = false
			app.resultCountServerCancelReady = false
			app.resultCountServerCancelSent = false
			app.resultCountCancelSignal = nil
			app.resultCountServerCancelDone = nil
			app.resultCountServerCancelMu.Lock()
			app.resultCountServerCancelTask = nil
			app.resultCountServerCancelMu.Unlock()
			resultStillCurrent := workspace.resultConnectionID == connectionID && workspace.resultSQL == countedSQL && workspace.activeHistoryID == historyID
			switch {
			case timedOut:
				if resultStillCurrent && app.activeQuery == workspace && !app.busy {
					app.status = fmt.Sprintf(app.localized("总数统计超过 %s，已停止。"), timeout)
				}
			case cancelled:
				workspace.resultCountCancelled = true
				if resultStillCurrent && app.activeQuery == workspace && !app.busy {
					if app.resultCountCancelError != "" {
						app.status = fmt.Sprintf(app.localized("数据库端取消请求失败：%s"), app.resultCountCancelError)
					} else {
						app.status = app.localized("总数统计已取消。")
					}
				}
			case err != nil:
				if resultStillCurrent && app.activeQuery == workspace && app.openedConnectionID == connectionID && !app.busy {
					app.reportError("统计总数失败", err)
				}
			default:
				if !resultStillCurrent {
					return
				}
				workspace.resultTotal = total
				workspace.resultTotalKnown = true
				workspace.resultTotalCounted = true
				if app.activeQuery == workspace {
					app.status = fmt.Sprintf(app.localized("总数统计完成 · 共 %d 行"), total)
				}
			}
		})
	}()
}

func (app *workbench) cancelResultCountForWorkspace(workspace *queryWorkspace) {
	if workspace == nil || app.resultCountWorkspace != workspace {
		return
	}
	if app.resultCountCancelRequested {
		return
	}
	app.resultCountCancelRequested = true
	if app.resultCountCancelSignal != nil {
		app.resultCountCancelSignal.Store(true)
	}
	if !app.resultCountServerCancelReady && app.cancelResultCount != nil {
		app.cancelResultCount()
	}
	app.cancelResultCountOnServer(workspace)
	if app.activeQuery == workspace {
		app.status = app.localized("正在停止总数统计…")
	}
}

func (app *workbench) cancelResultCountOnServer(workspace *queryWorkspace) {
	if workspace == nil || app.resultCountWorkspace != workspace || !app.resultCountServerCancelReady || app.resultCountServerCancelSent {
		return
	}
	serverCancel := app.cancelResultCountServer
	if serverCancel == nil {
		app.resultCountServerCancelMu.Lock()
		serverCancel = app.resultCountServerCancelTask
		app.resultCountServerCancelMu.Unlock()
	}
	if serverCancel == nil {
		return
	}
	cancelQuery := app.cancelResultCount
	generation := app.resultCountGeneration
	app.resultCountServerCancelSent = true
	done := make(chan struct{})
	app.resultCountServerCancelDone = done
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		err := serverCancel(ctx)
		cancel()
		if err == nil {
			// The server has acknowledged KILL QUERY. Only now cancel the local
			// context, so the driver cannot make the UI look finished while the
			// database is still working on the aggregate.
			if cancelQuery != nil {
				cancelQuery()
			}
			close(done)
			return
		}
		close(done)
		app.updateUI(func() {
			if app.resultCountGeneration != generation || app.resultCountWorkspace != workspace {
				return
			}
			app.resultCountCancelError = err.Error()
			app.resultCountServerCancelSent = false
			if app.activeQuery == workspace && !app.busy {
				app.status = fmt.Sprintf(app.localized("数据库端取消请求失败：%s"), app.resultCountCancelError)
			}
		})
	}()
}

func (app *workbench) cancelResultCountForConnection(connectionID string) <-chan struct{} {
	if app.resultCountWorkspace != nil && app.resultCountWorkspace.resultConnectionID == connectionID {
		workspace := app.resultCountWorkspace
		app.cancelResultCountForWorkspace(workspace)
		serverDone := app.resultCountServerCancelDone
		cancelQuery := app.cancelResultCount
		if serverDone == nil {
			if cancelQuery != nil {
				cancelQuery()
			}
			return nil
		}
		stopped := make(chan struct{})
		go func() {
			<-serverDone
			if cancelQuery != nil {
				cancelQuery()
			}
			close(stopped)
		}()
		return stopped
	}
	return nil
}

// resultCountStatement wraps only a single SELECT already classified as a
// side-effect-free read. The original query is re-executed server-side, so
// unknown or mutating statements must never reach this path.
func resultCountStatement(statement string) (string, bool) {
	statement = strings.TrimSpace(statement)
	if statement == "" || !strings.HasPrefix(sqlRiskSummary(statement), "读取类") {
		return "", false
	}
	code := sqlRiskCode(statement)
	fields := strings.Fields(code)
	if len(fields) == 0 || !strings.EqualFold(fields[0], "SELECT") {
		return "", false
	}
	codeEnd := len(strings.TrimRight(code, " \t\r\n\v\f"))
	if codeEnd > 0 && code[codeEnd-1] == ';' {
		statement = statement[:codeEnd-1] + statement[codeEnd:]
		code = code[:codeEnd-1] + code[codeEnd:]
	}
	if strings.Contains(code, ";") {
		return "", false
	}
	return "SELECT COUNT(*) FROM (\n" + statement + "\n) AS dbl_result_count", true
}

func resultCountValue(value any) (int64, error) {
	var text string
	switch typed := value.(type) {
	case int:
		if typed < 0 {
			return 0, fmt.Errorf("count value is negative")
		}
		return int64(typed), nil
	case int32:
		if typed < 0 {
			return 0, fmt.Errorf("count value is negative")
		}
		return int64(typed), nil
	case int64:
		if typed < 0 {
			return 0, fmt.Errorf("count value is negative")
		}
		return typed, nil
	case uint:
		if uint64(typed) > uint64(^uint64(0)>>1) {
			return 0, fmt.Errorf("count value exceeds int64")
		}
		return int64(typed), nil
	case uint32:
		return int64(typed), nil
	case uint64:
		if typed > uint64(^uint64(0)>>1) {
			return 0, fmt.Errorf("count value exceeds int64")
		}
		return int64(typed), nil
	case []byte:
		text = string(typed)
	case string:
		text = typed
	default:
		text = fmt.Sprint(value)
	}
	total, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	if err != nil || total < 0 {
		if err == nil {
			err = fmt.Errorf("count value is negative")
		}
		return 0, fmt.Errorf("invalid count value: %w", err)
	}
	return total, nil
}

func (app *workbench) appendResultRows(rows [][]any) {
	app.appendWorkspaceResultRows(app.activeQuery, rows)
}

func (app *workbench) appendWorkspaceResultRows(workspace *queryWorkspace, rows [][]any) {
	if workspace == nil || len(rows) == 0 {
		return
	}
	workspace.resultWindow.Append(rows)
	workspace.resultOrderDirty = true
}

func (app *workbench) resetResultOrder() {
	app.activeQuery.resultSort = ui.SortOrder{}
	app.activeQuery.resultOrder = nil
	app.activeQuery.resultOrderDirty = true
	app.activeQuery.lastSortColumn = ""
	app.activeQuery.lastSortDesc = false
	app.activeQuery.resultFilter = ""
	app.activeQuery.lastResultFilter = ""
}
