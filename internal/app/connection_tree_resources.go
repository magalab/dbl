package app

import (
	"fmt"

	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/connection"

	"github.com/magalab/dbl/internal/preferences"

	"github.com/magalab/dbl/internal/sqlite"
)

func (app *workbench) connectionTreeResources(rootDepth int) {
	switch {
	case app.store != nil:
		if app.openedDriver == connection.DriverPostgreSQL && app.hasOpenedSQLProfile {
			database := app.openedSQLProfile.Database
			if database == "" {
				if live, ok := app.liveConnections[app.openedConnectionID]; ok {
					database = live.tree.database
				}
			}
			if database != "" {
				open := app.connectionTreeState("pg-db:"+app.openedConnectionID, false)
				item := app.treeItem(treeIconPlaceholder+database, open, func() { app.sqlConnectionTree(rootDepth + 2) }).Selected(app.selectedObject == "" && len(app.sqlNamespaces) == 0).ContextMenu(func(menu *ui.Menu) {
					app.databaseContextMenu(menu, database)
				})
				connectionTreeDecorations(item, "", "database", rootDepth+1, false, false)
			} else {
				app.sqlConnectionTree(rootDepth + 1)
			}
		} else {
			app.sqlConnectionTree(rootDepth + 1)
		}
	case app.documentStore != nil:
		app.mongoConnectionTree(rootDepth + 1)
	case app.keyStore != nil:
		currentDB := app.currentRedisDB()
		for database := 0; database < 16; database++ {
			database := database
			item := app.treeItem(treeIconPlaceholder+app.redisDatabaseLabel(database), nil, nil).Selected(!app.redisOverview && database == currentDB).ContextMenu(func(menu *ui.Menu) {
				app.redisDatabaseContextMenu(menu, database)
			})
			item = connectionTreeDecorations(item, "", "database", rootDepth+1, false, false)
			item.OnClick(func() {
				app.switchRedisDatabase(database)
				app.refreshUI()
			})
		}
	case app.etcdStore != nil:
		app.etcdNavigation(rootDepth+1, "", preferences.ConnectionProfile{})
	}
}

func (app *workbench) etcdNavigation(depth int, id string, profile preferences.ConnectionProfile) {
	items := []struct{ section, label, icon string }{
		{section: "keys", label: "键", icon: "key"},
		{section: "auth", label: "用户与角色", icon: "users"},
		{section: "dashboard", label: "服务仪表盘", icon: "dashboard"},
	}
	for _, nav := range items {
		nav := nav
		item := app.treeItem(treeIconPlaceholder+app.localized(nav.label), nil, nil).
			Selected(app.etcdSidebarSection == nav.section)
		item = connectionTreeDecorations(item, "", nav.icon, depth, false, false)
		item.Disabled(app.busy || app.exporting || app.dialogOpen)
		item.OnClick(func() {
			if profile.ID == "" || app.profileIsSelected(profile) {
				app.etcdSidebarSection = nav.section
				app.setEtcdSection(nav.section)
				app.refreshUI()
				return
			}
			if app.profileIsActive(profile) {
				app.etcdSidebarSection = nav.section
				app.etcdPendingSection = nav.section
				if app.activateLiveConnectionForWorkspace(id) {
					app.activateConnectionWorkspace(id)
				}
				app.refreshUI()
				return
			}
			app.etcdSidebarSection = nav.section
			app.etcdPendingSection = nav.section
			app.openSavedProfile(profile)
			app.refreshUI()
		})
	}
}

