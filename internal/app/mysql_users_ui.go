package app

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (app *workbench) mysqlUserManagerWorkspace(workspace *queryWorkspace) {
	if !workspace.mysqlUserLoaded && !workspace.mysqlUserLoading {
		app.refreshMySQLUsers(workspace)
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(10, 14), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Icon(treeItemIcons["users"]).Style(s.Width(20), s.Height(20), s.TextColor(treeItemIconColors["users"]))
			ui.Text(app.localized("用户与权限")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(2)
			ui.Text(app.openedLabel).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
			refresh := iconButton(app.localized("刷新用户列表"), actionIcons["refresh"])
			refresh.Disabled(app.busy || app.dialogOpen || workspace.mysqlUserLoading)
			refresh.OnClick(func() {
				defer app.refreshUI()
				app.refreshMySQLAuth(workspace)
			})
			create := iconPrimaryButton(app.localized("新建用户"), actionIcons["add"])
			create.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || !workspace.mysqlUserSQLModeKnown)
			create.OnClick(func() {
				defer app.refreshUI()
				workspace.mysqlUserCreateOpen = !workspace.mysqlUserCreateOpen
				workspace.mysqlUserDraftName = ""
				workspace.mysqlUserDraftHost = "%"
				workspace.mysqlUserDraftPassword = ""
			})
		})
		if workspace.mysqlUserLoading {
			ui.Row().Style(s.Width(s.Fill), s.Padding(10, 14), s.Gap(8)).Children(func() {
				ui.Spinner().Style(s.Width(16), s.Height(16)).Label(app.localized("正在读取 MySQL 用户…"))
				ui.Text(app.localized("正在读取 MySQL 用户…")).Style(s.TextColor(s.Palette.TextMuted))
			})
		}
		if workspace.mysqlUserError != "" {
			ui.Text(app.localized("读取 MySQL 用户失败：")+workspace.mysqlUserError).Style(s.Padding(10, 14), s.TextColor(s.Palette.Danger))
		}
		app.splitHorizontal(&workspace.mysqlUserListWidth, func() {
			app.mysqlUserListPane(workspace)
		}, func() {
			app.splitHorizontal(&workspace.mysqlUserEditorWidth, func() {
				app.mysqlUserDetailPane(workspace)
			}, func() {
				app.mysqlUserGrantPane(workspace)
			}).Style(s.Grow(1))
		}).Style(s.Grow(1))
	})
}

