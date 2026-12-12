package app

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/connection"
	"github.com/magalab/dbl/internal/databaseicons"
	"github.com/magalab/dbl/internal/preferences"
	"github.com/magalab/dbl/internal/sqlite"
	"github.com/magalab/dbl/internal/sqlstream"
)

func (app *workbench) connectionWelcome() {
	c := ui.Current()
	theme := c.Theme()
	width := c.Size().Get().Width
	connected := len(app.liveConnections)
	drivers := make(map[string]struct{})
	for _, profile := range app.connectionProfiles {
		drivers[profile.Driver] = struct{}{}
	}
	profiles := app.connectionProfiles
	if len(profiles) > 5 {
		profiles = profiles[:5]
	}
	history := app.welcomeHistory()

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center)).Children(func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(1380), s.MaxWidth(s.Percent(96)), s.Padding(24), s.Gap(18)).Children(func() {
				app.welcomeConnectionFeedback()
				ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					app.welcomeStat(app.localized("连接总数"), fmt.Sprint(len(app.connectionProfiles)), actionIcons["network"])
					app.welcomeStat(app.localized("已连接"), fmt.Sprint(connected), actionIcons["plug"])
					app.welcomeStat(app.localized("数据库类型"), fmt.Sprint(len(drivers)), actionIcons["database"])
				})
				quickStart := func() {
					ui.Column().Style(s.Grow(5), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(theme.Radius)).Children(func() {
						ui.Text(app.localized("快速开始")).Style(s.Width(s.Fill), s.Padding(14, 18), s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(2)
						if len(profiles) == 0 && len(app.recentSQLitePaths) == 0 {
							ui.Text(app.localized("没有已保存连接。新建连接或打开一个 SQLite 文件开始使用。 ")).Style(s.Padding(14, 18), s.TextColor(s.Palette.TextMuted))
						}
						for _, profile := range profiles {
							profile := profile
							icon, _, hasIcon := databaseicons.Icon(profile.Driver)
							button := ui.Button("").Label(app.localized("打开连接")+" "+profile.Name).Style(s.Width(s.Fill), s.Padding(12, 18), s.Background(s.Palette.Surface), s.BorderWidth(0))
							button.Children(func() {
								ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
									if hasIcon {
										ui.Icon(icon).Style(s.Width(22), s.Height(22))
									}
									ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
										name := profile.Name
										if name == "" {
											name = welcomeDriverLabel(profile.Driver)
										}
										ui.Text(name).Style(s.FontWeight(s.Bold), s.SingleLine(true))
										ui.Text(app.connectionWelcomeProfileDetail(profile)).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
									})
									if app.profileHasLiveConnection(profile) {
										ui.Text("●").Style(s.TextColor(s.Palette.Success))
									} else {
										ui.Icon(actionIcons["open"]).Style(s.Width(16), s.Height(16))
									}
								})
							})
							button.Disabled(app.busy || app.exporting || app.dialogOpen)
							button.OnClick(func() {
								defer app.refreshUI()
								app.openSavedProfile(profile)
							})
						}
						if len(profiles) == 0 {
							for _, path := range app.recentSQLitePaths {
								path := path
								name := filepath.Base(path)
								button := ui.Button(name).Style(s.Width(s.Fill), s.Padding(12, 18), s.Background(s.Palette.Surface), s.BorderWidth(0))
								button.Disabled(app.busy || app.exporting || app.dialogOpen)
								button.OnClick(func() {
									defer app.refreshUI()
									app.path = path
									app.openSQLite(sqlite.ReadWriteExisting)
								})
							}
						}
					})
				}
				commonActions := func() {
					ui.Column().Style(s.Grow(3), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(theme.Radius), s.Padding(16), s.Gap(8)).Children(func() {
						ui.Text(app.localized("常用操作")).Style(s.FontWeight(s.Bold), s.Padding(0, 2, 8, 2)).Role(ui.RoleHeading).Level(2)
						app.welcomeAction(app.localized("新建连接…"), actionIcons["add"], app.busy || app.exporting || app.dialogOpen, app.beginNewConnection)
						app.welcomeAction(app.localized("新建查询"), actionIcons["query"], app.busy || app.exporting || app.dialogOpen, app.openWelcomeQuery)
						app.welcomeAction(app.localized("查询历史"), actionIcons["history"], app.busy || app.exporting || app.dialogOpen, app.openWelcomeHistory)
						app.welcomeAction(app.localized("打开 SQLite 文件…"), actionIcons["folder"], app.busy || app.exporting || app.dialogOpen, app.chooseSQLiteFile)
						ui.Row().Style(s.Width(s.Fill), s.Padding(10, 12), s.Gap(8), s.Background(s.Palette.Background), s.Radius(theme.Radius)).Children(func() {
							ui.Icon(actionIcons["search"]).Style(s.Width(16), s.Height(16))
							ui.Text(app.localized("也可以从左侧展开连接，或右键对象查看操作。")).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
						})
					})
				}
				if width >= 900 {
					ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Stretch)).Children(func() {
						quickStart()
						commonActions()
					})
				} else {
					ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
						quickStart()
						commonActions()
					})
				}
				app.welcomeHistoryPanel(history)
				ui.Row().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12), s.Align(s.Center), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(theme.Radius)).Children(func() {
					ui.Icon(actionIcons["sparkle"]).Style(s.Width(22), s.Height(22))
					ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
						ui.Text(app.localized("AI 助手")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(2)
						ui.Text(app.localized("根据当前数据库上下文生成 SQL 草稿；发送和执行前都需要你确认。 ")).Style(s.TextColor(s.Palette.TextMuted))
					})
					openAI := ui.Button(app.localized("打开 AI 助手")).Label(app.localized("打开 AI 助手"))
					openAI.Disabled(app.busy || app.exporting || app.dialogOpen)
					openAI.OnClick(func() {
						defer app.refreshUI()
						app.showAI = true
					})
				})
			})
		})
	})
}

