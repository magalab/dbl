package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/connection"
)

func (app *workbench) etcdAuthWorkspace() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(app.localized("访问控制")).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(2)
			status := app.localized("认证状态未知")
			if app.etcdAuthOverview.Enabled {
				status = app.localized("认证已启用")
			} else if app.etcdAuthOverview.StatusError == "" {
				status = app.localized("认证未启用")
			}
			ui.Text(status).Style(s.TextColor(s.Palette.TextMuted))
			refresh := iconButton(app.localized("刷新用户与角色"), actionIcons["refresh"])
			refresh.Disabled(app.etcdAuthLoading || app.busy || app.dialogOpen)
			refresh.OnClick(func() {
				defer app.refreshUI()
				app.refreshEtcdAuth()
			})
			authLabel, authIcon := "启用认证", actionIcons["check"]
			if app.etcdAuthOverview.Enabled {
				authLabel, authIcon = "关闭认证", actionIcons["close"]
			}
			auth := iconButton(app.localized(authLabel), authIcon)
			auth.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || app.etcdAuthOverview.StatusError != "")
			auth.OnClick(func() {
				defer app.refreshUI()
				app.toggleEtcdAuth(!app.etcdAuthOverview.Enabled)
			})
		})
		if app.etcdAuthLoading {
			ui.Text(app.localized("正在读取 etcd 用户和角色…")).Style(s.TextColor(s.Palette.TextMuted), s.Padding(12, 12))
			return
		}
		if app.etcdAuthError != "" {
			ui.Text(app.localized("读取用户与角色失败：")+app.etcdAuthError).Style(s.TextColor(s.Palette.Danger), s.Padding(12, 12))
			return
		}
		if app.etcdAuthOverview.StatusError != "" {
			ui.Text(app.localized("读取认证状态失败：")+app.etcdAuthOverview.StatusError).Style(s.TextColor(s.Palette.Warning), s.Padding(8, 12))
		}
		ui.Row().Style(s.Padding(0, 12), s.Gap(6)).Children(func() {
			users := ui.Button(app.localized("用户")).Selected(app.etcdAuthTab != "roles")
			users.OnClick(func() {
				defer app.refreshUI()
				app.etcdAuthTab = "users"
			})
			roles := ui.Button(app.localized("角色")).Selected(app.etcdAuthTab == "roles")
			roles.OnClick(func() {
				defer app.refreshUI()
				app.etcdAuthTab = "roles"
			})
		})
		if app.etcdAuthTab == "roles" {
			app.splitHorizontal(&app.etcdPaneWidth, func() { app.etcdRoleListPane() }, func() { app.etcdRoleDetailPane() }).Style(s.Grow(1))
		} else {
			app.splitHorizontal(&app.etcdPaneWidth, func() { app.etcdUserListPane() }, func() { app.etcdUserDetailPane() }).Style(s.Grow(1))
		}
	})
}

func (app *workbench) etcdUserListPane() {
	c := ui.Current()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0)).Label(app.localized("etcd 用户列表")).Children(func() {
		ui.Row().Style(s.Padding(8, 8), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Textf(app.localized("%d 个用户"), len(app.etcdAuthOverview.Users)).Style(s.TextColor(s.Palette.TextMuted), s.Grow(1))
			add := iconButton(app.localized("新建 etcd 用户"), actionIcons["add"])
			add.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
			add.OnClick(func() {
				defer app.refreshUI()
				app.etcdCreateUserOpen = !app.etcdCreateUserOpen
				app.etcdNewUsername, app.etcdNewPassword = "", ""
			})
		})
		if app.etcdAuthOverview.UsersError != "" {
			ui.Text(app.localized("读取用户失败：")+app.etcdAuthOverview.UsersError).Style(s.TextColor(s.Palette.Warning), s.Padding(8, 8))
		}
		if app.etcdCreateUserOpen {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(5), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Children(func() {
				name := app.textInput(&app.etcdNewUsername).Placeholder(app.localized("用户名")).Style(s.Height(32)).Label(app.localized("用户名"))
				name.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				password := app.textInput(&app.etcdNewPassword).Placeholder(app.localized("密码")).Password(true).Style(s.Height(32)).Label(app.localized("密码"))
				password.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				ui.Row().Style(s.Gap(5)).Children(func() {
					create := iconPrimaryButton(app.localized("创建用户"), actionIcons["save"])
					create.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
					create.OnClick(func() {
						defer app.refreshUI()
						app.createEtcdUser()
					})
					cancel := iconButton(app.localized("取消"), actionIcons["close"])
					cancel.OnClick(func() {
						defer app.refreshUI()
						app.etcdCreateUserOpen = false
						app.etcdNewPassword = ""
					})
				})
			})
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(4, 6), s.Gap(2)).Children(func() {
				for _, name := range app.etcdAuthOverview.Users {
					name := name
					button := ui.Button(name).Style(s.Width(s.Fill), s.Padding(7, 8)).Selected(name == app.etcdSelectedUser)
					button.Disabled(app.busy || app.dialogOpen)
					button.OnClick(func() {
						defer app.refreshUI()
						app.etcdSelectedUser, app.etcdUserDetails = name, connection.EtcdUser{}
						app.loadEtcdUserDetails(name)
					})
				}
			})
		})
	})
}

