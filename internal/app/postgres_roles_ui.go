package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (app *workbench) postgresRoleManagerWorkspace(workspace *queryWorkspace) {
	if !workspace.postgresRoleLoaded && !workspace.postgresRoleLoading {
		app.refreshPostgresRoles(workspace)
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(10, 14), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Icon(treeItemIcons["users"]).Style(s.Width(20), s.Height(20), s.TextColor(treeItemIconColors["users"]))
			ui.Text(app.localized("用户与权限")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(2)
			ui.Text(app.openedLabel).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
			refresh := iconButton(app.localized("刷新角色列表"), actionIcons["refresh"])
			refresh.Disabled(app.busy || app.dialogOpen || workspace.postgresRoleLoading)
			refresh.OnClick(func() {
				defer app.refreshUI()
				app.refreshPostgresRoleManager(workspace)
			})
			create := iconPrimaryButton(app.localized("新建角色"), actionIcons["add"])
			create.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
			create.OnClick(func() {
				defer app.refreshUI()
				workspace.postgresRoleCreateOpen = !workspace.postgresRoleCreateOpen
				workspace.postgresRoleDraftName = ""
				workspace.postgresRoleDraftPassword = ""
				workspace.postgresRoleDraftLogin = true
				workspace.postgresRoleDraftSuperuser = false
				workspace.postgresRoleDraftCreateDB = false
				workspace.postgresRoleDraftCreateRole = false
			})
		})
		if workspace.postgresRoleLoading {
			ui.Row().Style(s.Width(s.Fill), s.Padding(10, 14), s.Gap(8)).Children(func() {
				ui.Spinner().Style(s.Width(16), s.Height(16)).Label(app.localized("正在读取 PostgreSQL 角色…"))
				ui.Text(app.localized("正在读取 PostgreSQL 角色…")).Style(s.TextColor(s.Palette.TextMuted))
			})
		}
		if workspace.postgresRoleError != "" {
			ui.Text(app.localized("读取 PostgreSQL 角色失败：")+workspace.postgresRoleError).Style(s.Padding(10, 14), s.TextColor(s.Palette.Danger))
		}
		app.splitHorizontal(&workspace.postgresRoleListWidth, func() {
			app.postgresRoleListPane(workspace)
		}, func() {
			app.splitHorizontal(&workspace.postgresRoleEditorWidth, func() {
				app.postgresRoleDetailPane(workspace)
			}, func() {
				app.postgresRoleGrantPane(workspace)
			}).Style(s.Grow(1))
		}).Style(s.Grow(1))
	})
}