func (app *workbench) sqlConnectionTree(depth int) {
	if len(app.sqlNamespaces) == 0 {
		app.sqlObjectTree("", depth)
		if app.openedDriver == connection.DriverPostgreSQL {
			app.sqlGlobalObjectTree(app.openedConnectionID, app.sqlNamespace, app.objects, depth)
		}
		if app.openedDriver == connection.DriverPostgreSQL || app.openedDriver == connection.DriverMySQL {
			app.sqlUsersTreeItem(app.openedConnectionID, app.openedDriver, app.sqlNamespace, depth)
		}
		return
	}
	for _, namespace := range app.sqlNamespaces {
		namespace := namespace
		open := app.connectionTreeState("namespace:"+app.openedConnectionID+":"+namespace, false)
		item := app.treeItem(treeIconPlaceholder+namespace, open, func() {
			app.sqlObjectTree(namespace, depth+1)
		}).Selected(namespace == app.sqlNamespace && app.selectedObject == "").ContextMenu(func(menu *ui.Menu) {
			app.schemaContextMenu(menu, app.openedConnectionID, app.openedDriver, namespace)
		})
		item = connectionTreeDecorations(item, "", "schema", depth, false, false)
		item.OnClick(func() {
			if app.openedDriver == connection.DriverPostgreSQL || app.openedDriver == connection.DriverMySQL {
				app.switchSQLNamespace(namespace)
				app.refreshUI()
			}
		})
	}
	if app.openedDriver == connection.DriverPostgreSQL {
		app.sqlGlobalObjectTree(app.openedConnectionID, app.sqlNamespace, app.objects, depth)
	}
	if app.openedDriver == connection.DriverPostgreSQL || app.openedDriver == connection.DriverMySQL {
		app.sqlUsersTreeItem(app.openedConnectionID, app.openedDriver, app.sqlNamespace, depth)
	}
}

func (app *workbench) sqlUsersTreeItem(connectionID string, driver connection.Driver, namespace string, depth int) {
	if driver != connection.DriverPostgreSQL && driver != connection.DriverMySQL {
		return
	}
	item := app.treeItem(treeIconPlaceholder+app.localized("用户与权限"), nil, nil)
	item = connectionTreeDecorations(item, "", "users", depth, false, false)
	item.OnClick(func() {
		if driver == connection.DriverMySQL {
			app.openMySQLUserManager(connectionID, namespace)
			app.refreshUI()
			return
		}
		if driver == connection.DriverPostgreSQL {
			app.openPostgresRoleManager(connectionID, namespace)
			app.refreshUI()
		}
	})
}

func (app *workbench) sqlObjectTree(namespace string, depth int) {
	if app.openedDriver == connection.DriverPostgreSQL {
		app.postgresSchemaObjectTree(app.openedConnectionID, namespace, app.objects, depth)
		return
	}
	if app.openedDriver == connection.DriverSQLite {
		app.sqliteObjectTree(app.openedConnectionID, namespace, app.objects, depth)
		return
	}
	if app.openedDriver == connection.DriverMySQL {
		app.mysqlObjectTree(app.openedConnectionID, namespace, app.objects, depth)
		return
	}
	for _, object := range app.objects {
		if !sqlObjectMatchesNamespace(string(app.openedDriver), namespace, object) {
			continue
		}
		object := object
		app.sqlObjectTreeItem(app.openedConnectionID, object, depth)
	}
}

func sqlObjectMatchesNamespace(driver, namespace string, object connection.Object) bool {
	if object.Type == "schema" {
		return false
	}
	if namespace == "" || object.Schema == namespace {
		return true
	}
	// SQLite objects come from sqlite_schema without a schema name, while the
	// tree exposes the primary database as the "main" namespace.
	return driver == string(connection.DriverSQLite) && namespace == "main" && object.Schema == ""
}

func (app *workbench) sqliteObjectTree(connectionID, namespace string, objects []connection.Object, depth int) {
	var tables, views, unownedTriggers []connection.Object
	childrenByOwner := make(map[string][]connection.Object)
	for _, object := range objects {
		if !sqlObjectMatchesNamespace(string(connection.DriverSQLite), namespace, object) {
			continue
		}
		switch object.Type {
		case "table":
			tables = append(tables, object)
		case "view":
			views = append(views, object)
		case "index", "trigger":
			if object.TableName != "" {
				childrenByOwner[object.TableName] = append(childrenByOwner[object.TableName], object)
			} else if object.Type == "trigger" {
				unownedTriggers = append(unownedTriggers, object)
			}
		}
	}

	app.sqliteObjectCategory(connectionID, namespace, "表", "table", tables, childrenByOwner, depth)
	app.sqliteObjectCategory(connectionID, namespace, "视图", "view", views, childrenByOwner, depth)
	if len(unownedTriggers) > 0 {
		app.sqliteObjectCategory(connectionID, namespace, "触发器", "trigger", unownedTriggers, nil, depth)
	}
	app.sqlSavedQueriesCategory(connectionID, namespace, depth, false)
}