func (app *workbench) welcomeConnectionFeedback() {
	c := ui.Current()
	if app.welcomeConnectionProfileID == "" {
		return
	}
	theme := c.Theme()
	if app.welcomeConnectionPending {
		ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.Gap(12), s.Align(s.Center), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Accent), s.Radius(theme.Radius)).Children(func() {
			ui.Spinner().Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Accent)).Label(app.localized("正在连接数据库"))
			ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
				ui.Text(app.localized("正在连接：") + app.welcomeConnectionProfileName).Style(s.FontWeight(s.Bold))
				ui.Text(app.localized("连接失败时会在这里显示原因。 ")).Style(s.TextColor(s.Palette.TextMuted))
			})
		})
		return
	}
	if app.errorSummary != app.status || app.errorSummary == "" {
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Background(theme.Surface.Mix(theme.Danger, 0.06)), s.BorderWidth(1), s.BorderColor(theme.Border.Mix(theme.Danger, 0.45)), s.Radius(theme.Radius)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Icon(actionIcons["warning"]).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Danger))
			ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
				ui.Text(app.localized("连接失败：")+app.welcomeConnectionProfileName).Style(s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger))
				ui.Text(app.localized(app.errorSummary)).Style(s.Width(s.Fill))
			})
			retry := iconButton(app.localized("重试连接"), actionIcons["refresh"]).Style(
				s.Width(32), s.Height(32), s.BorderWidth(0), s.TextColor(s.Palette.Accent),
				s.Background(theme.Surface.Mix(theme.Accent, 0.12)),
				s.Hover(s.Background(theme.Surface.Mix(theme.Accent, 0.22))),
			).Disabled(app.busy || app.exporting || app.dialogOpen)
			retry.OnClick(func() {
				app.retryWelcomeConnection()
				app.refreshUI()
			})
			close := iconButton(app.localized("关闭提示"), actionIcons["close"]).Style(s.Width(32), s.Height(32), s.BorderWidth(0))
			close.OnClick(func() {
				defer app.refreshUI()
				app.dismissWelcomeConnectionFeedback()
			})
		})
		if app.errorDetails != "" {
			ui.Text(app.errorDetails).Style(s.Width(s.Fill), s.TextColor(s.Palette.TextMuted)).Selectable()
		}
	})
}