func (app *workbench) mysqlUserListPane(workspace *queryWorkspace) {
	c := ui.Current()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(8), s.Gap(6), s.Align(s.Center)).Children(func() {
			search := app.textInput(&workspace.mysqlUserSearch).
				Placeholder(app.localized("搜索用户或 Host")).Style(s.Height(34), s.Padding(2, 8), s.Grow(1)).Label(app.localized("搜索用户或 Host"))
			search.Disabled(app.busy || app.dialogOpen)
			search.OnChange(func() { app.refreshUI() })
			ui.Textf(app.localized("%d 个用户"), len(workspace.mysqlUsers)).Style(s.TextColor(s.Palette.TextMuted))
		})
		if workspace.mysqlUserCreateOpen {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(6), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Children(func() {
				ui.Text(app.localized("新建 MySQL 用户")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(3)
				name := app.textInput(&workspace.mysqlUserDraftName).Placeholder(app.localized("用户名")).Style(s.Height(32)).Label(app.localized("用户名"))
				name.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || !workspace.mysqlUserSQLModeKnown)
				host := app.textInput(&workspace.mysqlUserDraftHost).Placeholder("%").Style(s.Height(32)).Label(app.localized("主机"))
				host.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || !workspace.mysqlUserSQLModeKnown)
				password := app.textInput(&workspace.mysqlUserDraftPassword).Placeholder(app.localized("密码")).Password(true).Style(s.Height(32)).Label(app.localized("密码"))
				password.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || !workspace.mysqlUserSQLModeKnown)
				ui.Row().Style(s.Gap(6)).Children(func() {
					create := iconPrimaryButton(app.localized("创建用户"), actionIcons["save"])
					create.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || !workspace.mysqlUserSQLModeKnown)
					create.OnClick(func() {
						defer app.refreshUI()
						app.createMySQLUser(workspace)
					})
					cancel := iconButton(app.localized("取消"), actionIcons["close"])
					cancel.OnClick(func() {
						defer app.refreshUI()
						clearMySQLUserSecret(&workspace.mysqlUserDraftPassword)
						workspace.mysqlUserCreateOpen = false
					})
				})
			})
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(4, 6), s.Gap(2)).Children(func() {
				filter := strings.ToLower(strings.TrimSpace(workspace.mysqlUserSearch))
				for _, account := range workspace.mysqlUsers {
					if filter != "" && !strings.Contains(strings.ToLower(account.Name+"@"+account.Host+" "+account.Plugin), filter) {
						continue
					}
					account := account
					button := ui.Button("").Style(s.Width(s.Fill), s.Padding(8)).Selected(account.key() == workspace.mysqlUserSelected)
					button.Disabled(app.busy || app.dialogOpen)
					button.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
							ui.Icon(treeItemIcons["users"]).Style(s.Width(18), s.Height(18), s.NoShrink(true), s.TextColor(treeItemIconColors["users"]))
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
								ui.Text(account.Name+"@"+account.Host).Style(s.SingleLine(true), s.Ellipsis("…"))
								ui.Text(account.Plugin).Style(s.SingleLine(true), s.Ellipsis("…"), s.TextColor(s.Palette.TextMuted), s.FontSize(c.Theme().FontSize-1))
							})
							if account.Locked {
								ui.Text(app.localized("已锁定")).Style(s.TextColor(s.Palette.Warning))
							}
						})
					})
					button.OnClick(func() {
						defer app.refreshUI()
						workspace.mysqlUserSelected = account.key()
						workspace.mysqlUserGrants = nil
						workspace.mysqlUserGrantsError = ""
						app.loadMySQLUserGrants(workspace)
					})
				}
			})
		})
	})
}