func (app *workbench) etcdUserDetailPane() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14), s.Gap(8)).Children(func() {
		name := app.etcdSelectedUser
		if name == "" {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				ui.Text(app.localized("选择一个用户查看角色和操作")).Style(s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(name).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(2)
			remove := iconButton(app.localized("删除用户"), actionIcons["trash"])
			remove.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
			remove.OnClick(func() {
				defer app.refreshUI()
				app.deleteEtcdUser(name)
			})
		})
		if app.etcdUserDetails.Name == "" {
			ui.Text(app.localized("正在读取用户详情…")).Style(s.TextColor(s.Palette.TextMuted))
			return
		}
		ui.Text(app.localized("已授予角色")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(3)
		if len(app.etcdUserDetails.Roles) == 0 {
			ui.Text(app.localized("此用户尚未关联角色。 ")).Style(s.TextColor(s.Palette.TextMuted))
		}
		for _, role := range app.etcdUserDetails.Roles {
			role := role
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Icon(treeItemIcons["key"]).Style(s.Width(16), s.Height(16), s.TextColor(treeItemIconColors["key"]))
				ui.Text(role).Style(s.Grow(1))
				remove := iconButton(app.localized("撤销角色"), actionIcons["close"])
				remove.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				remove.OnClick(func() {
					defer app.refreshUI()
					app.revokeEtcdUserRole(name, role)
				})
			})
		}
		if !app.openedReadOnly {
			if app.etcdGrantRoleOpen {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					role := app.selectInput(&app.etcdGrantRoleName, app.etcdAuthOverview.Roles).Label(app.localized("角色")).Style(s.Grow(1))
					role.Disabled(app.busy || app.dialogOpen)
					grant := iconButton(app.localized("授予角色"), actionIcons["check"])
					grant.Disabled(app.busy || app.dialogOpen || app.etcdGrantRoleName == "")
					grant.OnClick(func() {
						defer app.refreshUI()
						app.grantEtcdUserRole(name)
					})
					cancel := iconButton(app.localized("取消"), actionIcons["close"])
					cancel.OnClick(func() {
						defer app.refreshUI()
						app.etcdGrantRoleOpen = false
					})
				})
			} else {
				grant := iconButton(app.localized("关联角色"), actionIcons["add"])
				grant.Disabled(app.busy || app.dialogOpen || len(app.etcdAuthOverview.Roles) == 0)
				grant.OnClick(func() {
					defer app.refreshUI()
					app.etcdGrantRoleOpen = true
				})
			}
			ui.Text(app.localized("修改密码")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(3)
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				password := app.textInput(&app.etcdChangePassword).Password(true).Placeholder(app.localized("新密码")).Label(app.localized("新密码")).Style(s.Grow(1))
				password.Disabled(app.busy || app.dialogOpen)
				change := iconButton(app.localized("修改密码"), actionIcons["save"])
				change.Disabled(app.busy || app.dialogOpen || app.etcdChangePassword == "")
				change.OnClick(func() {
					defer app.refreshUI()
					app.changeEtcdUserPassword()
				})
			})
		}
	})
}

func (app *workbench) etcdRoleListPane() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0)).Label(app.localized("etcd 角色列表")).Children(func() {
		ui.Row().Style(s.Padding(8, 8), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Textf(app.localized("%d 个角色"), len(app.etcdAuthOverview.Roles)).Style(s.TextColor(s.Palette.TextMuted), s.Grow(1))
			add := iconButton(app.localized("新建 etcd 角色"), actionIcons["add"])
			add.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
			add.OnClick(func() {
				defer app.refreshUI()
				app.etcdCreateRoleOpen = !app.etcdCreateRoleOpen
				app.etcdNewRole = ""
			})
		})
		if app.etcdAuthOverview.RolesError != "" {
			ui.Text(app.localized("读取角色失败：")+app.etcdAuthOverview.RolesError).Style(s.TextColor(s.Palette.Warning), s.Padding(8, 8))
		}
		if app.etcdCreateRoleOpen {
			ui.Row().Style(s.Width(s.Fill), s.Padding(8), s.Gap(5)).Children(func() {
				name := app.textInput(&app.etcdNewRole).Placeholder(app.localized("角色名称")).Style(s.Height(32), s.Grow(1)).Label(app.localized("角色名称"))
				name.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				create := iconButton(app.localized("创建角色"), actionIcons["save"])
				create.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				create.OnClick(func() {
					defer app.refreshUI()
					app.createEtcdRole()
				})
			})
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(4, 6), s.Gap(2)).Children(func() {
				for _, name := range app.etcdAuthOverview.Roles {
					name := name
					button := ui.Button(name).Style(s.Width(s.Fill), s.Padding(7, 8)).Selected(name == app.etcdSelectedRole)
					button.Disabled(app.busy || app.dialogOpen)
					button.OnClick(func() {
						defer app.refreshUI()
						app.etcdSelectedRole, app.etcdRoleDetails = name, connection.EtcdRole{}
						app.loadEtcdRoleDetails(name)
					})
				}
			})
		})
	})
}