func (app *workbench) sqliteObjectCategory(connectionID, namespace, label, typeName string, objects []connection.Object, childrenByOwner map[string][]connection.Object, depth int) {
	displayLabel := fmt.Sprintf("%s %d", app.localized(label), len(objects))
	open := app.connectionTreeState("sqlite-category:"+connectionID+":"+namespace+":"+typeName, false)
	item := app.treeItem(treeIconPlaceholder+displayLabel, open, func() {
		for _, object := range objects {
			object := object
			children := childrenByOwner[object.Name]
			if len(children) == 0 {
				app.sqlObjectTreeItem(connectionID, object, depth+1)
				continue
			}
			app.sqlObjectTreeItemWithChildren(connectionID, object, depth+1, children,
				"sqlite-object-children:"+connectionID+":"+namespace+":"+typeName+":"+object.Name)
		}
	})
	connectionTreeDecorations(item, "", typeName, depth, false, false)
}

func (app *workbench) sqlSavedQueriesCategory(connectionID, namespace string, depth int, allNamespaces bool) {
	var queries []preferences.SavedQuery
	if app.preferences != nil {
		for _, query := range app.preferences.Settings().SavedQueries {
			if query.ConnectionID == connectionID && (allNamespaces || query.Namespace == namespace) {
				queries = append(queries, query)
			}
		}
	}
	scopeKey := namespace
	if allNamespaces {
		scopeKey = "all"
	}
	open := app.connectionTreeState("sql-saved-queries:"+connectionID+":"+scopeKey, false)
	item := app.treeItem(treeIconPlaceholder+app.localized("查询"), open, func() {
		for _, query := range queries {
			query := query
			queryItem := app.treeItem(treeIconPlaceholder+query.Name, nil, nil).Tooltip(query.Name).ContextMenu(func(menu *ui.Menu) {
				menu.Item("✎  " + app.localized("编辑自定义查询")).Disabled(app.dialogOpen || app.savedQuerySaving).OnClick(func() {
					app.openSavedQueryEditor(query.ConnectionID, query.Namespace, &query)
					app.refreshUI()
				})
				menu.Item("⌫  " + app.localized("删除自定义查询")).Disabled(app.dialogOpen || app.savedQuerySaving).OnClick(func() {
					app.confirmDeleteSavedQuery(query)
					app.refreshUI()
				})
			})
			queryItem = connectionTreeDecorations(queryItem, "", "query", depth+1, false, false)
			queryItem.Disabled(app.busy || app.exporting || app.dialogOpen || app.queryWorkspaceRequested && app.workspaceCount() >= maxWorkspaces)
			queryItem.OnClick(func() {
				app.openSavedSQLQuery(query)
				app.refreshUI()
			})
		}
	}).ContextMenu(func(menu *ui.Menu) {
		menu.Item("＋  " + app.localized("新建查询")).Disabled(app.busy || app.exporting || app.dialogOpen || app.savedQuerySaving).OnClick(func() {
			app.newSQLQueryWorkspace(connectionID, namespace)
			app.refreshUI()
		})
	})
	item = connectionTreeDecorations(item, "", "folder", depth, false, false)
	hovered := ui.NewSignal(false)
	item.OnHover(func(in bool) { hovered.Set(in) })
	item.Children(func() {
		ui.Show(hovered, func() {
			ui.Spacer()
			add := iconButton(app.localized("新建查询"), actionIcons["add"]).Style(s.Width(22), s.Height(22), s.Padding(3), s.BorderWidth(0), s.Background(s.Transparent))
			add.Disabled(app.busy || app.exporting || app.dialogOpen || app.savedQuerySaving)
			add.OnClick(func() {
				app.newSQLQueryWorkspace(connectionID, namespace)
				app.refreshUI()
			})
		})
	})
}

type postgresTreeCategory struct {
	label    string
	typeName string
	icon     string
}

var postgresSchemaCategories = []postgresTreeCategory{
	{label: "表", typeName: "table", icon: "table"},
	{label: "视图", typeName: "view", icon: "view"},
	{label: "物化视图", typeName: "materialized_view", icon: "view"},
	{label: "存储过程", typeName: "procedure", icon: "query"},
	{label: "函数", typeName: "function", icon: "function"},
	{label: "序列", typeName: "sequence", icon: "sequence"},
	{label: "类型", typeName: "type", icon: "type"},
}

