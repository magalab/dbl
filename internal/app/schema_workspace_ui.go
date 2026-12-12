package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/connection"
	"github.com/magalab/dbl/internal/safeerror"
)

func (app *workbench) openTableStructureEditor(object connection.Object) {
	if app.store == nil || app.busy || app.exporting || app.dialogOpen || object.Type != "table" {
		return
	}
	if app.queryWorkspaceRequested && app.workspaceCount() >= maxWorkspaces {
		return
	}
	var workspace *queryWorkspace
	if !app.queryWorkspaceRequested {
		app.queryWorkspaceRequested = true
		workspace = app.workspaces[app.activeWorkspace]
		workspace.implicitQuery = false
	} else {
		workspace = newQueryWorkspace(app.nextWorkspaceID)
		app.nextWorkspaceID++
		app.workspaces = append(app.workspaces, workspace)
		app.activateWorkspace(len(app.workspaces) - 1)
	}
	workspace.title = "结构 · " + object.Name
	app.selectedObject, app.selectedType, app.selectedSQL = object.Name, object.Type, object.SQL
	workspace.schemaView = true
	workspace.schemaCreateTable = false
	workspace.schemaObject = object
	workspace.schemaConnectionID = app.openedConnectionID
	workspace.schemaLoading = false
	workspace.schemaLoaded = false
	workspace.schemaLoadError = ""
	workspace.schemaError = ""
	app.errorSummary, app.errorDetails, app.showErrorDetails = "", "", false
	workspace.schemaBaseline = nil
	workspace.schemaColumns = nil
	workspace.schemaPreviewTab = false
	workspace.schemaApplyPending = false
	workspace.schemaCloseAfterApply = false
	workspace.columns = nil
	workspace.resultSQL = ""
	if app.activeQuery == workspace {
		app.loadSchemaWorkspaceColumns(workspace)
	}
}

func (app *workbench) openNewTableStructureEditor(schema string) {
	if app.store == nil || app.busy || app.exporting || app.dialogOpen || app.openedReadOnly {
		return
	}
	if app.queryWorkspaceRequested && app.workspaceCount() >= maxWorkspaces {
		return
	}
	var workspace *queryWorkspace
	if !app.queryWorkspaceRequested {
		app.queryWorkspaceRequested = true
		workspace = app.workspaces[app.activeWorkspace]
		workspace.implicitQuery = false
	} else {
		workspace = newQueryWorkspace(app.nextWorkspaceID)
		app.nextWorkspaceID++
		app.workspaces = append(app.workspaces, workspace)
		app.activateWorkspace(len(app.workspaces) - 1)
	}
	name := "new_table"
	workspace.title = "新建表 · " + name
	workspace.schemaView = true
	workspace.schemaCreateTable = true
	workspace.schemaObject = connection.Object{Schema: schema, Name: name, Type: "table"}
	workspace.schemaConnectionID = app.openedConnectionID
	workspace.schemaLoading = false
	workspace.schemaLoaded = true
	workspace.schemaLoadError = ""
	workspace.schemaError = ""
	workspace.schemaBaseline = nil
	keyType := "BIGINT"
	if app.openedDriver == connection.DriverSQLite {
		keyType = "INTEGER"
	}
	workspace.schemaColumns = []schemaColumnDraft{
		{Name: "id", Type: keyType, PrimaryKey: true, AutoIncrement: true, IsNew: true},
		{Name: "name", Type: "TEXT", IsNew: true},
	}
	workspace.schemaPreviewTab = false
	workspace.schemaApplyPending = false
	workspace.schemaCloseAfterApply = false
	workspace.columns = nil
	workspace.resultSQL = ""
	app.errorSummary, app.errorDetails, app.showErrorDetails = "", "", false
}