func (app *workbench) etcdRoleDetailPane() {
	c := ui.Current()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14), s.Gap(8)).Children(func() {
		name := app.etcdSelectedRole
		if name == "" {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				ui.Text(app.localized("选择一个角色查看权限")).Style(s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(name).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(2)
			remove := iconButton(app.localized("删除角色"), actionIcons["trash"])
			remove.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || name == "root")
			remove.OnClick(func() {
				defer app.refreshUI()
				app.deleteEtcdRole(name)
			})
		})
		if app.etcdRoleDetails.Name == "" {
			ui.Text(app.localized("正在读取角色详情…")).Style(s.TextColor(s.Palette.TextMuted))
			return
		}
		ui.Text(app.localized("键权限")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(3)
		if len(app.etcdRoleDetails.Permissions) == 0 {
			ui.Text(app.localized("此角色没有显式键权限。 ")).Style(s.TextColor(s.Palette.TextMuted))
		}
		for _, permission := range app.etcdRoleDetails.Permissions {
			permission := permission
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(permission.Type).Style(s.FontWeight(s.Bold))
				rangeLabel := permission.Key
				if permission.RangeEnd == "\x00" {
					rangeLabel = app.localized("所有键")
				} else if permission.RangeEnd != "" {
					rangeLabel += " … < " + strings.ReplaceAll(permission.RangeEnd, "\x00", "\\x00")
				}
				ui.Text(rangeLabel).Style(s.Grow(1), s.SingleLine(true)).Tooltip(rangeLabel)
				remove := iconButton(app.localized("撤销键权限"), actionIcons["close"])
				remove.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				remove.OnClick(func() {
					defer app.refreshUI()
					app.revokeEtcdRolePermission(name, permission)
				})
			})
		}
		if app.openedReadOnly {
			return
		}
		if !app.etcdGrantPermissionOpen {
			grant := iconButton(app.localized("添加键权限"), actionIcons["add"])
			grant.Disabled(app.busy || app.dialogOpen)
			grant.OnClick(func() {
				defer app.refreshUI()
				app.etcdGrantPermissionOpen = true
				app.etcdPermissionScope = "exact"
				app.etcdPermissionType = "READWRITE"
			})
			return
		}
		ui.Column().Style(s.Width(s.Fill), s.Padding(10), s.Gap(6), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Children(func() {
			scopeOptions := []string{app.localized("精确键"), app.localized("键前缀"), app.localized("所有键")}
			scopeChoice := scopeOptions[0]
			switch app.etcdPermissionScope {
			case "prefix":
				scopeChoice = scopeOptions[1]
			case "all":
				scopeChoice = scopeOptions[2]
			}
			scopeChoiceSig := ui.NewSignal(scopeChoice)
			ui.Row().Style(s.Gap(6)).Children(func() {
				selectScope := ui.Select(scopeChoiceSig, scopeOptions).Label(app.localized("范围")).Style(s.Width(150))
				selectScope.Disabled(app.busy || app.dialogOpen)
				selectScope.OnChange(func() {
					chosen := scopeChoiceSig.Peek()
					if chosen == scopeOptions[1] {
						app.etcdPermissionScope = "prefix"
					} else if chosen == scopeOptions[2] {
						app.etcdPermissionScope = "all"
					} else {
						app.etcdPermissionScope = "exact"
					}
					app.refreshUI()
				})
				key := app.textInput(&app.etcdPermissionKey).Placeholder(app.localized("键或前缀")).Label(app.localized("键或前缀")).Style(s.Grow(1))
				key.Disabled(app.busy || app.dialogOpen || app.etcdPermissionScope == "all")
				permission := app.selectInput(&app.etcdPermissionType, []string{"READ", "WRITE", "READWRITE"}).Label(app.localized("权限")).Style(s.Width(150))
				permission.Disabled(app.busy || app.dialogOpen)
			})
			ui.Row().Style(s.Gap(6)).Children(func() {
				grant := iconPrimaryButton(app.localized("授予权限"), actionIcons["check"])
				grant.Disabled(app.busy || app.dialogOpen || (scopeChoice != "所有键" && strings.TrimSpace(app.etcdPermissionKey) == ""))
				grant.OnClick(func() {
					defer app.refreshUI()
					app.grantEtcdRolePermission()
				})
				cancel := iconButton(app.localized("取消"), actionIcons["close"])
				cancel.OnClick(func() {
					defer app.refreshUI()
					app.etcdGrantPermissionOpen = false
				})
			})
		})
	})
}