func (app *workbench) postgresRoleListPane(workspace *queryWorkspace) {
	c := ui.Current()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(8), s.Gap(6), s.Align(s.Center)).Children(func() {
			search := app.textInput(&workspace.postgresRoleSearch).
				Placeholder(app.localized("搜索角色")).Style(s.Height(34), s.Padding(2, 8), s.Grow(1)).Label(app.localized("搜索角色"))
			search.Disabled(app.busy || app.dialogOpen)
			search.OnChange(func() { app.refreshUI() })
			ui.Textf(app.localized("%d 个角色"), len(workspace.postgresRoles)).Style(s.TextColor(s.Palette.TextMuted))
		})
		if workspace.postgresRoleCreateOpen {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(6), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Children(func() {
				ui.Text(app.localized("新建 PostgreSQL 角色")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(3)
				name := app.textInput(&workspace.postgresRoleDraftName).Placeholder(app.localized("角色名称")).Style(s.Height(32)).Label(app.localized("角色名称"))
				name.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				login := app.checkbox(&workspace.postgresRoleDraftLogin, app.localized("允许登录 (LOGIN)"))
				login.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				if workspace.postgresRoleDraftLogin {
					password := app.textInput(&workspace.postgresRoleDraftPassword).Placeholder(app.localized("密码（可留空）")).Password(true).Style(s.Height(32)).Label(app.localized("密码"))
					password.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				}
				superuser := app.checkbox(&workspace.postgresRoleDraftSuperuser, app.localized("超级用户"))
				superuser.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				createDB := app.checkbox(&workspace.postgresRoleDraftCreateDB, app.localized("允许创建数据库"))
				createDB.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				createRole := app.checkbox(&workspace.postgresRoleDraftCreateRole, app.localized("允许创建角色"))
				createRole.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				ui.Row().Style(s.Gap(6)).Children(func() {
					create := iconPrimaryButton(app.localized("创建角色"), actionIcons["save"])
					create.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
					create.OnClick(func() {
						defer app.refreshUI()
						app.createPostgresRole(workspace)
					})
					cancel := iconButton(app.localized("取消"), actionIcons["close"])
					cancel.OnClick(func() {
						defer app.refreshUI()
						clearPostgresRoleSecret(&workspace.postgresRoleDraftPassword)
						workspace.postgresRoleCreateOpen = false
					})
				})
			})
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(4, 6), s.Gap(2)).Children(func() {
				filter := strings.ToLower(strings.TrimSpace(workspace.postgresRoleSearch))
				for _, role := range workspace.postgresRoles {
					if filter != "" && !strings.Contains(strings.ToLower(role.Name), filter) {
						continue
					}
					role := role
					button := ui.Button("").Style(s.Width(s.Fill), s.Padding(8)).Selected(role.Name == workspace.postgresRoleSelected)
					button.Disabled(app.busy || app.dialogOpen)
					button.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
							ui.Icon(treeItemIcons["users"]).Style(s.Width(18), s.Height(18), s.NoShrink(true), s.TextColor(treeItemIconColors["users"]))
							ui.Text(role.Name).Style(s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0))
							label := app.localized("不可登录")
							if role.CanLogin {
								label = app.localized("可登录")
							}
							ui.Text(label).Style(s.Padding(4, 8), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
						})
					})
					button.OnClick(func() {
						defer app.refreshUI()
						workspace.postgresRoleSelected = role.Name
						workspace.postgresRoleDraft = role
						workspace.postgresRoleDetails = nil
						workspace.postgresRolePrivileges = make([]bool, len(postgresRoleWorkspacePrivileges(workspace)))
						app.loadPostgresRoleDetails(workspace)
					})
				}
			})
		})
	})
}

