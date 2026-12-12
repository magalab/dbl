package app

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/connection"
	"github.com/magalab/dbl/internal/databaseicons"
	"github.com/magalab/dbl/internal/preferences"
	"github.com/magalab/dbl/internal/safeerror"
)

func (app *workbench) connectionTree() {
	c := ui.Current()
	filter := strings.ToLower(strings.TrimSpace(app.connectionSearch))
	profiles := app.connectionProfiles
	activeProfileShown := false

	for _, profile := range profiles {
		connected := app.profileIsActive(profile)
		if app.activeConnectionsOnly && !connected {
			continue
		}
		searchText := strings.ToLower(strings.Join([]string{profile.Name, profile.Driver, profile.Group, profile.Environment, profile.Host, profile.Database, profile.Path}, " "))
		if filter != "" && !strings.Contains(searchText, filter) {
			continue
		}
		selected := app.profileIsSelected(profile)
		activeProfileShown = activeProfileShown || selected
		open := app.connectionTreeState("profile:"+profile.ID, selected)
		profile := profile
		item := app.treeItem(app.profileTreeLabel(profile), open, func() {
			app.profileConnectionTreeResources(profile, 0)
		}).Tooltip(profile.Name).ContextMenu(func(menu *ui.Menu) {
			app.connectionContextMenu(menu, profile, connected)
		})
		item = connectionTreeDecorations(item, string(profile.Driver), "", 0, profile.Favorite, connected)
		theme := c.Theme()
		if connected || app.treeConnectionErrors[profile.ID] != "" {
			item.Style(s.PaddingEnd(theme.Space(8)))
		}
		hovered := ui.NewSignal(false)
		item.OnHover(func(in bool) { hovered.Set(in) })
		item.Children(func() {
			ui.Show(hovered, func() {
				ui.Spacer()
				app.connectionRowActions(profile, connected)
			})
		})
		if message := app.treeConnectionErrors[profile.ID]; message != "" {
			item = item.Tooltip(profile.Name + " · " + message).DrawOver(func(p *ui.Painter, r ui.Rect) {
				size := c.Theme().Space(4)
				p.Icon(actionIcons["warning"], ui.Rect{X: r.X + r.W - c.Theme().Space(3) - size, Y: r.Y + (r.H-size)/2, W: size, H: size}, s.Palette.Warning)
			})
		}
		item.OnClick(func() {
			if !selected || profile.Driver == preferences.DriverRedis || profile.Driver == preferences.DriverEtcd {
				app.openSavedProfile(profile)
				app.refreshUI()
			}
		})
		if *open && profile.Driver != preferences.DriverEtcd {
			app.ensureProfileTreeSnapshot(profile)
		}
	}

	if app.hasActiveConnection() && !activeProfileShown {
		label := app.activeConnectionTreeLabel()
		if filter == "" || strings.Contains(strings.ToLower(label), filter) {
			open := app.connectionTreeState("current", true)
			item := app.treeItem(label, open, func() { app.connectionTreeResources(0) }).ContextMenu(func(menu *ui.Menu) {
				app.activeConnectionRootContextMenu(menu)
			})
			connectionTreeDecorations(item, string(app.openedDriver), "", 0, false, true)
		}
	}

	if !app.hasActiveConnection() && len(profiles) == 0 {
		ui.Text(app.localized("尚无连接配置")).Style(s.TextColor(s.Palette.TextMuted))
	}
}

func (app *workbench) connectionRowActions(profile preferences.ConnectionProfile, connected bool) {
	action := func(label, icon string, disabled bool, onClick func()) {
		button := iconButton(app.localized(label), actionIcons[icon]).Style(
			s.Width(22), s.Height(22), s.Padding(3), s.BorderWidth(0), s.Background(s.Transparent),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		).Disabled(disabled)
		button.OnClick(func() {
			onClick()
			app.refreshUI()
		})
	}
	busy := app.busy || app.exporting || app.dialogOpen
	if connected {
		if app.canOpenProfileQuery(profile, connected) {
			action("新建查询", "add", false, func() { app.openProfileQuery(profile, "") })
		}
		action("刷新", "refresh", busy, func() { app.refreshProfileConnection(profile) })
	}
	action("实例信息", "info", app.dialogOpen, func() { app.showInstanceInfo(profile) })
	if connected {
		action("关闭连接", "unplug", busy, func() { app.closeProfileConnection(profile) })
	}
}