func (app *workbench) mysqlUserDetailPane(workspace *queryWorkspace) {
	c := ui.Current()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
		account, ok := selectedMySQLAccount(workspace)
		if !ok {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				ui.Text(app.localized("选择一个用户查看授权")).Style(s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Padding(10, 12), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Icon(treeItemIcons["users"]).Style(s.Width(20), s.Height(20), s.TextColor(treeItemIconColors["users"]))
			ui.Text(account.Name+"@"+account.Host).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0))
			ui.Text(account.Plugin).Style(s.Padding(4, 8), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(6)).Children(func() {
			password := iconButton(app.localized("修改密码"), treeItemIcons["key"])
			password.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || !workspace.mysqlUserSQLModeKnown)
			password.OnClick(func() {
				defer app.refreshUI()
				workspace.mysqlUserPasswordOpen = !workspace.mysqlUserPasswordOpen
				workspace.mysqlUserNewPassword = ""
				workspace.mysqlUserHostOpen = false
			})
			host := iconButton(app.localized("修改主机"), actionIcons["edit"])
			host.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || !workspace.mysqlUserSQLModeKnown)
			host.OnClick(func() {
				defer app.refreshUI()
				workspace.mysqlUserHostOpen = !workspace.mysqlUserHostOpen
				workspace.mysqlUserNewHost = account.Host
				workspace.mysqlUserPasswordOpen = false
			})
			if workspace.mysqlUserLockSupported {
				label, icon := "锁定用户", actionIcons["close"]
				if account.Locked {
					label, icon = "解锁用户", actionIcons["check"]
				}
				lock := iconButton(app.localized(label), icon)
				lock.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || !workspace.mysqlUserSQLModeKnown)
				lock.OnClick(func() {
					defer app.refreshUI()
					app.toggleMySQLUserLock(workspace, account)
				})
			}
			remove := iconButton(app.localized("删除用户"), actionIcons["trash"])
			remove.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || !workspace.mysqlUserSQLModeKnown)
			remove.OnClick(func() {
				app.deleteMySQLUser(workspace, account)
			})
		})
		if workspace.mysqlUserPasswordOpen {
			ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(6)).Children(func() {
				password := app.textInput(&workspace.mysqlUserNewPassword).Placeholder(app.localized("新密码")).Password(true).Style(s.Height(32), s.Grow(1)).Label(app.localized("新密码"))
				password.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || !workspace.mysqlUserSQLModeKnown)
				apply := iconPrimaryButton(app.localized("更新密码"), actionIcons["save"])
				apply.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || !workspace.mysqlUserSQLModeKnown)
				apply.OnClick(func() {
					app.changeMySQLUserPassword(workspace, account)
					app.refreshUI()
				})
			})
		}
		if workspace.mysqlUserHostOpen {
			ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(6)).Children(func() {
				host := app.textInput(&workspace.mysqlUserNewHost).Placeholder(app.localized("主机")).Style(s.Height(32), s.Grow(1)).Label(app.localized("主机"))
				host.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || !workspace.mysqlUserSQLModeKnown)
				apply := iconPrimaryButton(app.localized("更新主机"), actionIcons["save"])
				apply.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || !workspace.mysqlUserSQLModeKnown)
				apply.OnClick(func() {
					defer app.refreshUI()
					app.changeMySQLUserHost(workspace, account)
				})
			})
		}
		ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Icon(treeItemIcons["trigger"]).Style(s.Width(18), s.Height(18), s.TextColor(treeItemIconColors["trigger"]))
			ui.Text(app.localized("授权")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(3)
			ui.Textf(app.localized("%d 条授权语句"), len(workspace.mysqlUserGrants)).Style(s.TextColor(s.Palette.TextMuted), s.Grow(1))
		})
		if workspace.mysqlUserGrantsLoading {
			ui.Row().Style(s.Padding(12), s.Gap(8)).Children(func() {
				ui.Spinner().Style(s.Width(16), s.Height(16)).Label(app.localized("正在读取授权…"))
				ui.Text(app.localized("正在读取授权…")).Style(s.TextColor(s.Palette.TextMuted))
			})
		}
		if workspace.mysqlUserGrantsError != "" {
			ui.Text(app.localized("读取授权失败：")+workspace.mysqlUserGrantsError).Style(s.Padding(12), s.TextColor(s.Palette.Warning))
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(10, 12)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				for _, grant := range workspace.mysqlUserGrants {
					ui.Text(grant).Style(s.Width(s.Fill), s.Padding(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Selectable()
				}
			})
		})
	})
}