func (app *workbench) loadSchemaWorkspaceColumns(workspace *queryWorkspace) {
	if workspace == nil || !workspace.schemaView || workspace.schemaLoading || workspace.schemaLoaded || app.store == nil || workspace.schemaConnectionID != app.openedConnectionID {
		return
	}
	store, connectionID, object := app.store, app.openedConnectionID, workspace.schemaObject
	workspace.schemaLoading = true
	workspace.schemaLoadError = ""
	go func() {
		ctx, cancel := app.withTaskTimeout(10 * time.Second)
		defer cancel()
		columns, err := store.Columns(ctx, object.Schema, object.Name)
		app.updateUI(func() {
			workspace.schemaLoading = false
			if app.store != store || app.openedConnectionID != connectionID || workspace.schemaConnectionID != connectionID {
				return
			}
			if err != nil {
				workspace.schemaLoadError = safeerror.Display(err)
				return
			}
			workspace.schemaBaseline = append([]connection.Column(nil), columns...)
			workspace.schemaLoaded = true
			workspace.schemaColumns = make([]schemaColumnDraft, 0, len(columns))
			for _, column := range columns {
				defaultValue := ""
				defaultSet := column.Default != nil
				if defaultSet {
					defaultValue = fmt.Sprint(column.Default)
				}
				workspace.schemaColumns = append(workspace.schemaColumns, schemaColumnDraft{
					OriginalName: column.Name,
					Name:         column.Name,
					Type:         column.Type,
					NotNull:      column.NotNull,
					Default:      defaultValue,
					DefaultSet:   defaultSet,
					PrimaryKey:   column.PrimaryKey,
					Hidden:       column.Hidden != 0,
				})
			}
			workspace.schemaLoadError = ""
			app.status = app.localized("表结构已载入，可在字段页编辑并预览 SQL。")
		})
	}()
}

func (app *workbench) schemaWorkspace(workspace *queryWorkspace) {
	object := workspace.schemaObject
	ui.Row().Style(s.Width(s.Fill), s.Padding(10, 14), s.Gap(10), s.Align(s.Center)).Children(func() {
		if icon := treeItemIcons["table"]; icon != nil {
			ui.Icon(icon).Style(s.Width(18), s.Height(18))
		}
		heading := "表结构"
		if workspace.schemaCreateTable {
			heading = "新建表"
		}
		ui.Text(app.localized(heading)).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(1)
		breadcrumb := app.schemaConnectionLabel(workspace) + " / " + object.Name
		if object.Schema != "" {
			breadcrumb = app.schemaConnectionLabel(workspace) + " / " + object.Schema
			if !workspace.schemaCreateTable {
				breadcrumb += " / " + object.Name
			}
		}
		if workspace.schemaCreateTable {
			ui.Text(breadcrumb).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			app.textInput(&workspace.schemaObject.Name).Placeholder(app.localized("表名")).Label(app.localized("表名")).Style(s.Width(220))
		} else {
			ui.Text(breadcrumb).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		}
		ui.Spacer()
		if !workspace.schemaCreateTable {
			refresh := ui.Button(app.localized("刷新结构"))
			refresh.Disabled(app.busy || app.exporting || app.dialogOpen || workspace.schemaConnectionID != app.openedConnectionID)
			refresh.OnClick(func() {
				defer app.refreshUI()
				if schemaWorkspaceDirty(workspace) {
					app.confirmReloadSchemaWorkspace(workspace)
				} else {
					app.reloadSchemaWorkspace(workspace)
				}
			})
		}
	})
	ui.Row().Style(s.Width(s.Fill), s.Padding(4, 12), s.Gap(8)).Children(func() {
		fields := ui.Button(app.localized("字段"))
		fields.Selected(!workspace.schemaPreviewTab)
		fields.OnClick(func() {
			defer app.refreshUI()
			workspace.schemaPreviewTab = false
		})
		ddl := ui.Button(app.localized("SQL 预览"))
		ddl.Selected(workspace.schemaPreviewTab)
		ddl.OnClick(func() {
			defer app.refreshUI()
			workspace.schemaPreviewTab = true
		})
		ui.Spacer()
		if !workspace.schemaPreviewTab {
			add := ui.PrimaryButton(app.localized("新增字段"))
			add.Disabled(app.busy || app.dialogOpen || app.exporting || workspace.schemaLoading || workspace.schemaConnectionID != app.openedConnectionID || app.openedReadOnly)
			add.OnClick(func() {
				defer app.refreshUI()
				app.addSchemaColumn(workspace)
			})
		}
		apply := ui.PrimaryButton(app.localized("应用结构变更"))
		apply.Disabled(app.busy || app.dialogOpen || app.exporting || app.openedReadOnly || workspace.schemaConnectionID != app.openedConnectionID || workspace.schemaLoading || !schemaWorkspaceDirty(workspace) || workspace.schemaLoadError != "")
		apply.OnClick(func() {
			defer app.refreshUI()
			app.applySchemaWorkspaceChanges(workspace)
		})
	})
	if workspace.schemaConnectionID != app.openedConnectionID {
		ui.Text(app.localized("此结构编辑器属于另一个连接。切换回来源连接后才能刷新或应用。 ")).Style(s.TextColor(s.Palette.Warning), s.Padding(8, 14))
	}
	if workspace.schemaError != "" {
		if _, err := app.schemaChangesSQL(workspace); err == nil {
			workspace.schemaError = ""
		} else {
			ui.Text(app.localized("无法生成 SQL：")+workspace.schemaError).Style(s.TextColor(s.Palette.Danger), s.Padding(8, 14))
		}
	}
	if app.errorSummary != "" {
		ui.Text(app.localized(app.errorSummary)).Style(s.TextColor(s.Palette.Danger), s.Padding(8, 14))
		if app.errorDetails != "" {
			ui.Text(app.errorDetails).Style(s.TextColor(s.Palette.TextMuted), s.Padding(4, 14)).Selectable()
		}
	}
	if workspace.schemaLoading {
		ui.Text(app.localized("正在读取表字段…")).Style(s.TextColor(s.Palette.TextMuted), s.Padding(8, 14))
		return
	}
	if workspace.schemaLoadError != "" {
		ui.Text(app.localized("读取表字段失败：")+workspace.schemaLoadError).Style(s.TextColor(s.Palette.Danger), s.Padding(8, 14))
		return
	}
	if workspace.schemaPreviewTab {
		app.schemaSQLPreview(workspace)
		return
	}
	app.schemaFieldGrid(workspace)
}