func (app *workbench) profileConnectionTreeResources(profile preferences.ConnectionProfile, depth int) {
	if app.profileIsSelected(profile) {
		app.connectionTreeResources(depth)
		return
	}
	id := app.profileLiveSessionID(profile)
	live, ok := app.liveConnections[id]
	if !ok || live.connection == nil {
		if app.treeConnectionLoading[profile.ID] {
			app.connectionTreeLoadingStatus("正在连接…")
		} else if app.treeConnectionErrors[profile.ID] != "" {
			ui.Text(app.localized("连接失败：") + app.treeConnectionErrors[profile.ID]).Style(s.TextColor(s.Palette.Danger))
		} else {
			ui.Text(app.localized("连接后显示对象")).Style(s.TextColor(s.Palette.TextMuted))
		}
		return
	}
	if live.connection.Driver() == connection.DriverEtcd {
		app.etcdNavigation(depth+1, id, profile)
		return
	}
	if !live.treeLoaded {
		if message := app.treeConnectionErrors[profile.ID]; message != "" {
			ui.Text(app.localized("加载对象失败：") + message).Style(s.TextColor(s.Palette.Danger))
		} else {
			app.connectionTreeLoadingStatus("正在加载对象…")
		}
		return
	}
	switch live.connection.Driver() {
	case connection.DriverPostgreSQL, connection.DriverMySQL, connection.DriverSQLite:
		app.profileSQLTree(profile, id, live.tree, depth)
	case connection.DriverMongoDB:
		for _, database := range live.tree.mongoDatabases {
			database := database
			item := app.treeItem(treeIconPlaceholder+database, nil, nil).Tooltip(database)
			item = connectionTreeDecorations(item, "", "database", depth+1, false, false)
			item.Disabled(app.busy || app.exporting || app.dialogOpen)
			item.OnClick(func() {
				if !app.activateLiveConnectionForWorkspace(id) {
					return
				}
				app.activateConnectionWorkspace(id)
				if app.openedConnectionID == id && app.documentStore != nil {
					app.selectMongoDatabase(database)
				}
				app.refreshUI()
			})
		}
	case connection.DriverRedis:
		for database := 0; database < 16; database++ {
			database := database
			item := app.treeItem(treeIconPlaceholder+app.redisDatabaseLabelForProfile(profile, database), nil, nil).
				ContextMenu(func(menu *ui.Menu) {
					if app.profileIsSelected(profile) {
						app.redisDatabaseContextMenu(menu, database)
						return
					}
					menu.Item("⇄  " + app.localized("切换到此 DB")).Disabled(app.busy || app.dialogOpen).OnClick(func() {
						app.openRedisDatabaseForProfile(profile, database)
						app.refreshUI()
					})
				})
			item = connectionTreeDecorations(item, "", "database", depth+1, false, false)
			item.OnClick(func() {
				app.openRedisDatabaseForProfile(profile, database)
				app.refreshUI()
			})
		}
	default:
		ui.Text(app.localized("连接后显示对象")).Style(s.TextColor(s.Palette.TextMuted))
	}
}

func (app *workbench) connectionTreeLoadingStatus(label string) {
	label = app.localized(label)
	ui.Row().Style(s.Gap(6), s.Align(s.Center)).Tooltip(label).Children(func() {
		ui.Spinner().Style(s.Width(14), s.Height(14)).Label(label)
		ui.Text(label).Style(s.TextColor(s.Palette.TextMuted))
	})
}

func (app *workbench) profileSQLTree(profile preferences.ConnectionProfile, id string, snapshot connectionTreeSnapshot, depth int) {
	database := profile.Database
	if database == "" {
		database = snapshot.database
	}
	if profile.Driver == preferences.DriverPostgreSQL && database != "" {
		item := app.treeItem(treeIconPlaceholder+database, app.connectionTreeState("pg-db:"+id, false), func() {
			app.profileSQLNamespaces(profile, id, snapshot, depth+2)
		}).Selected(false)
		connectionTreeDecorations(item, "", "database", depth+1, false, false)
		return
	}
	app.profileSQLNamespaces(profile, id, snapshot, depth+1)
}