func (app *workbench) postgresSchemaObjectTree(connectionID, namespace string, objects []connection.Object, depth int) {
	triggersByTable := make(map[string][]connection.Object)
	for _, object := range objects {
		if object.Schema == namespace && object.Type == "trigger" && object.TableName != "" {
			triggersByTable[object.TableName] = append(triggersByTable[object.TableName], object)
		}
	}
	for _, category := range postgresSchemaCategories {
		category := category
		var categoryObjects []connection.Object
		for _, object := range objects {
			if object.Schema == namespace && object.Type == category.typeName {
				categoryObjects = append(categoryObjects, object)
			}
		}
		children := map[string][]connection.Object(nil)
		if category.typeName == "table" || category.typeName == "view" {
			children = triggersByTable
		}
		app.sqlObjectCategory(connectionID, namespace, "postgres-schema", category.label, category.typeName, category.icon, categoryObjects, children, depth)
	}
}

var mysqlSchemaCategories = []postgresTreeCategory{
	{label: "表", typeName: "table", icon: "table"},
	{label: "视图", typeName: "view", icon: "view"},
	{label: "存储过程", typeName: "procedure", icon: "query"},
	{label: "函数", typeName: "function", icon: "function"},
	{label: "触发器", typeName: "trigger", icon: "trigger"},
	{label: "事件", typeName: "event", icon: "event"},
}

func (app *workbench) mysqlObjectTree(connectionID, namespace string, objects []connection.Object, depth int) {
	for _, category := range mysqlSchemaCategories {
		category := category
		var categoryObjects []connection.Object
		for _, object := range objects {
			if object.Schema == namespace && object.Type == category.typeName {
				categoryObjects = append(categoryObjects, object)
			}
		}
		app.sqlObjectCategory(connectionID, namespace, "mysql-schema", category.label, category.typeName, category.icon, categoryObjects, nil, depth)
	}
	app.sqlSavedQueriesCategory(connectionID, namespace, depth, false)
}

func (app *workbench) sqlGlobalObjectTree(connectionID, defaultNamespace string, objects []connection.Object, depth int) {
	if app.openedDriver != connection.DriverPostgreSQL {
		return
	}
	app.postgresGlobalObjectTree(connectionID, defaultNamespace, objects, depth)
}

func (app *workbench) postgresGlobalObjectTree(connectionID, defaultNamespace string, objects []connection.Object, depth int) {
	for _, category := range []postgresTreeCategory{
		{label: "扩展", typeName: "extension", icon: "extension"},
		{label: "事件触发器", typeName: "event_trigger", icon: "trigger"},
	} {
		category := category
		var categoryObjects []connection.Object
		for _, object := range objects {
			if object.Type == category.typeName {
				categoryObjects = append(categoryObjects, object)
			}
		}
		app.sqlObjectCategory(connectionID, "global", "postgres-global", category.label, category.typeName, category.icon, categoryObjects, nil, depth)
	}
	app.sqlSavedQueriesCategory(connectionID, defaultNamespace, depth, true)
}

func (app *workbench) sqlObjectCategory(connectionID, namespace, prefix, label, typeName, icon string, objects []connection.Object, childrenByOwner map[string][]connection.Object, depth int) {
	displayLabel := fmt.Sprintf("%s %d", app.localized(label), len(objects))
	open := app.connectionTreeState(prefix+":"+connectionID+":"+namespace+":"+typeName, false)
	item := app.treeItem(treeIconPlaceholder+displayLabel, open, func() {
		for _, object := range objects {
			object := object
			children := childrenByOwner[object.Name]
			if len(children) == 0 {
				app.sqlObjectTreeItem(connectionID, object, depth+1)
				continue
			}
			app.sqlObjectTreeItemWithChildren(connectionID, object, depth+1, children, prefix+":"+connectionID+":"+namespace+":"+typeName+":"+object.Name)
		}
	})
	connectionTreeDecorations(item, "", icon, depth, false, false)
}

func (app *workbench) sqlObjectTreeItem(connectionID string, object connection.Object, depth int) {
	app.sqlObjectTreeItemWithChildren(connectionID, object, depth, nil, "")
}