func (app *workbench) mysqlUserGrantPane(workspace *queryWorkspace) {
	c := ui.Current()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(250), s.Padding(12), s.Gap(8)).Children(func() {
		ui.Text(app.localized("权限编辑")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(3)
		ui.Text(app.localized("选择数据库和权限；授权会追加，不会回收该用户已有的权限。")).Style(s.TextColor(s.Palette.TextMuted))
		selectLabel := app.localized("选择数据库范围")
		globalLabel := app.localized("全局 (*.*)")
		databaseOptions := []string{selectLabel}
		displayToScope := map[string]string{selectLabel: mysqlNoGrantScope}
		scopeToDisplay := map[string]string{mysqlNoGrantScope: selectLabel}
		for _, namespace := range app.sqlNamespaces {
			display := namespace
			if _, exists := displayToScope[display]; exists {
				display = app.localized("数据库") + " · " + namespace
				for suffix := 2; ; suffix++ {
					if _, exists := displayToScope[display]; !exists {
						break
					}
					display = fmt.Sprintf("%s · %d", app.localized("数据库")+" · "+namespace, suffix)
				}
			}
			databaseOptions = append(databaseOptions, display)
			displayToScope[display] = namespace
			scopeToDisplay[namespace] = display
		}
		if _, exists := displayToScope[globalLabel]; exists {
			globalLabel = app.localized("全局") + " (*.*)"
			for suffix := 2; ; suffix++ {
				if _, exists := displayToScope[globalLabel]; !exists {
					break
				}
				globalLabel = fmt.Sprintf("%s (*.*) · %d", app.localized("全局"), suffix)
			}
		}
		databaseOptions = append(databaseOptions, globalLabel)
		displayToScope[globalLabel] = mysqlGlobalGrantScope
		scopeToDisplay[mysqlGlobalGrantScope] = globalLabel
		if workspace.mysqlUserGrantDatabase == "" {
			if workspace.queryNamespace != "" {
				workspace.mysqlUserGrantDatabase = workspace.queryNamespace
			} else if len(app.sqlNamespaces) > 0 {
				workspace.mysqlUserGrantDatabase = app.sqlNamespaces[0]
			}
		}
		legacyGlobalScope := workspace.mysqlUserGrantDatabase == "全局 (*.*)" || workspace.mysqlUserGrantDatabase == "Global (*.*)"
		if legacyGlobalScope && !containsString(app.sqlNamespaces, workspace.mysqlUserGrantDatabase) {
			workspace.mysqlUserGrantDatabase = mysqlGlobalGrantScope
		}
		if workspace.mysqlUserGrantDatabase == "" {
			workspace.mysqlUserGrantDatabase = mysqlNoGrantScope
		}
		databaseSelection, ok := scopeToDisplay[workspace.mysqlUserGrantDatabase]
		if !ok {
			if len(app.sqlNamespaces) > 0 {
				workspace.mysqlUserGrantDatabase = app.sqlNamespaces[0]
				databaseSelection = scopeToDisplay[workspace.mysqlUserGrantDatabase]
			} else {
				workspace.mysqlUserGrantDatabase = mysqlNoGrantScope
				databaseSelection = selectLabel
			}
		}
		databaseSelectionSig := ui.NewSignal(databaseSelection)
		selectDB := ui.Select(databaseSelectionSig, databaseOptions).Label(app.localized("数据库范围"))
		selectDB.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
		selectDB.OnChange(func() {
			workspace.mysqlUserGrantDatabase = displayToScope[databaseSelectionSig.Peek()]
			app.refreshUI()
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				for index, privilege := range mysqlDatabasePrivileges {
					if index >= len(workspace.mysqlUserPrivileges) {
						workspace.mysqlUserPrivileges = append(workspace.mysqlUserPrivileges, make([]bool, len(mysqlDatabasePrivileges)-len(workspace.mysqlUserPrivileges))...)
					}
					checkbox := app.checkbox(&workspace.mysqlUserPrivileges[index], app.localized(privilege))
					checkbox.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				}
			})
		})
		grantOption := app.checkbox(&workspace.mysqlUserGrantOption, app.localized("允许继续授权 (WITH GRANT OPTION)"))
		grantOption.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
		ui.Text(app.localized("仅对授权语句生效，撤权时不生效。")).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(c.Theme().FontSize-1))
		preview := mysqlGrantPreview(workspace)
		if preview == "" {
			preview = app.localized("选择一个用户、数据库和至少一项权限以生成授权语句。")
		}
		ui.Text(preview).Style(s.Width(s.Fill), s.MinHeight(84), s.Padding(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Selectable()
		apply := iconPrimaryButton(app.localized("预览并授权"), actionIcons["check"])
		apply.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || !workspace.mysqlUserSQLModeKnown || preview == "" || len(workspace.mysqlUserSelected) == 0 || !mysqlUserHasSelectedPrivileges(workspace))
		apply.OnClick(func() {
			defer app.refreshUI()
			_, ok := selectedMySQLAccount(workspace)
			if ok {
				statement := mysqlGrantPreview(workspace)
				app.runMySQLUserMutationAfter(workspace, statement, statement, "授权 MySQL 用户", "已更新 MySQL 用户授权。", func() {
					workspace.mysqlUserPrivileges = make([]bool, len(mysqlDatabasePrivileges))
					workspace.mysqlUserGrantOption = false
				})
			}
		})
	})
}