func (app *workbench) profileSQLNamespaces(profile preferences.ConnectionProfile, id string, snapshot connectionTreeSnapshot, depth int) {
	for _, namespace := range snapshot.namespaces {
		namespace := namespace
		open := app.connectionTreeState("namespace:"+id+":"+namespace, false)
		item := app.treeItem(treeIconPlaceholder+namespace, open, func() {
			if profile.Driver == preferences.DriverPostgreSQL {
				app.postgresSchemaObjectTree(id, namespace, snapshot.objects, depth+1)
				return
			}
			if profile.Driver == preferences.DriverMySQL {
				app.mysqlObjectTree(id, namespace, snapshot.objects, depth+1)
				return
			}
			if profile.Driver == preferences.DriverSQLite {
				app.sqliteObjectTree(id, namespace, snapshot.objects, depth+1)
				return
			}
			for _, object := range snapshot.objects {
				if !sqlObjectMatchesNamespace(string(profile.Driver), namespace, object) {
					continue
				}
				object := object
				app.sqlObjectTreeItem(id, object, depth+1)
			}
		}).ContextMenu(func(menu *ui.Menu) {
			app.schemaContextMenu(menu, id, connection.Driver(profile.Driver), namespace)
		})
		item = connectionTreeDecorations(item, "", "schema", depth, false, false)
		item.OnClick(func() {
			*open = true
			if app.activateLiveConnectionForWorkspace(id) {
				app.openConnectionView(id)
			}
			if app.store != nil && namespace != app.sqlNamespace {
				app.switchSQLNamespace(namespace)
			}
			app.refreshUI()
		})
	}
	switch profile.Driver {
	case preferences.DriverPostgreSQL:
		app.postgresGlobalObjectTree(id, snapshot.namespace, snapshot.objects, depth)
		app.sqlUsersTreeItem(id, connection.DriverPostgreSQL, snapshot.namespace, depth)
	case preferences.DriverMySQL:
		app.sqlUsersTreeItem(id, connection.DriverMySQL, snapshot.namespace, depth)
	}
	if snapshot.objectsError != "" {
		ui.Text(app.localized("加载数据库对象失败：")+snapshot.objectsError).Style(s.PaddingStart(18), s.TextColor(s.Palette.Warning))
	}
	if snapshot.objectsHasMore {
		if live, ok := app.liveConnections[id]; ok && live.treeLoading {
			app.connectionTreeLoadingStatus("正在加载更多数据库对象…")
		} else {
			item := app.treeItem(treeIconPlaceholder+app.localized("加载更多数据库对象"), nil, nil)
			item = connectionTreeDecorations(item, "", "", depth, false, false)
			item.Disabled(app.busy || app.exporting || app.dialogOpen)
			item.OnClick(func() {
				app.loadMoreProfileSQLObjects(id)
				app.refreshUI()
			})
		}
	}
}

func (app *workbench) redisDatabaseLabelForProfile(profile preferences.ConnectionProfile, database int) string {
	if alias := strings.TrimSpace(profile.RedisDatabaseAliases[database]); alias != "" {
		return alias
	}
	return fmt.Sprintf("db%d", database)
}

func (app *workbench) ensureProfileTreeSnapshot(profile preferences.ConnectionProfile) {
	id := app.profileLiveSessionID(profile)
	live, ok := app.liveConnections[id]
	if !ok || live.connection == nil {
		app.ensureProfileTreeConnection(profile)
		return
	}
	if live.treeLoaded || live.treeLoading {
		return
	}
	live.treeLoading = true
	app.liveConnections[id] = live
	conn := live.connection
	ctx, cancel := app.withTaskTimeout(10 * time.Second)
	go func() {
		defer cancel()
		snapshot := connectionTreeSnapshot{}
		var err error
		switch store := conn.(type) {
		case connection.SQL:
			page, pageErr := store.Objects(ctx, "", "", "", sqliteObjectPageSize)
			err = pageErr
			snapshot.objects = page.Objects
			snapshot.objectCursorSchema = page.NextSchema
			snapshot.objectCursorType = page.NextType
			snapshot.objectCursorName = page.NextName
			snapshot.objectsHasMore = page.HasMore
			if err == nil {
				snapshot.namespaces, _ = store.Namespaces(ctx)
				snapshot.namespace, _ = store.CurrentNamespace(ctx)
				if database, ok := store.(connection.CurrentDatabase); ok {
					snapshot.database, _ = database.CurrentDatabase(ctx)
				}
			}
		case connection.Documents:
			snapshot.mongoDatabases, err = store.Databases(ctx)
		case connection.KeyValue:
			// Redis databases are listed in the tree; keys belong in the workspace pane.
		case connection.Configuration:
			// etcd resources are navigated in their dedicated workspace.
		}
		app.updateUI(func() {
			live, exists := app.liveConnections[id]
			if !exists || live.connection != conn {
				return
			}
			live.treeLoading = false
			if err == nil {
				live.tree, live.treeLoaded = snapshot, true
				delete(app.treeConnectionErrors, profile.ID)
			} else {
				if app.treeConnectionErrors == nil {
					app.treeConnectionErrors = make(map[string]string)
				}
				app.treeConnectionErrors[profile.ID] = safeerror.Display(err)
				app.reportError("连接失败", err)
			}
			app.liveConnections[id] = live
		})
	}()
}