func (app *workbench) postgresRoleDetailPane(workspace *queryWorkspace) {
	c := ui.Current()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
		role, ok := selectedPostgresRole(workspace)
		if !ok {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				ui.Text(app.localized("选择一个角色查看属性和权限")).Style(s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Padding(10, 12), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Icon(treeItemIcons["users"]).Style(s.Width(20), s.Height(20), s.TextColor(treeItemIconColors["users"]))
			ui.Text(role.Name).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0))
			loginLabel := app.localized("不可登录")
			if role.CanLogin {
				loginLabel = app.localized("可登录")
			}
			ui.Text(loginLabel).Style(s.Padding(4, 8), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(6)).Children(func() {
			password := iconButton(app.localized("修改密码"), treeItemIcons["key"])
			password.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
			password.OnClick(func() {
				defer app.refreshUI()
				workspace.postgresRolePasswordOpen = !workspace.postgresRolePasswordOpen
				workspace.postgresRoleNewPassword = ""
			})
			loginTitle := "启用登录"
			loginIcon := actionIcons["check"]
			if role.CanLogin {
				loginTitle = "禁用登录"
				loginIcon = actionIcons["close"]
			}
			login := iconButton(app.localized(loginTitle), loginIcon)
			login.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
			login.OnClick(func() {
				defer app.refreshUI()
				app.togglePostgresRoleLogin(workspace, role)
			})
			remove := iconButton(app.localized("删除角色"), actionIcons["trash"])
			remove.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
			remove.OnClick(func() {
				defer app.refreshUI()
				app.dropPostgresRole(workspace, role)
			})
		})
		if workspace.postgresRolePasswordOpen {
			ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(6)).Children(func() {
				password := app.textInput(&workspace.postgresRoleNewPassword).Placeholder(app.localized("新密码")).Password(true).Style(s.Height(32), s.Grow(1)).Label(app.localized("新密码"))
				password.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				apply := iconPrimaryButton(app.localized("更新密码"), actionIcons["save"])
				apply.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				apply.OnClick(func() {
					defer app.refreshUI()
					app.changePostgresRolePassword(workspace)
				})
			})
		}
		ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(app.localized("角色属性")).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(3)
			apply := iconPrimaryButton(app.localized("应用属性变更"), actionIcons["save"])
			apply.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || !postgresRoleAttributesChanged(role, workspace.postgresRoleDraft))
			apply.OnClick(func() {
				defer app.refreshUI()
				app.updatePostgresRoleAttributes(workspace)
			})
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(220), s.Padding(8, 12)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				app.postgresRoleAttributeCheckbox(workspace, &workspace.postgresRoleDraft.CanLogin, "允许登录 (LOGIN)")
				app.postgresRoleAttributeCheckbox(workspace, &workspace.postgresRoleDraft.Superuser, "超级用户")
				app.postgresRoleAttributeCheckbox(workspace, &workspace.postgresRoleDraft.CreateDB, "允许创建数据库")
				app.postgresRoleAttributeCheckbox(workspace, &workspace.postgresRoleDraft.CreateRole, "允许创建角色")
				app.postgresRoleAttributeCheckbox(workspace, &workspace.postgresRoleDraft.Inherit, "继承成员角色权限 (INHERIT)")
				app.postgresRoleAttributeCheckbox(workspace, &workspace.postgresRoleDraft.Replication, "允许复制 (REPLICATION)")
				app.postgresRoleAttributeCheckbox(workspace, &workspace.postgresRoleDraft.BypassRLS, "绕过行级安全 (BYPASSRLS)")
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(app.localized("角色成员关系")).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(3)
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(6), s.Align(s.Center)).Children(func() {
			options := make([]string, 0, len(workspace.postgresRoles))
			for _, candidate := range workspace.postgresRoles {
				if candidate.Name != role.Name {
					options = append(options, candidate.Name)
				}
			}
			if !containsPostgresRole(workspace.postgresRoles, workspace.postgresRoleMemberRole) || workspace.postgresRoleMemberRole == role.Name {
				workspace.postgresRoleMemberRole = firstOtherPostgresRole(workspace.postgresRoles, role.Name)
			}
			selectRole := app.selectInput(&workspace.postgresRoleMemberRole, options).Label(app.localized("授予的成员角色")).Style(s.Grow(1))
			selectRole.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || len(options) == 0)
			admin := app.checkbox(&workspace.postgresRoleMemberAdmin, app.localized("管理员选项"))
			admin.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || workspace.postgresRoleMemberRevoke)
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(6)).Children(func() {
			grant := ui.Button(app.localized("授予成员角色")).Selected(!workspace.postgresRoleMemberRevoke)
			grant.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
			grant.OnClick(func() {
				defer app.refreshUI()
				workspace.postgresRoleMemberRevoke = false
			})
			revoke := ui.Button(app.localized("撤销成员角色")).Selected(workspace.postgresRoleMemberRevoke)
			revoke.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
			revoke.OnClick(func() {
				defer app.refreshUI()
				workspace.postgresRoleMemberRevoke = true
			})
			apply := iconPrimaryButton(app.localized("应用"), actionIcons["check"])
			apply.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || postgresRoleMembershipPreview(workspace) == "")
			apply.OnClick(func() {
				defer app.refreshUI()
				statement := postgresRoleMembershipPreview(workspace)
				app.runPostgresRoleMutation(workspace, statement, statement, "更新 PostgreSQL 角色成员关系", "已更新 PostgreSQL 角色成员关系。", nil)
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(app.localized("权限与成员关系")).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(3)
		})
		if workspace.postgresRoleDetailsLoading {
			ui.Row().Style(s.Padding(12), s.Gap(8)).Children(func() {
				ui.Spinner().Style(s.Width(16), s.Height(16)).Label(app.localized("正在读取角色权限…"))
				ui.Text(app.localized("正在读取角色权限…")).Style(s.TextColor(s.Palette.TextMuted))
			})
		}
		if workspace.postgresRoleDetailsError != "" {
			ui.Text(app.localized("读取角色权限失败：")+workspace.postgresRoleDetailsError).Style(s.Padding(12), s.TextColor(s.Palette.Warning))
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(10, 12)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				if len(workspace.postgresRoleDetails) == 0 && !workspace.postgresRoleDetailsLoading && workspace.postgresRoleDetailsError == "" {
					ui.Text(app.localized("当前数据库未发现有效授权或成员关系。")).Style(s.TextColor(s.Palette.TextMuted))
				}
				for _, detail := range workspace.postgresRoleDetails {
					ui.Text(detail).Style(s.Width(s.Fill), s.Padding(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Selectable()
				}
			})
		})
	})
}