func (app *workbench) schemaFieldGrid(workspace *queryWorkspace) {
	c := ui.Current()
	driver := app.openedDriver
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
		help := "字段变更会先生成 SQL 预览；执行前还会显示目标连接和完整语句供确认。主键定义保留现状。 "
		if workspace.schemaCreateTable {
			help = "设置字段、主键和自增方式；执行前可在 SQL 预览中检查建表语句。"
		}
		ui.Text(app.localized(help)).Style(s.TextColor(s.Palette.TextMuted))
		if driver == connection.DriverMySQL {
			ui.Text(app.localized("MySQL 会逐条执行 DDL，若中途失败，先刷新结构再继续。 ")).Style(s.TextColor(s.Palette.Warning))
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Padding(4, 8)).Children(func() {
			ui.Text(app.localized("字段名")).Style(s.FontWeight(s.Bold), s.Width(180))
			ui.Text(app.localized("数据类型")).Style(s.FontWeight(s.Bold), s.Grow(1))
			ui.Text(app.localized("非空")).Style(s.FontWeight(s.Bold), s.Width(78))
			ui.Text(app.localized("默认值（SQL）")).Style(s.FontWeight(s.Bold), s.Grow(1))
			ui.Text(app.localized("约束")).Style(s.FontWeight(s.Bold), s.Width(110))
			ui.Text("").Style(s.Width(76))
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				visible := 0
				for index := range workspace.schemaColumns {
					column := &workspace.schemaColumns[index]
					visible++
					index := index
					background := s.Palette.Surface
					if column.Dropped {
						background = s.Palette.SurfaceHover
					}
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Padding(4, 6), s.Align(s.Center), s.Background(background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Children(func() {
						name := app.textInput(&column.Name).Placeholder(app.localized("字段名")).Label(app.localized("字段名")).Style(s.Width(180))
						name.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || workspace.schemaConnectionID != app.openedConnectionID || column.Hidden || column.Dropped)
						typeInput := app.textInput(&column.Type).Placeholder("TEXT").Label(app.localized("数据类型")).Style(s.Grow(1))
						typeInput.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || workspace.schemaConnectionID != app.openedConnectionID || column.Hidden || column.Dropped || (!column.IsNew && driver == connection.DriverSQLite))
						notNull := app.checkbox(&column.NotNull, app.localized("非空"))
						notNull.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || workspace.schemaConnectionID != app.openedConnectionID || column.Hidden || column.Dropped || column.PrimaryKey || (!column.IsNew && driver == connection.DriverSQLite))
						defaultRow := ui.Row().Style(s.Gap(4), s.Align(s.Center), s.Grow(1))
						defaultRow.Children(func() {
							setDefault := app.checkbox(&column.DefaultSet, app.localized("启用"))
							setDefault.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || workspace.schemaConnectionID != app.openedConnectionID || column.Hidden || column.Dropped || (!column.IsNew && driver == connection.DriverSQLite))
							defaultInput := app.textInput(&column.Default).Placeholder(app.localized("例如 CURRENT_TIMESTAMP")).Label(app.localized("默认表达式")).Style(s.Grow(1))
							defaultInput.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || workspace.schemaConnectionID != app.openedConnectionID || column.Hidden || column.Dropped || !column.DefaultSet || (!column.IsNew && driver == connection.DriverSQLite))
						})
						if workspace.schemaCreateTable && column.IsNew {
							ui.Column().Style(s.Width(110), s.Gap(2)).Children(func() {
								primary := app.checkbox(&column.PrimaryKey, app.localized("主键"))
								primary.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || workspace.schemaConnectionID != app.openedConnectionID)
								primary.OnChange(func() {
									if !column.PrimaryKey {
										column.AutoIncrement = false
									}
									app.refreshUI()
								})
								increment := app.checkbox(&column.AutoIncrement, app.localized("自增"))
								increment.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || workspace.schemaConnectionID != app.openedConnectionID || !column.PrimaryKey || !column.AutoIncrement && (!autoIncrementTypeSupported(driver, column.Type) || column.DefaultSet))
								increment.OnChange(func() {
									if column.AutoIncrement {
										for otherIndex := range workspace.schemaColumns {
											if otherIndex != index {
												workspace.schemaColumns[otherIndex].AutoIncrement = false
											}
										}
									}
									app.refreshUI()
								})
							})
						} else {
							constraint := ""
							if column.PrimaryKey {
								constraint = app.localized("主键")
							}
							if column.Hidden {
								constraint = app.localized("生成 / 自增")
							}
							ui.Text(constraint).Style(s.TextColor(s.Palette.TextMuted), s.Width(110), s.SingleLine(true))
						}
						removeLabel := app.localized("删除字段")
						if column.Dropped {
							removeLabel = app.localized("撤销删除")
						}
						remove := ui.Button(removeLabel).Style(s.Width(76))
						remove.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || workspace.schemaConnectionID != app.openedConnectionID || column.Hidden || (column.PrimaryKey && !column.IsNew))
						remove.OnClick(func() {
							if column.IsNew {
								workspace.schemaColumns = append(workspace.schemaColumns[:index], workspace.schemaColumns[index+1:]...)
							} else {
								column.Dropped = !column.Dropped
							}
							app.refreshUI()
						})
					})
				}
				if visible == 0 {
					ui.Text(app.localized("此表目前没有可编辑字段。 ")).Style(s.TextColor(s.Palette.TextMuted), s.Padding(12, 8))
				}
			})
		})
	})
}