func (app *workbench) loadMoreProfileSQLObjects(connectionID string) {
	if app.busy || app.exporting || app.dialogOpen {
		return
	}
	live, ok := app.liveConnections[connectionID]
	if !ok || live.treeLoading || !live.tree.objectsHasMore {
		return
	}
	store, ok := live.connection.(connection.SQL)
	if !ok {
		return
	}
	afterSchema := live.tree.objectCursorSchema
	afterType := live.tree.objectCursorType
	afterName := live.tree.objectCursorName
	live.treeLoading = true
	live.tree.objectsError = ""
	app.liveConnections[connectionID] = live
	ctx, cancel := app.withTaskTimeout(5 * time.Second)
	go func() {
		defer cancel()
		page, err := store.Objects(ctx, afterSchema, afterType, afterName, sqliteObjectPageSize)
		app.updateUI(func() {
			current, exists := app.liveConnections[connectionID]
			if !exists || current.connection != live.connection {
				return
			}
			current.treeLoading = false
			if err != nil {
				current.tree.objectsError = safeerror.Display(err)
			} else {
				current.tree.objects = append(current.tree.objects, page.Objects...)
				current.tree.objectCursorSchema = page.NextSchema
				current.tree.objectCursorType = page.NextType
				current.tree.objectCursorName = page.NextName
				current.tree.objectsHasMore = page.HasMore && len(page.Objects) > 0
				current.tree.objectsError = ""
			}
			app.liveConnections[connectionID] = current
		})
	}()
}

func (app *workbench) ensureProfileTreeConnection(profile preferences.ConnectionProfile) {
	if app.busy || app.exporting || app.dialogOpen {
		return
	}
	if app.treeConnectionErrors[profile.ID] != "" {
		return
	}
	if app.treeConnectionLoading[profile.ID] {
		return
	}
	if app.treeConnectionLoading == nil {
		app.treeConnectionLoading = make(map[string]bool)
	}
	if app.treeConnectionErrors != nil {
		delete(app.treeConnectionErrors, profile.ID)
	}
	app.treeConnectionLoading[profile.ID] = true
	ctx, cancel := app.withTaskTimeout(25 * time.Second)
	go func() {
		defer cancel()
		conn, err := app.connectProfileForTree(ctx, profile)
		if err != nil && conn != nil {
			_ = conn.Close()
			conn = nil
		}
		app.updateUI(func() {
			delete(app.treeConnectionLoading, profile.ID)
			if err != nil {
				if app.treeConnectionErrors == nil {
					app.treeConnectionErrors = make(map[string]string)
				}
				app.treeConnectionErrors[profile.ID] = safeerror.Display(err)
				app.reportError("连接失败", err)
				return
			}
			delete(app.treeConnectionErrors, profile.ID)
			app.registerLiveConnection(profileConnectionID(profile), conn, profile)
		})
	}()
}

func (app *workbench) connectionTreeState(key string, initial bool) *bool {
	if app.connectionTreeExpanded == nil {
		app.connectionTreeExpanded = make(map[string]*bool)
	}
	if state := app.connectionTreeExpanded[key]; state != nil {
		return state
	}
	state := new(bool)
	*state = initial
	app.connectionTreeExpanded[key] = state
	return state
}

func (app *workbench) collapseConnectionTree(profileID, connectionID string) {
	if app.connectionTreeExpanded == nil {
		app.connectionTreeExpanded = make(map[string]*bool)
	}
	rootKey := "current"
	if profileID != "" {
		rootKey = "profile:" + profileID
	}
	if app.connectionTreeExpanded[rootKey] == nil {
		app.connectionTreeExpanded[rootKey] = new(bool)
	}
	*app.connectionTreeExpanded[rootKey] = false
	for key, expanded := range app.connectionTreeExpanded {
		collapse := key == rootKey
		if profileID != "" && (key == "profile:"+profileID || strings.Contains(key, profileID)) {
			collapse = true
		}
		if connectionID != "" && strings.Contains(key, connectionID) {
			collapse = true
		}
		if collapse && expanded != nil {
			*expanded = false
		}
	}
}