func (app *workbench) welcomeStat(label, value string, icon *ui.SVG) {
	c := ui.Current()
	theme := c.Theme()
	ui.Column().Style(s.Grow(1), s.Padding(16, 18), s.Gap(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(theme.Radius)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(s.Width(16), s.Height(16))
			}
			ui.Text(label).Style(s.TextColor(s.Palette.TextMuted))
		})
		ui.Text(value).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(1)
	})
}

func (app *workbench) welcomeAction(label string, icon *ui.SVG, disabled bool, action func()) {
	button := ui.Button("").Label(label).Style(s.Width(s.Fill), s.Padding(10, 12), s.Background(s.Palette.Surface), s.BorderWidth(0))
	button.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Icon(icon).Style(s.Width(18), s.Height(18))
			ui.Text(label).Style(s.SingleLine(true))
		})
	})
	button.Disabled(disabled)
	button.OnClick(func() {
		defer app.refreshUI()
		action()
	})
}

func (app *workbench) connectionWelcomeProfileDetail(profile preferences.ConnectionProfile) string {
	driver := welcomeDriverLabel(profile.Driver)
	detail := []string{driver, app.localized(environmentLabel(profile.Environment))}
	if profile.Driver == preferences.DriverSQLite {
		if profile.Path != "" {
			detail = append(detail, filepath.Base(profile.Path))
		}
	} else {
		endpoint := profile.Host
		if endpoint != "" && profile.Port > 0 {
			endpoint = fmt.Sprintf("%s:%d", endpoint, profile.Port)
		}
		if endpoint != "" {
			detail = append(detail, endpoint)
		}
		if profile.Database != "" {
			detail = append(detail, profile.Database)
		}
	}
	if profile.Driver == preferences.DriverRedis {
		detail = append(detail, app.redisDatabaseLabelForProfile(profile, profile.RedisDB))
	}
	return strings.Join(detail, " · ")
}

func welcomeDriverLabel(driver string) string {
	if label, ok := map[string]string{
		preferences.DriverSQLite:     "SQLite",
		preferences.DriverPostgreSQL: "PostgreSQL",
		preferences.DriverMySQL:      "MySQL",
		preferences.DriverRedis:      "Redis",
		preferences.DriverMongoDB:    "MongoDB",
		preferences.DriverEtcd:       "etcd",
	}[driver]; ok {
		return label
	}
	return driver
}

func (app *workbench) profileHasLiveConnection(profile preferences.ConnectionProfile) bool {
	_, ok := app.liveConnections[app.profileLiveSessionID(profile)]
	return ok
}

func (app *workbench) welcomeHistory() []queryRecord {
	var history []queryRecord
	for _, workspace := range app.workspaces {
		if workspace == nil || workspace.dataView || workspace.schemaView || workspace.connectionView {
			continue
		}
		history = append(history, workspace.history...)
	}
	sort.SliceStable(history, func(i, j int) bool {
		return history[i].Started.After(history[j].Started)
	})
	if len(history) > 5 {
		history = history[:5]
	}
	return history
}