func (app *workbench) sqlObjectTreeItemWithChildren(connectionID string, object connection.Object, depth int, children []connection.Object, expansionKey string) {
	var item ui.Element
	if len(children) == 0 {
		item = app.treeItem(treeIconPlaceholder+object.Name, nil, nil)
	} else {
		open := app.connectionTreeState(expansionKey, false)
		item = app.treeItem(treeIconPlaceholder+object.Name, open, func() {
			for _, child := range children {
				child := child
				app.sqlObjectTreeItem(connectionID, child, depth+1)
			}
		})
	}
	item = item.Tooltip(object.Name).Selected(qualifiedObjectName(object) == app.selectedObject).ContextMenu(func(menu *ui.Menu) {
		app.sqlObjectContextMenuForConnection(menu, connectionID, object)
	})
	item = connectionTreeDecorations(item, "", sqlObjectIcon(object.Type), depth, false, false)
	item.OnClick(func() {
		if connectionID != "" && connectionID != app.openedConnectionID {
			if !app.activateLiveConnectionForWorkspace(connectionID) {
				return
			}
			app.openConnectionView(connectionID)
		}
		app.inspectObject(object)
		if isSQLTableOrView(object.Type) {
			app.browseObjectData(object)
		}
		app.refreshUI()
	})
}

func (app *workbench) openRedisDatabaseForProfile(profile preferences.ConnectionProfile, database int) {
	if app.busy || app.exporting || app.dialogOpen || profile.Driver != preferences.DriverRedis {
		return
	}
	if app.profileIsSelected(profile) && app.openedDriver == connection.DriverRedis {
		app.switchRedisDatabase(database)
		return
	}
	profile.RedisDB = database
	app.loadConnectionProfile(profile)
	connectionID := redisDatabaseConnectionID(profile, database)
	if app.activateLiveConnectionForWorkspace(connectionID) {
		app.openRedisWorkspace(connectionID)
		return
	}
	app.openRedis(profile, true)
}

func (app *workbench) currentRedisDB() int {
	if live, ok := app.liveConnections[app.openedConnectionID]; ok {
		return live.profile.RedisDB
	}
	return 0
}

func (app *workbench) redisDatabaseLabel(database int) string {
	if live, ok := app.liveConnections[app.openedConnectionID]; ok {
		if alias := strings.TrimSpace(live.profile.RedisDatabaseAliases[database]); alias != "" {
			return alias
		}
	}
	return fmt.Sprintf("db%d", database)
}

func sqlObjectIcon(kind string) string {
	switch kind {
	case "table":
		return "table"
	case "view", "materialized_view":
		return "view"
	case "index":
		return "index"
	case "trigger":
		return "trigger"
	case "procedure":
		return "query"
	case "function":
		return "function"
	case "event":
		return "event"
	case "sequence":
		return "sequence"
	case "type":
		return "type"
	case "extension":
		return "extension"
	default:
		return "database"
	}
}

func isSQLTableOrView(kind string) bool {
	return kind == "table" || kind == "view" || kind == "materialized_view"
}

func (app *workbench) mongoConnectionTree(depth int) {
	for _, database := range app.mongoDatabases {
		database := database
		open := app.connectionTreeState("mongo-db:"+app.openedConnectionID+":"+database, false)
		item := app.treeItem(treeIconPlaceholder+database, open, func() {
			if database != app.mongoSelectedDB {
				return
			}
			for _, collection := range app.mongoCollections {
				collection := collection
				child := app.treeItem(treeIconPlaceholder+collection, nil, nil).Tooltip(collection).Selected(collection == app.mongoSelectedColl)
				child = connectionTreeDecorations(child, "", "table", depth+1, false, false)
				child.OnClick(func() {
					app.selectMongoCollection(collection)
					app.refreshUI()
				})
			}
		}).Selected(database == app.mongoSelectedDB && app.mongoSelectedColl == "")
		item = connectionTreeDecorations(item, "", "database", depth, false, false)
		item.OnClick(func() {
			if database != app.mongoSelectedDB {
				*open = true
				app.selectMongoDatabase(database)
				app.refreshUI()
			}
		})
	}
}

func sqliteAccess(readOnly bool) sqlite.AccessMode {
	if readOnly {
		return sqlite.ReadOnly
	}
	return sqlite.ReadWriteExisting
}