func (app *workbench) postgresRoleAttributeCheckbox(workspace *queryWorkspace, value *bool, label string) {
	checkbox := app.checkbox(value, app.localized(label))
	checkbox.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
}

func (app *workbench) postgresRoleGrantPane(workspace *queryWorkspace) {
	c := ui.Current()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(250), s.Padding(12), s.Gap(8)).Children(func() {
		ui.Text(app.localized("权限编辑")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(3)
		ui.Text(app.localized("选择数据库、Schema 或表权限；授权和撤权会生成可确认的 SQL。 ")).Style(s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Gap(6)).Children(func() {
			database := ui.Button(app.localized("数据库")).Selected(workspace.postgresRoleGrantTargetType == "database")
			database.OnClick(func() {
				defer app.refreshUI()
				workspace.postgresRoleGrantTargetType = "database"
				workspace.postgresRolePrivileges = make([]bool, 3)
			})
			schema := ui.Button(app.localized("模式")).Selected(workspace.postgresRoleGrantTargetType == "schema")
			schema.OnClick(func() {
				defer app.refreshUI()
				workspace.postgresRoleGrantTargetType = "schema"
				workspace.postgresRolePrivileges = make([]bool, 2)
				if workspace.postgresRoleGrantSchema == "" && len(app.sqlNamespaces) > 0 {
					workspace.postgresRoleGrantSchema = app.sqlNamespaces[0]
				}
			})
			table := ui.Button(app.localized("表")).Selected(workspace.postgresRoleGrantTargetType == "table")
			table.OnClick(func() {
				defer app.refreshUI()
				workspace.postgresRoleGrantTargetType = "table"
				if workspace.postgresRoleGrantTable == "" && len(workspace.postgresRoleTableTargets) > 0 {
					workspace.postgresRoleGrantTable = workspace.postgresRoleTableTargets[0]
				}
				workspace.postgresRoleGrantTableKind = workspace.postgresRoleTableKinds[workspace.postgresRoleGrantTable]
				workspace.postgresRolePrivileges = make([]bool, len(postgresRoleWorkspacePrivileges(workspace)))
			})
		})
		if workspace.postgresRoleGrantTargetType == "schema" {
			if workspace.postgresRoleGrantSchema == "" && len(app.sqlNamespaces) > 0 {
				workspace.postgresRoleGrantSchema = app.sqlNamespaces[0]
			}
			selectSchema := app.selectInput(&workspace.postgresRoleGrantSchema, app.sqlNamespaces).Label(app.localized("目标 Schema"))
			selectSchema.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || len(app.sqlNamespaces) == 0)
		} else if workspace.postgresRoleGrantTargetType == "table" {
			if !containsString(workspace.postgresRoleTableTargets, workspace.postgresRoleGrantTable) && len(workspace.postgresRoleTableTargets) > 0 {
				workspace.postgresRoleGrantTable = workspace.postgresRoleTableTargets[0]
			}
			if kind := workspace.postgresRoleTableKinds[workspace.postgresRoleGrantTable]; kind != workspace.postgresRoleGrantTableKind {
				workspace.postgresRoleGrantTableKind = kind
				workspace.postgresRolePrivileges = make([]bool, len(postgresRoleWorkspacePrivileges(workspace)))
			}
			selectTable := app.selectInput(&workspace.postgresRoleGrantTable, workspace.postgresRoleTableTargets).Label(app.localized("目标表"))
			selectTable.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || len(workspace.postgresRoleTableTargets) == 0)
			selectTable.OnChange(func() {
				workspace.postgresRoleGrantTableKind = workspace.postgresRoleTableKinds[workspace.postgresRoleGrantTable]
				workspace.postgresRolePrivileges = make([]bool, len(postgresRoleWorkspacePrivileges(workspace)))
				app.refreshUI()
			})
		} else {
			ui.Text(app.localized("当前数据库")+" · "+workspace.postgresRoleDatabase).Style(s.Padding(8), s.TextColor(s.Palette.TextMuted))
		}
		ui.Row().Style(s.Gap(6)).Children(func() {
			grant := ui.Button(app.localized("授予")).Selected(!workspace.postgresRoleRevoke)
			grant.OnClick(func() {
				defer app.refreshUI()
				workspace.postgresRoleRevoke = false
			})
			revoke := ui.Button(app.localized("撤销")).Selected(workspace.postgresRoleRevoke)
			revoke.OnClick(func() {
				defer app.refreshUI()
				workspace.postgresRoleRevoke = true
				workspace.postgresRoleGrantOption = false
			})
		})
		privileges := postgresRoleWorkspacePrivileges(workspace)
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				for index, privilege := range privileges {
					if index >= len(workspace.postgresRolePrivileges) {
						workspace.postgresRolePrivileges = append(workspace.postgresRolePrivileges, make([]bool, len(privileges)-len(workspace.postgresRolePrivileges))...)
					}
					checkbox := app.checkbox(&workspace.postgresRolePrivileges[index], app.localized(privilege))
					checkbox.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				}
			})
		})
		if !workspace.postgresRoleRevoke {
			grantOption := app.checkbox(&workspace.postgresRoleGrantOption, app.localized("允许继续授权 (WITH GRANT OPTION)"))
			grantOption.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
		}
		preview := postgresRoleGrantPreview(workspace, workspace.postgresRoleDatabase, app.sqlNamespaces)
		if preview == "" {
			preview = app.localized("选择一个角色和至少一项权限以生成 SQL。")
		}
		ui.Text(preview).Style(s.Width(s.Fill), s.MinHeight(84), s.Padding(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Selectable()
		apply := iconPrimaryButton(app.localized("预览并应用"), actionIcons["check"])
		apply.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || preview == "" || selectedPostgresRoleIsEmpty(workspace))
		apply.OnClick(func() {
			defer app.refreshUI()
			statement := postgresRoleGrantPreview(workspace, workspace.postgresRoleDatabase, app.sqlNamespaces)
			app.runPostgresRoleMutation(workspace, statement, statement, "更新 PostgreSQL 角色权限", "已更新 PostgreSQL 角色权限。", func() {
				workspace.postgresRolePrivileges = make([]bool, len(postgresRoleWorkspacePrivileges(workspace)))
				workspace.postgresRoleGrantOption = false
			})
		})
	})
}

func selectedPostgresRoleIsEmpty(workspace *queryWorkspace) bool {
	_, ok := selectedPostgresRole(workspace)
	return !ok
}