func (app *workbench) welcomeHistoryPanel(history []queryRecord) {
	c := ui.Current()
	theme := c.Theme()
	ui.Column().Style(s.Width(s.Fill), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(theme.Radius)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(12, 16), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Icon(actionIcons["history"]).Style(s.Width(18), s.Height(18))
			ui.Text(app.localized("历史查询")).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(2)
			if len(history) > 0 {
				more := ui.Button(app.localized("查看全部"))
				more.OnClick(func() {
					defer app.refreshUI()
					app.openWelcomeHistory()
				})
			}
		})
		if len(history) == 0 {
			ui.Text(app.localized("还没有查询记录。 ")).Style(s.Padding(18, 16), s.TextColor(s.Palette.TextMuted))
			return
		}
		for _, record := range history {
			record := record
			button := ui.Button("").Label(shortSQL(record.SQL)).Style(s.Width(s.Fill), s.Padding(10, 16), s.Background(s.Palette.Surface), s.BorderWidth(0))
			button.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
					ui.Icon(actionIcons["query"]).Style(s.Width(16), s.Height(16))
					ui.Text(shortSQL(record.SQL)).Style(s.Grow(1), s.SingleLine(true))
					ui.Text(record.Started.Format("2006-01-02 15:04")).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				})
			})
			button.OnClick(func() {
				defer app.refreshUI()
				app.openWelcomeHistorySQL(record.SQL)
			})
		}
	})
}

func (app *workbench) openWelcomeQuery() {
	if app.busy || app.exporting || app.dialogOpen {
		return
	}
	app.addWorkspace()
}

func (app *workbench) openWelcomeHistory() {
	if app.busy || app.exporting || app.dialogOpen {
		return
	}
	if !app.queryWorkspaceRequested {
		app.queryWorkspaceRequested = true
		app.activeWorkspace = 0
		app.activeQuery = app.workspaces[0]
	}
	if app.activeQuery != nil {
		app.activeQuery.implicitQuery = false
		app.activeQuery.showHistory = true
	}
}

func (app *workbench) openWelcomeHistorySQL(statement string) {
	if app.busy || app.exporting || app.dialogOpen || len(app.workspaces) == 0 {
		return
	}
	workspace := app.workspaces[0]
	app.cancelResultCountForWorkspace(workspace)
	app.queryWorkspaceRequested = true
	workspace.implicitQuery = false
	app.activeWorkspace = 0
	app.activeQuery = workspace
	workspace.connectionView, workspace.dataView, workspace.schemaView = false, false, false
	workspace.queryConnectionID, workspace.resultConnectionID, workspace.resultPath = "", "", ""
	workspace.resultSQL, workspace.columns = "", nil
	workspace.resultWindow = sqlstream.Window{MaxRows: maxDisplayedRows, MaxBytes: maxRetainedResultBytes}
	workspace.resultTotal = 0
	workspace.resultTotalKnown = false
	workspace.resultTotalCounted = false
	workspace.resultCountCancelled = false
	workspace.activeHistoryID = 0
	workspace.streamStopped = false
	workspace.showHistory = false
	workspace.query.Buffer.Set(statement)
	app.resetResultOrder()
	app.status = app.localized("已将历史 SQL 放入查询工作区。")
}

