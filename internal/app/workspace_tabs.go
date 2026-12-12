package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/databaseicons"
)

func (workspace *queryWorkspace) showsTab() bool {
	return !workspace.implicitQuery
}

func (app *workbench) workspaceTabs() {
	c := ui.Current()
	activeID := uint64(0)
	if !app.redisOverview && !app.sqliteOverview && app.activeWorkspace >= 0 && app.activeWorkspace < len(app.workspaces) && app.workspaces[app.activeWorkspace].showsTab() {
		activeID = app.workspaces[app.activeWorkspace].id
	}
	revealActive := activeID != 0 && activeID != app.workspaceTabsLastActiveID
	if activeID != 0 {
		app.workspaceTabsLastActiveID = activeID
	}
	ui.Row().Style(s.Width(s.Fill), s.Padding(6, 10), s.Gap(4), s.Align(s.Center)).Label(app.localized("工作区")).Children(func() {
		if app.workspaceTabsScroll == nil {
			app.workspaceTabsScroll = ui.NewScrollState()
		}
		tabScroll := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1), s.MinWidth(0), s.Height(40)).TrackScroll(app.workspaceTabsScroll)
		tabScroll.Children(func() {
			ui.Row().Style(s.Gap(4), s.NoShrink(true), s.Align(s.Center)).Children(func() {
				for index, workspace := range app.workspaces {
					if !workspace.showsTab() {
						continue
					}
					title := workspace.title
					if workspace.connectionView {
						if live, ok := app.liveConnections[workspace.connectionID]; ok {
							if workspace.redisView {
								title = app.redisDatabaseLabelForProfile(live.profile, live.profile.RedisDB)
							} else if live.profile.Name != "" {
								title = live.profile.Name
							}
						}
					}
					title = app.localized(title)
					if workspace.mysqlUserManager || workspace.postgresRoleManager {
						connectionName := ""
						if live, ok := app.liveConnections[workspace.queryConnectionID]; ok {
							connectionName = live.profile.Name
						}
						if connectionName == "" {
							for _, profile := range app.connectionProfiles {
								if profileConnectionID(profile) == workspace.queryConnectionID {
									connectionName = profile.Name
									break
								}
							}
						}
						if connectionName != "" {
							title += " · " + connectionName
						}
					}
					if workspace.dataView && (len(workspace.dataChanges) > 0 || workspace.dataCellEditing || app.dataInsertHasDraft(workspace)) {
						title += " *"
					}
					if workspace.schemaView && schemaWorkspaceDirty(workspace) {
						title += " *"
					}
					active := index == app.activeWorkspace && activeID != 0
					theme := c.Theme()
					background, foreground, border := s.Palette.Surface, s.Palette.Text, s.Palette.Border
					if active {
						background, foreground, border = s.Palette.Accent, s.Palette.AccentText, s.Palette.Accent
					}
					tab := ui.Row().Style(s.Gap(0), s.Padding(2), s.Background(background), s.BorderWidth(1), s.BorderColor(border), s.Radius(theme.Radius), s.NoShrink(true))
					tab.Children(func() {
						tabButton := ui.Button("").Label(title).Role(ui.RoleTab).Style(s.TextColor(foreground), s.Background(s.Transparent), s.BorderWidth(0), s.Padding(4, 7), s.MaxWidth(190), s.MinWidth(56), s.Shrink(1))
						tabButton.Children(func() {
							var icon *ui.SVG
							iconColor := foreground
							switch {
							case workspace.connectionView:
								icon, _, _ = databaseicons.Icon(string(workspace.connectionDriver))
							case workspace.mysqlUserManager || workspace.postgresRoleManager:
								icon = treeItemIcons["users"]
								iconColor = treeItemIconColors["users"]
							case workspace.dataView:
								icon = treeItemIcons["table"]
								if workspace.dataObject.Type == "view" {
									icon = treeItemIcons["view"]
									iconColor = s.Hex("#a855f7")
								} else {
									iconColor = treeItemIconColors["table"]
								}
							case workspace.schemaView:
								icon = treeItemIcons["schema"]
								iconColor = treeItemIconColors["schema"]
							default:
								icon = treeItemIcons["query"]
								iconColor = treeItemIconColors["query"]
							}
							if icon != nil {
								ui.Icon(icon).Style(s.Width(14), s.Height(14), s.NoShrink(true), s.TextColor(iconColor))
							}
							ui.Text(title).Style(s.SingleLine(true), s.Ellipsis("…"), s.MaxWidth(142), s.MinWidth(28), s.Shrink(1))
						})
						tabButton.Disabled(app.busy || app.exporting || app.dialogOpen)
						tabButton.OnClick(func() {
							app.activateWorkspace(index)
						})
						closeButton := ui.Button("").Label(app.localized("关闭")+" "+title).Tooltip(app.localized("关闭")+" "+title).
							Style(s.Width(24), s.Height(24), s.Padding(0), s.Shrink(0), s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(foreground))
						closeButton.Children(func() { ui.Icon(actionIcons["close"]).Style(s.Width(14), s.Height(14)) })
						closeButton.Disabled(app.busy || app.exporting || app.dialogOpen)
						closeButton.OnClick(func() {
							app.closeWorkspace(index)
							app.refreshUI()
						})
					})
					if active && revealActive {
						tab.ScrollIntoView(ui.ScrollIntoViewOptions{})
					}
				}
			})
		})
		newButton := iconButton(app.localized("新建查询"), actionIcons["add"]).Style(s.Shrink(0))
		newButton.Disabled(app.workspaceCount() >= maxWorkspaces || app.busy || app.exporting || app.dialogOpen || app.hasActiveConnection() && app.store == nil)
		newButton.OnClick(func() {
			app.addWorkspace()
			app.refreshUI()
		})
	})
}