func selectedMySQLAccount(workspace *queryWorkspace) (mysqlUserAccount, bool) {
	if workspace == nil {
		return mysqlUserAccount{}, false
	}
	for _, account := range workspace.mysqlUsers {
		if account.key() == workspace.mysqlUserSelected {
			return account, true
		}
	}
	return mysqlUserAccount{}, false
}

func mysqlUserHasSelectedPrivileges(workspace *queryWorkspace) bool {
	for _, selected := range workspace.mysqlUserPrivileges {
		if selected {
			return true
		}
	}
	return false
}

func mysqlGrantPreview(workspace *queryWorkspace) string {
	account, ok := selectedMySQLAccount(workspace)
	if !ok {
		return ""
	}
	var privileges []string
	for index, privilege := range mysqlDatabasePrivileges {
		if index < len(workspace.mysqlUserPrivileges) && workspace.mysqlUserPrivileges[index] {
			privileges = append(privileges, privilege)
		}
	}
	if len(privileges) == 0 {
		return ""
	}
	target := ""
	if workspace.mysqlUserGrantDatabase == mysqlGlobalGrantScope {
		target = "*.*"
	} else if workspace.mysqlUserGrantDatabase != "" {
		target = mysqlSQLIdentifier(workspace.mysqlUserGrantDatabase) + ".*"
	}
	if target == "" {
		return ""
	}
	statement := "GRANT " + strings.Join(privileges, ", ") + " ON " + target + " TO " + mysqlAccountSQL(account, workspace.mysqlUserSQLMode)
	if workspace.mysqlUserGrantOption {
		statement += " WITH GRANT OPTION"
	}
	return statement + ";"
}

func (app *workbench) toggleMySQLUserLock(workspace *queryWorkspace, account mysqlUserAccount) {
	verb, state := "LOCK", "锁定"
	if account.Locked {
		verb, state = "UNLOCK", "解锁"
	}
	statement := "ALTER USER " + mysqlAccountSQL(account, workspace.mysqlUserSQLMode) + " ACCOUNT " + verb
	app.runMySQLUserMutation(workspace, statement, statement+";", state+" MySQL 用户", "已"+state+" MySQL 用户。")
}

func (app *workbench) deleteMySQLUser(workspace *queryWorkspace, account mysqlUserAccount) {
	statement := "DROP USER " + mysqlAccountSQL(account, workspace.mysqlUserSQLMode)
	app.runMySQLUserMutation(workspace, statement, statement+";", "删除 MySQL 用户", "已删除 MySQL 用户。")
}

func (app *workbench) changeMySQLUserHost(workspace *queryWorkspace, account mysqlUserAccount) {
	newHost := strings.TrimSpace(workspace.mysqlUserNewHost)
	if newHost == "" || strings.ContainsAny(newHost, "\x00\r\n") {
		app.status = app.localized("Host 不能为空，且不能包含换行符。")
		return
	}
	newAccount := mysqlUserAccount{Name: account.Name, Host: newHost}
	statement := "RENAME USER " + mysqlAccountSQL(account, workspace.mysqlUserSQLMode) + " TO " + mysqlAccountSQL(newAccount, workspace.mysqlUserSQLMode)
	app.runMySQLUserMutationAfter(workspace, statement, statement+";", "修改 MySQL 用户 Host", "已修改 MySQL 用户 Host。", func() {
		workspace.mysqlUserSelected = newAccount.key()
		workspace.mysqlUserHostOpen = false
	})
}

func clearMySQLUserSecret(value *string) {
	if value == nil {
		return
	}
	*value = ""
}