func (app *workbench) sqlConnectionOverview() {
	c := ui.Current()
	theme := c.Theme()
	driver := string(app.openedDriver)
	profile := app.openedSQLProfile
	live := app.liveConnections[app.openedConnectionID]
	name := profile.Name
	if name == "" {
		name = live.profile.Name
	}
	if app.openedPath != "" && (name == "" || name == app.openedPath) {
		name = filepath.Base(app.openedPath)
	}
	if name == "" {
		name = app.openedLabel
	}
	if name == "" {
		name = welcomeDriverLabel(driver)
	}
	database := profile.Database
	if database == "" {
		database = live.tree.database
	}
	access := "读写"
	if app.openedReadOnly {
		access = "只读"
	}
	fields := []overviewField{
		{"数据库版本", live.sqlVersion, "info"},
		{"主机 / Endpoint", profileEndpoint(profile), "plug"},
		{"SQLite 文件路径", app.openedPath, "folder"},
		{"文件大小", live.sqliteFileSize, "memory"},
		{"数据库", database, "database"},
		{"访问模式", app.localized(access), "shield"},
	}
	if app.openedDriver == connection.DriverPostgreSQL && app.sqlNamespace != "" {
		fields = append(fields, overviewField{"当前 Schema", app.sqlNamespace, "schema"})
	} else if app.openedDriver == connection.DriverMySQL && app.sqlNamespace != "" {
		fields = append(fields, overviewField{"当前数据库", app.sqlNamespace, "database"})
	}
	if app.openedEnvironment != "" {
		fields = append(fields, overviewField{"环境", app.localized(environmentLabel(app.openedEnvironment)), "tag"})
	}

	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(24)).Children(func() {
			ui.Column().Style(s.Width(680), s.MaxWidth(s.Percent(100)), s.Gap(14)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
					if icon, color, ok := databaseicons.Icon(driver); ok {
						ui.Icon(icon).Style(s.Width(24), s.Height(24), s.TextColor(color)).Tooltip(welcomeDriverLabel(driver))
					}
					ui.Text(name).Style(s.Grow(1), s.MinWidth(0), s.FontSize(theme.FontSize+6), s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(1)
					ui.Text(app.localized("已连接")).Style(s.TextColor(s.Palette.Success))
				})
				ui.Column().Style(s.Width(s.Fill), s.Padding(12, 16), s.Gap(10), s.Background(s.Palette.
					Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
					Border), s.Radius(theme.Radius)).Children(func() {
					for _, field := range fields {
						app.connectionOverviewField(field)
					}
				})
				app.sqlSchemaOverview()
				ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
					ui.Spacer()
					newQuery := iconPrimaryButton(app.localized("新建查询工作区"), actionIcons["query"]).Style(s.Width(32), s.Height(32), s.Padding(6))
					newQuery.Disabled(app.busy || app.exporting || app.dialogOpen)
					newQuery.OnClick(func() {
						defer app.refreshUI()
						app.addWorkspace()
					})
				})
			})
		})
	})
}

func (app *workbench) sqlSchemaOverview() {
	type objectCounts struct{ tables, views int }
	counts := make(map[string]objectCounts)
	for _, object := range app.objects {
		count := counts[object.Schema]
		switch object.Type {
		case "table":
			count.tables++
		case "view", "materialized view":
			count.views++
		default:
			continue
		}
		counts[object.Schema] = count
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			label := "Schema 列表"
			if app.openedDriver == connection.DriverMySQL {
				label = "数据库列表"
			}
			ui.Text(app.localized(label)).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(2)
			if count := len(app.sqlNamespaces); count > 0 {
				ui.Text(fmt.Sprint(count)).Style(s.TextColor(s.Palette.TextMuted))
			}
		})
		if len(app.sqlNamespaces) == 0 {
			ui.Text(app.localized("暂无 Schema 信息")).Style(s.TextColor(s.Palette.TextMuted))
			return
		}
		const rowHeight = 30
		ui.List(app.sqlNamespaces, func(ns string) string { return ns }, func(namespace string, _ ui.ListRow) {
			iconName := "schema"
			if app.openedDriver == connection.DriverMySQL {
				iconName = "database"
			}
			details := ""
			if count, ok := counts[namespace]; ok {
				details = fmt.Sprintf(app.localized("已加载：%d 表 · %d 视图"), count.tables, count.views)
			}
			button := app.overviewListButton(namespace, app.localized("切换到此数据库 / Schema"), iconName, namespace == app.sqlNamespace, details)
			button.Style(s.Height(rowHeight), s.Padding(0, 6)).Disabled(app.busy || app.exporting || app.dialogOpen)
			button.OnClick(func() {
				if app.openedDriver == connection.DriverPostgreSQL || app.openedDriver == connection.DriverMySQL {
					app.switchSQLNamespace(namespace)
					app.refreshUI()
				}
			})
		}).Style(s.Width(s.Fill), s.Height(float32(min(len(app.sqlNamespaces), 6)*rowHeight)))
	})
}