func (app *workbench) schemaSQLPreview(workspace *queryWorkspace) {
	statement, err := app.schemaChangesSQL(workspace)
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14), s.Gap(10)).Children(func() {
		ui.Text(app.localized("即将应用的 DDL")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(2)
		if err != nil {
			ui.Text(app.localized("无法生成 SQL：") + err.Error()).Style(s.TextColor(s.Palette.Danger))
			return
		}
		if statement == "" {
			ui.Text(app.localized("当前没有结构变更。 ")).Style(s.TextColor(s.Palette.TextMuted))
			return
		}
		ui.Text(statement).Selectable().Style(s.Width(s.Fill))
		ui.Row().Style(s.Gap(8)).Children(func() {
			copyButton := ui.Button(app.localized("复制 SQL"))
			copyButton.OnClick(func() {
				defer app.refreshUI()
				mygo.Clipboard.WriteText(statement)
				app.status = app.localized("结构 SQL 已复制。")
			})
			ui.Text(app.localized("检查影响后点击‘应用结构变更’；应用动作会再次要求确认。 ")).Style(s.TextColor(s.Palette.TextMuted))
		})
	})
}

func (app *workbench) addSchemaColumn(workspace *queryWorkspace) {
	if workspace == nil {
		return
	}
	used := make(map[string]bool, len(workspace.schemaColumns))
	for _, column := range workspace.schemaColumns {
		if !column.Dropped {
			used[strings.ToLower(column.Name)] = true
		}
	}
	name := "column"
	for suffix := 1; used[strings.ToLower(name)]; suffix++ {
		name = fmt.Sprintf("column_%d", suffix)
	}
	workspace.schemaColumns = append(workspace.schemaColumns, schemaColumnDraft{Name: name, Type: "TEXT", IsNew: true})
}
