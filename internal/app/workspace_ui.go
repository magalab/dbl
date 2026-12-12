package app

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/magalab/dbl/internal/connection"
	"github.com/magalab/dbl/internal/preferences"
)

func (app *workbench) workspace() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		if app.queryWorkspaceRequested {
			app.workspaceTabs()
		}
		if app.sqliteOverview && app.store != nil && app.openedDriver == connection.DriverSQLite {
			app.sqlConnectionOverview()
			return
		}
		if app.redisOverview && app.keyStore != nil {
			app.redisInstanceOverview()
			return
		}
		if app.activeQuery != nil && app.activeQuery.connectionView && !connectionViewAvailable(app, app.activeQuery) {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Text(app.activeQuery.title).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(1)
				ui.Text(app.localized("连接已关闭")).Style(s.TextColor(s.Palette.TextMuted))
				for _, profile := range app.connectionProfiles {
					if app.activeQuery.connectionDriver == connection.DriverRedis && strings.HasPrefix(app.activeQuery.connectionID, "redis:"+profile.ID+":db:") {
						if database, err := strconv.Atoi(strings.TrimPrefix(app.activeQuery.connectionID, "redis:"+profile.ID+":db:")); err == nil {
							profile.RedisDB = database
						}
						reconnect := ui.PrimaryButton(app.localized("重新连接"))
						reconnect.Disabled(app.busy || app.exporting || app.dialogOpen)
						reconnect.OnClick(func() {
							defer app.refreshUI()
							app.openRedis(profile, true)
						})
						break
					}
					if profileConnectionID(profile) == app.activeQuery.connectionID {
						reconnect := ui.PrimaryButton(app.localized("重新连接"))
						reconnect.Disabled(app.busy || app.exporting || app.dialogOpen)
						reconnect.OnClick(func() {
							defer app.refreshUI()
							app.openSavedProfile(profile)
						})
						break
					}
				}
			})
			return
		}
		if app.activeQuery != nil && app.activeQuery.connectionView &&
			(app.activeQuery.connectionDriver == connection.DriverPostgreSQL || app.activeQuery.connectionDriver == connection.DriverMySQL) && app.store != nil {
			if app.activeQuery.connectionViewNamespace != "" && app.activeQuery.connectionViewNamespace == app.sqlNamespace {
				app.sqlNamespaceOverview(app.activeQuery.connectionViewNamespace)
			} else {
				app.sqlConnectionOverview()
			}
			return
		}
		if app.aiFullPage {
			app.aiWorkspace()
			return
		}
		if app.documentStore != nil {
			if app.mongoSelectedColl == "" {
				if app.mongoSelectedDB != "" {
					app.mongoDatabaseOverview()
				} else {
					app.mongoConnectionOverview()
				}
				return
			}
			app.ensureMongoQueryEditors()
			ui.Row().Style(s.Padding(8, 12), s.Gap(10)).Children(func() {
				ui.Text(app.localized("MongoDB 文档")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(1)
				ui.Text(app.openedLabel+" · "+app.localized(environmentLabel(app.openedEnvironment))).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			})
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
					ui.Text(app.mongoSelectedDB + " / " + app.mongoSelectedColl).Style(s.FontWeight(s.Bold))
					mode := app.checkbox(&app.mongoUsePipeline, app.localized("使用聚合管道"))
					mode.Disabled(app.busy || app.dialogOpen)
					if app.mongoUsePipeline {
						app.mongoPipelineEditor.ReadOnly = app.busy || app.dialogOpen
						app.applyEditorFont(app.mongoPipelineEditor)
						editor.View(app.mongoPipelineEditor).Style(s.Width(s.Fill)).Label(app.localized("MongoDB aggregation pipeline JSON"))
					} else {
						app.mongoFilterEditor.ReadOnly = app.busy || app.dialogOpen
						app.mongoProjectionEditor.ReadOnly = app.busy || app.dialogOpen
						app.applyEditorFont(app.mongoFilterEditor)
						editor.View(app.mongoFilterEditor).Style(s.Width(s.Fill)).Label(app.localized("MongoDB filter JSON"))
						app.applyEditorFont(app.mongoProjectionEditor)
						editor.View(app.mongoProjectionEditor).Style(s.Width(s.Fill)).Label(app.localized("MongoDB projection JSON"))
					}
					ui.Row().Style(s.Gap(6)).Children(func() {
						search := ui.PrimaryButton(app.localized("查询文档"))
						search.Disabled(app.busy || app.dialogOpen)
						search.OnClick(func() {
							defer app.refreshUI()
							app.queryMongoDocuments(true)
						})
						if app.mongoHasMore {
							more := ui.Button(app.localized("加载下一页"))
							more.Disabled(app.busy || app.dialogOpen)
							more.OnClick(func() {
								defer app.refreshUI()
								app.queryMongoDocuments(false)
							})
						}
						create := ui.Button(app.localized("新建文档"))
						create.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
						create.OnClick(func() {
							defer app.refreshUI()
							app.newMongoDocument()
						})
					})
					if len(app.mongoDocuments) == 0 && app.mongoSelectedID == "" && !app.mongoNewDocument {
						ui.Text(app.localized("执行查询以加载文档。"))
					}
					for _, document := range app.mongoDocuments {
						label := document.IDJSON + "  " + document.PreviewJSON
						if document.Truncated {
							label += " …"
						}
						button := ui.Button(label).Selected(document.IDJSON == app.mongoSelectedID)
						button.Disabled(app.busy || app.dialogOpen)
						button.OnClick(func() {
							defer app.refreshUI()
							app.inspectMongoDocument(document.IDJSON)
						})
					}
					if app.mongoEditor != nil {
						title := "文档详情"
						if app.mongoNewDocument {
							title = "新建文档 JSON"
						} else {
							ui.Text(app.localized("文档 ID：") + app.mongoSelectedID).Style(s.TextColor(s.Palette.TextMuted))
						}
						ui.Text(title).Role(ui.RoleHeading).Level(2)
						app.mongoEditor.ReadOnly = app.mongoDocumentTruncated || app.busy || app.dialogOpen || (!app.mongoNewDocument && app.openedReadOnly)
						app.applyEditorFont(app.mongoEditor)
						editor.View(app.mongoEditor).Style(s.Width(s.Fill)).Label(app.localized("MongoDB 文档 JSON"))
						if !app.mongoDocumentTruncated {
							tree := app.checkbox(&app.mongoTreeVisible, app.localized("显示可折叠 JSON 字段树"))
							tree.Disabled(app.busy || app.dialogOpen)
							if app.mongoTreeVisible {
								app.renderMongoJSONTree(app.mongoEditor.Buffer.String())
							}
						}
						if app.mongoDocumentTruncated {
							ui.Text(app.localized("文档超过 1 MiB，已截断为只读预览，不能提交替换。"))
						}
						if !app.mongoDocumentTruncated && !app.openedReadOnly {
							preview := ui.Button(app.localized("预览文档 diff"))
							preview.Disabled(app.busy || app.dialogOpen)
							preview.OnClick(func() {
								defer app.refreshUI()
								app.mongoShowDiff = true
							})
							commit := ui.PrimaryButton(app.localized("确认并提交文档…"))
							commit.Disabled(app.busy || app.dialogOpen || !app.mongoShowDiff)
							commit.OnClick(func() {
								defer app.refreshUI()
								app.commitMongoDocument()
							})
						}
						if app.mongoShowDiff {
							ui.Text(app.localized("变更 diff")).Style(s.FontWeight(s.Bold))
							ui.Text(app.localizedMongoDiffPreview(app.mongoOriginalJSON, app.mongoEditor.Buffer.String(), app.mongoNewDocument)).Selectable()
						}
					}
				})
			})
			return
		}
		if app.etcdStore != nil {
			app.etcdWorkspace()
			return
		}
		if app.keyStore != nil {
			app.redisWorkspace()
			return
		}
		if app.activeQuery != nil && app.activeQuery.postgresRoleManager {
			if app.store == nil || app.openedDriver != connection.DriverPostgreSQL || app.openedConnectionID != app.activeQuery.queryConnectionID {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(app.localized("PostgreSQL 角色面板需要连接对应数据库。"))
					for _, profile := range app.connectionProfiles {
						if profileConnectionID(profile) != app.activeQuery.queryConnectionID {
							continue
						}
						reconnect := iconPrimaryButton(app.localized("重新连接"), actionIcons["refresh"])
						reconnect.Disabled(app.busy || app.exporting || app.dialogOpen)
						reconnect.OnClick(func() {
							defer app.refreshUI()
							app.openSavedProfile(profile)
						})
						break
					}
				})
				return
			}
			app.postgresRoleManagerWorkspace(app.activeQuery)
			return
		}
		if app.activeQuery != nil && app.activeQuery.mysqlUserManager {
			if app.store == nil || app.openedDriver != connection.DriverMySQL || app.openedConnectionID != app.activeQuery.queryConnectionID {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(app.localized("MySQL 用户面板需要连接对应数据库。"))
					for _, profile := range app.connectionProfiles {
						if profileConnectionID(profile) != app.activeQuery.queryConnectionID {
							continue
						}
						reconnect := iconPrimaryButton(app.localized("重新连接"), actionIcons["refresh"])
						reconnect.Disabled(app.busy || app.exporting || app.dialogOpen)
						reconnect.OnClick(func() {
							defer app.refreshUI()
							app.openSavedProfile(profile)
						})
						break
					}
				})
				return
			}
			app.mysqlUserManagerWorkspace(app.activeQuery)
			return
		}
		if app.store != nil && !app.queryWorkspaceRequested {
			app.sqlConnectionOverview()
			return
		}
		if app.activeQuery == nil {
			if app.store != nil {
				app.sqlConnectionOverview()
			} else {
				app.connectionWelcome()
			}
			return
		}
		if app.activeQuery != nil && app.activeQuery.schemaView {
			if !app.activeQuery.schemaLoaded && !app.activeQuery.schemaLoading && app.activeQuery.schemaLoadError == "" && app.activeQuery.schemaConnectionID == app.openedConnectionID {
				app.loadSchemaWorkspaceColumns(app.activeQuery)
			}
			app.schemaWorkspace(app.activeQuery)
			return
		}
		if app.activeQuery != nil && app.activeQuery.dataView {
			app.dataWorkspace()
			return
		}
		ui.Row().Style(s.Padding(8, 12), s.Gap(10)).Children(func() {
			ui.Text(app.localized(app.activeQuery.title)).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(1)
			if app.store == nil {
				ui.Text(app.localized("未连接")).Style(s.TextColor(s.Palette.TextMuted))
				if app.activeQuery.queryConnectionID != "" {
					ui.Text(app.activeQuery.queryConnectionID).Style(s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0), s.TextColor(s.Palette.TextMuted))
					for _, profile := range app.connectionProfiles {
						if profileConnectionID(profile) != app.activeQuery.queryConnectionID {
							continue
						}
						reconnect := iconButton(app.localized("重新连接"), actionIcons["refresh"])
						reconnect.Disabled(app.busy || app.exporting || app.dialogOpen)
						reconnect.OnClick(func() {
							defer app.refreshUI()
							app.openSavedProfile(profile)
						})
						break
					}
				}
			} else {
				mode := ""
				if app.openedReadOnly {
					mode = " · " + app.localized("只读")
				}
				ui.Text(strings.ToUpper(string(app.openedDriver))+mode+" · "+app.openedLabel+" · "+app.localized(environmentLabel(app.openedEnvironment))).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			}
		})
		if app.queryDraftsEnabled && app.activeQuery.query.Buffer.Len() > preferences.MaxQueryDraftSQLBytes {
			ui.Text(app.localized("此 SQL 草稿超过 256 KiB，不会自动保存。")).Style(s.Padding(4, 12), s.TextColor(s.Palette.Danger))
		}
		ui.Row().Style(s.Width(s.Fill), s.Padding(4, 12), s.Gap(6)).Children(func() {
			if app.sqlQueryTabActive() && !app.aiDraftPending {
				switch {
				case (app.busy && app.cancelQuery != nil) || app.activeQueryRunning():
					cancel := iconButton(app.localized("取消查询"), actionIcons["stop"]).Style(s.Width(32), s.Height(32), s.Padding(5), s.TextColor(s.Palette.Danger))
					cancel.Disabled(app.dialogOpen)
					cancel.OnClick(func() {
						if cancelFn := app.activeQueryCancel(); cancelFn != nil {
							cancelFn()
						}
					})
				case app.cursor != nil && !app.busy:
					// Result stream actions live in the results panel footer.
				default:
					executeButton := iconPrimaryButton(app.localized("执行 SQL"), actionIcons["play"]).Style(s.Width(32), s.Height(32), s.Padding(5))
					executeButton.Disabled(app.busy || app.activeQueryRunning() || app.exporting || app.dialogOpen)
					executeButton.OnClick(func() {
						app.executeSQL()
						app.refreshUI()
					})
					runCurrentButton := ui.Button(app.localized("当前语句")).Tooltip(app.localized("执行光标所在的单条 SQL 语句")).Style(s.Height(32), s.Padding(4, 10))
					runCurrentButton.Disabled(app.busy || app.activeQueryRunning() || app.exporting || app.dialogOpen || app.activeQuery.query.Buffer.Len() == 0)
					runCurrentButton.OnClick(func() {
						app.executeStatementAtCursor()
						app.refreshUI()
					})
					explainButton := ui.Button(app.localized("执行计划")).Tooltip(app.localized("查看选中 SQL 或光标所在语句的 EXPLAIN 执行计划")).Style(s.Height(32), s.Padding(4, 10))
					explainButton.Disabled(app.busy || app.activeQueryRunning() || app.exporting || app.dialogOpen || app.activeQuery.query.Buffer.Len() == 0)
					explainButton.OnClick(func() {
						app.explainActiveSQL()
						app.refreshUI()
					})
				}
				if isSavedQueryConnectionID(app.activeQuery.queryConnectionID) {
					saveQuery := iconButton(app.localized("保存到查询"), actionIcons["save"]).Style(s.Width(32), s.Height(32), s.Padding(5))
					saveQuery.Disabled(app.busy || app.exporting || app.dialogOpen || app.savedQuerySaving || app.activeQuery.query.Buffer.Len() == 0)
					saveQuery.OnClick(func() {
						app.saveActiveSQLQuery()
						app.refreshUI()
					})
				}
			}
			formatButton := iconButton(app.localized("格式化 SQL"), actionIcons["format"]).Style(s.Width(32), s.Height(32), s.Padding(5))
			formatButton.Disabled(app.busy || app.exporting || app.dialogOpen || app.aiDraftPending)
			formatButton.OnClick(func() {
				app.formatSQL()
				app.refreshUI()
			})
			ui.Box().Style(s.Grow(1))
			if app.store != nil {
				if len(app.sqlNamespaces) > 0 {
					namespacePlaceholder := app.localized("选择数据库 / Schema…")
					namespaceChoice := app.activeQuery.queryNamespace
					if namespaceChoice == "" {
						namespaceChoice = app.sqlNamespaceChoice
					}
					if namespaceChoice == "" {
						namespaceChoice = app.sqlNamespace
					}
					namespaceOptions := app.sqlNamespaces
					if namespaceChoice == "" {
						namespaceChoice = namespacePlaceholder
						namespaceOptions = append([]string{namespacePlaceholder}, namespaceOptions...)
					}
					namespaceSig := ui.NewSignal(namespaceChoice)
					namespace := ui.Select(namespaceSig, namespaceOptions).Label(app.localized("数据库 / Schema")).Style(s.Width(220))
					if app.openedDriver == connection.DriverPostgreSQL {
						namespace.Tooltip(app.localized("未限定表名、函数和类型会按此 schema 的 search_path 解析。选择共享 schema 前请确认其创建者可信。"))
					}
					namespace.Disabled(app.busy || app.exporting || app.dialogOpen || namespaceSelectorDisabled(app.sqlNamespace, app.sqlNamespaces))
					namespace.OnChange(func() {
						chosen := namespaceSig.Peek()
						if chosen != namespacePlaceholder {
							app.switchSQLNamespace(chosen)
							app.refreshUI()
						}
					})
				} else {
					ui.Text(app.localized("数据库 / Schema：") + app.sqlNamespace).Style(s.TextColor(s.Palette.TextMuted))
				}
			}
		})
		app.splitVertical(&app.queryEditorHeight, func() {
			app.bindSQLCompletions(app.activeQuery)
			app.applyEditorFont(app.activeQuery.query)
			editor.View(app.activeQuery.query).Label(app.localized("SQL 查询编辑器")).Style(s.Grow(1), s.Width(s.Fill))
		}, func() {
			app.splitVertical(&app.resultHeight, func() {
				app.resultTable()
			}, func() {
				ui.Column().Style(s.Padding(10, 12)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						ui.Text(app.localized("消息")).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(2)
						if app.errorSummary == app.status && app.errorDetails != "" {
							label := "显示技术详情"
							icon := actionIcons["chevronDown"]
							if app.showErrorDetails {
								label = "隐藏技术详情"
								icon = actionIcons["chevronUp"]
							}
							details := iconButton(app.localized(label), icon).Style(s.Width(30), s.Height(30), s.Padding(4)).Selected(app.showErrorDetails)
							details.OnClick(func() {
								app.showErrorDetails = !app.showErrorDetails
								app.refreshUI()
							})
						}
					})
					ui.Text(app.localized(app.status)).Style(s.TextColor(s.Palette.TextMuted))
					if app.errorSummary == app.status && app.errorDetails != "" {
						if app.showErrorDetails {
							ui.Text(app.errorDetails).Style(s.TextColor(s.Palette.TextMuted))
						}
					}
				})
			}).Style(s.Grow(1), s.MinHeight(0))
		}).Style(s.Grow(1), s.MinHeight(0))
	})
}