func (app *workbench) sqlNamespaceOverview(namespace string) {
	c := ui.Current()
	theme := c.Theme()
	objects := make([]connection.Object, 0)
	tables, views := 0, 0
	for _, object := range app.objects {
		if object.Schema != namespace || !isSQLTableOrView(object.Type) {
			continue
		}
		objects = append(objects, object)
		if object.Type == "table" {
			tables++
		} else {
			views++
		}
	}
	kind := "Schema 概览"
	iconName := "schema"
	access := "读写"
	if app.openedReadOnly {
		access = "只读"
	}
	if app.openedDriver == connection.DriverMySQL {
		kind = "数据库概览"
		iconName = "database"
	}
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(24)).Children(func() {
			ui.Column().Style(s.Width(760), s.MaxWidth(s.Percent(100)), s.Gap(14)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
					if icon := treeItemIcons[iconName]; icon != nil {
						ui.Icon(icon).Style(s.Width(24), s.Height(24), s.NoShrink(true), s.TextColor(treeItemIconColors[iconName]))
					}
					ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
						ui.Text(namespace).Style(s.FontSize(theme.FontSize+6), s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(1)
						ui.Text(app.localized(kind)+" · "+app.openedLabel).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					})
					ui.Textf(app.localized("已加载：%d 表 · %d 视图"), tables, views).Style(s.TextColor(s.Palette.TextMuted))
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					for _, field := range []overviewField{
						{"主机 / Endpoint", profileEndpoint(app.openedSQLProfile), "plug"},
						{"访问模式", app.localized(access), "shield"},
					} {
						ui.Column().Style(s.Grow(1), s.Padding(12, 16), s.Gap(8), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(theme.Radius)).Children(func() {
							app.connectionOverviewField(field)
						})
					}
				})
				ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(12, 16), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(theme.Radius)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Text(app.localized("表和视图")).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(2)
						ui.Text(fmt.Sprint(len(objects))).Style(s.TextColor(s.Palette.TextMuted))
					})
					if len(objects) == 0 {
						ui.Text(app.localized("此数据库或 Schema 暂无已加载的表和视图。")).Style(s.TextColor(s.Palette.TextMuted))
						return
					}
					for _, object := range objects {
						object := object
						typeLabel := "表"
						if object.Type != "table" {
							typeLabel = "视图"
						}
						button := app.overviewListButton(object.Name, app.localized("查看数据"), sqlObjectIcon(object.Type), false, app.localized(typeLabel))
						button.Disabled(app.busy || app.exporting || app.dialogOpen)
						button.OnClick(func() {
							defer app.refreshUI()
							app.browseObjectData(object)
						})
					}
				})
			})
		})
	})
}

func (app *workbench) mongoConnectionOverview() {
	c := ui.Current()
	id := app.openedConnectionID
	live := app.liveConnections[id]
	app.readMongoOverview(id, live)
	theme := c.Theme()
	name := live.profile.Name
	if name == "" {
		name = "MongoDB"
	}
	topology, version := app.localized("不可读取"), live.mongoOverview.Version
	switch live.mongoOverview.Topology {
	case "sharded":
		topology = app.localized("分片集群")
	case "replica":
		topology = app.localized("副本集")
	case "standalone":
		topology = app.localized("单节点")
	}
	if version == "" {
		version = app.localized("不可读取")
	}
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Width(680), s.MaxWidth(s.Percent(100)), s.Gap(12)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
					if icon, color, ok := databaseicons.Icon("mongodb"); ok {
						ui.Icon(icon).Style(s.Width(24), s.Height(24), s.TextColor(color))
					}
					ui.Text(name).Style(s.Grow(1), s.MinWidth(0), s.FontSize(theme.FontSize+6), s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(1)
					ui.Text(app.localized("已连接")).Style(s.TextColor(s.Palette.Success))
				})
				for _, field := range []overviewField{
					{"主机 / Endpoint", profileEndpoint(live.profile), "plug"},
					{"数据库版本", version, "info"},
					{"部署类型", topology, "network"},
				} {
					app.connectionOverviewField(field)
				}
				ui.Text(app.localized("选择数据库和集合。文档结果按需加载。")).Style(s.TextColor(s.Palette.TextMuted))
				if app.mongoSelectedDB != "" {
					ui.Textf(app.localized("%s · %d 个可见集合"), app.mongoSelectedDB, len(app.mongoCollections)).Style(s.FontWeight(s.Bold))
				}
				if len(app.mongoDatabases) > 0 {
					ui.Text(app.localized("可见数据库")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(2)
					for _, database := range app.mongoDatabases {
						db := database
						button := app.overviewListButton(db, app.localized("切换到此数据库"), "database", db == app.mongoSelectedDB, "")
						button.Disabled(app.busy || app.exporting || app.dialogOpen)
						button.OnClick(func() {
							if db != app.mongoSelectedDB {
								app.selectMongoDatabase(db)
								app.refreshUI()
							}
						})
					}
				}
			})
		})
	})
}