func (app *workbench) collapseActiveConnectionTree(connectionID string) {
	profileID := ""
	for _, profile := range app.connectionProfiles {
		if app.profileIsSelected(profile) {
			profileID = profile.ID
			break
		}
	}
	app.collapseConnectionTree(profileID, connectionID)
}

func (app *workbench) activeSavedProfile() (preferences.ConnectionProfile, bool) {
	for _, profile := range app.connectionProfiles {
		if app.profileIsSelected(profile) {
			return profile, true
		}
	}
	return preferences.ConnectionProfile{}, false
}

func (app *workbench) profileIsActive(profile preferences.ConnectionProfile) bool {
	if app.liveConnections != nil {
		if profile.Driver == preferences.DriverRedis {
			prefix := "redis:" + profile.ID + ":db:"
			for id := range app.liveConnections {
				if strings.HasPrefix(id, prefix) {
					return true
				}
			}
		}
		if _, connected := app.liveConnections[profileConnectionID(profile)]; connected {
			return true
		}
	}
	if app.openedDriver != connection.DriverSQLite && app.openedConnectionID == string(profile.Driver)+":"+profile.ID {
		return true
	}
	if profile.Driver != preferences.DriverSQLite || app.openedDriver != connection.DriverSQLite || profile.Path != app.openedPath {
		return false
	}
	return app.selectedProfileID == "" || app.selectedProfileID == profile.ID
}

func (app *workbench) profileIsSelected(profile preferences.ConnectionProfile) bool {
	if profile.Driver == preferences.DriverRedis {
		return strings.HasPrefix(app.openedConnectionID, "redis:"+profile.ID+":db:")
	}
	return app.openedConnectionID == profileConnectionID(profile)
}

func (app *workbench) profileLiveSessionID(profile preferences.ConnectionProfile) string {
	if profile.Driver != preferences.DriverRedis {
		return profileConnectionID(profile)
	}
	prefix := "redis:" + profile.ID + ":db:"
	if strings.HasPrefix(app.openedConnectionID, prefix) {
		return app.openedConnectionID
	}
	for id := range app.liveConnections {
		if strings.HasPrefix(id, prefix) {
			return id
		}
	}
	return profileConnectionID(profile)
}

func profileConnectionID(profile preferences.ConnectionProfile) string {
	if profile.Driver == preferences.DriverRedis {
		return redisDatabaseConnectionID(profile, profile.RedisDB)
	}
	if profile.Driver == preferences.DriverSQLite {
		return "sqlite:" + profile.Path
	}
	return profile.Driver + ":" + profile.ID
}

func redisDatabaseConnectionID(profile preferences.ConnectionProfile, database int) string {
	return fmt.Sprintf("redis:%s:db:%d", profile.ID, database)
}

func (app *workbench) profileTreeLabel(profile preferences.ConnectionProfile) string {
	label := treeIconPlaceholder + profile.Name
	if profile.Favorite {
		label = "★ " + label
	}
	return label
}

func (app *workbench) activeConnectionTreeLabel() string {
	name := app.openedLabel
	if app.openedDriver == connection.DriverSQLite {
		name = filepath.Base(app.openedPath)
	}
	if name == "" {
		name = strings.ToUpper(string(app.openedDriver))
	}
	return treeIconPlaceholder + name
}

const treeIconPlaceholder = "\u2002\u2002\u2002\u2002"

func connectionTreeDecorations(item ui.Element, driver, iconName string, depth int, favorite, active bool) ui.Element {
	c := ui.Current()
	theme := c.Theme()
	icon, color, hasIcon := databaseicons.Icon(driver)
	if iconName != "" {
		icon, hasIcon = treeItemIcons[iconName]
		color = treeItemIconColors[iconName]
	}
	iconSize := theme.Space(4)
	iconOffset := theme.Space(6.5 + 4*float32(depth))
	if favorite {
		iconOffset += theme.Space(4)
	}
	dotSize := theme.Space(1.5)
	return item.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if item.FocusVisible() {
			p.FocusRing(r, theme.Radius)
		}
		if hasIcon {
			p.Icon(icon, ui.Rect{
				X: r.X + iconOffset,
				Y: r.Y + (r.H-iconSize)/2,
				W: iconSize,
				H: iconSize,
			}, color)
		}
		if active {
			p.Fill(ui.Rect{
				X: r.X + r.W - theme.Space(3) - dotSize,
				Y: r.Y + (r.H-dotSize)/2,
				W: dotSize,
				H: dotSize,
			}, s.Palette.Success, dotSize/2)
		}
	})
}