func (app *workbench) mongoDatabaseOverview() {
	c := ui.Current()
	theme := c.Theme()
	name := app.mongoSelectedDB
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(24)).Children(func() {
			ui.Column().Style(s.Width(680), s.MaxWidth(s.Percent(100)), s.Gap(12)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Icon(treeItemIcons["database"]).Style(s.Width(24), s.Height(24), s.TextColor(treeItemIconColors["database"]))
					ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
						ui.Text(name).Style(s.FontSize(theme.FontSize+6), s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(1)
						ui.Text(app.openedLabel).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					})
					ui.Textf(app.localized("%d 个可见集合"), len(app.mongoCollections)).Style(s.TextColor(s.Palette.TextMuted))
				})
				ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(12, 16), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(theme.Radius)).Children(func() {
					ui.Text(app.localized("集合列表")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(2)
					if len(app.mongoCollections) == 0 {
						ui.Text(app.localized("此数据库没有可见集合。")).Style(s.TextColor(s.Palette.TextMuted))
						return
					}
					for _, collection := range app.mongoCollections {
						button := app.overviewListButton(collection, app.localized("浏览集合"), "table", false, "")
						button.Disabled(app.busy || app.exporting || app.dialogOpen)
						button.OnClick(func() {
							defer app.refreshUI()
							app.selectMongoCollection(collection)
						})
					}
				})
			})
		})
	})
}

func (app *workbench) overviewListButton(label, tooltip, iconName string, selected bool, details string) ui.Element {
	bg := s.Transparent
	if selected {
		bg = s.Palette.SurfaceHover
	}
	button := ui.Button("").Label(label).Style(
		s.Width(s.Fill), s.Height(34), s.Padding(6, 8), s.Background(bg), s.BorderWidth(0),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Tooltip(tooltip)
	button.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			if icon := treeItemIcons[iconName]; icon != nil {
				ui.Icon(icon).Style(s.Width(16), s.Height(16), s.NoShrink(true), s.TextColor(treeItemIconColors[iconName]))
			}
			text := ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(s.Palette.Text))
			if selected {
				text.Style(s.FontWeight(s.Bold))
			}
			if details != "" {
				ui.Text(details).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			}
			if selected {
				ui.Icon(actionIcons["check"]).Style(s.Width(16), s.Height(16), s.NoShrink(true), s.TextColor(s.Palette.Accent))
			}
		})
	})
	return button
}

type overviewField struct{ label, value, icon string }

func (app *workbench) connectionOverviewField(field overviewField) {
	if field.value == "" {
		return
	}
	label := app.localized(field.label)
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Role(ui.RoleGroup).Label(label)
	row.Children(func() {
		ui.Icon(actionIcons[field.icon]).Style(s.Width(18), s.Height(18), s.NoShrink(true), s.TextColor(s.Palette.TextMuted)).Tooltip(label)
		ui.Text(field.value).Style(s.Grow(1), s.MinWidth(0)).Selectable()
		app.copyFieldButton(row, label, field.value, writeClipboardText)
	})
}
