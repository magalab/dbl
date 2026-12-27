package app

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/credentials"
	"github.com/magalab/dbl/internal/databaseicons"
	"github.com/magalab/dbl/internal/preferences"
	"github.com/magalab/dbl/internal/sqlite"
	"github.com/magalab/dbl/internal/sqliteuri"
)

func (app *workbench) chooseSQLiteFile() {
	if app.busy || app.exporting || app.dialogOpen {
		return
	}
	app.dialogOpen = true
	app.status = app.localized("请选择要打开的 SQLite 文件…")
	defaultPath := app.path
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:       "打开 SQLite 文件",
			DefaultPath: defaultPath,
		})
		app.updateUI(func() {
			app.dialogOpen = false
			if err != nil {
				app.reportError("文件选择失败", err)
				return
			}
			if len(paths) == 0 {
				app.status = app.localized("已取消选择文件。")
				return
			}
			app.path = paths[0]
			access := sqlite.ReadWriteExisting
			if app.readOnlyMode {
				access = sqlite.ReadOnly
			}
			app.openSQLite(access)
		})
	}()
}

func (app *workbench) chooseSQLiteProfileFile() {
	if app.busy || app.exporting || app.dialogOpen {
		return
	}
	app.dialogOpen = true
	app.status = app.localized("请选择连接配置使用的 SQLite 文件…")
	defaultPath := app.path
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:       "选择 SQLite 连接文件",
			DefaultPath: defaultPath,
			Filters:     []mygo.FileFilter{{Name: "SQLite", Extensions: []string{"db", "sqlite", "sqlite3"}}},
		})
		app.updateUI(func() {
			app.dialogOpen = false
			if err != nil {
				app.reportError("选择 SQLite 连接文件失败", err)
				return
			}
			if len(paths) == 0 {
				app.status = app.localized("已取消选择 SQLite 文件。")
				return
			}
			app.path = paths[0]
			app.status = app.localized("已选择 SQLite 连接文件；保存配置后可测试或打开。")
		})
	}()
}

func (app *workbench) chooseNewSQLiteProfileFile() {
	if app.busy || app.exporting || app.dialogOpen || app.profileDriver != preferences.DriverSQLite {
		return
	}
	app.dialogOpen = true
	app.status = app.localized("请选择新 SQLite 文件的位置…")
	defaultPath := sqliteuri.SuggestNewFilePath(app.path)
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       "新建 SQLite 文件",
			DefaultPath: defaultPath,
			Filters:     []mygo.FileFilter{{Name: "SQLite", Extensions: []string{"db", "sqlite", "sqlite3"}}},
		})
		if err != nil {
			app.updateUI(func() {
				app.dialogOpen = false
				app.reportError("新建 SQLite 文件失败", err)
			})
			return
		}
		if path == "" {
			app.updateUI(func() {
				app.dialogOpen = false
				app.status = app.localized("已取消新建文件。")
			})
			return
		}
		ctx, cancel := app.withTaskTimeout(10 * time.Second)
		store, err := sqlite.Open(ctx, path, sqlite.CreateNew)
		if err == nil {
			err = store.Close()
		}
		cancel()
		app.updateUI(func() {
			app.dialogOpen = false
			if err != nil {
				app.reportError("新建 SQLite 文件失败", err)
				return
			}
			app.path = path
			app.status = app.localized("SQLite 文件已创建。")
		})
	}()
}

func (app *workbench) chooseEtcdTLSFile(clientCertificate bool) {
	if app.busy || app.exporting || app.dialogOpen || app.profileDriver == preferences.DriverSQLite {
		return
	}
	app.dialogOpen = true
	label := app.localized("客户端证书")
	if !clientCertificate {
		label = app.localized("客户端私钥")
	}
	driverLabel := welcomeDriverLabel(app.profileDriver)
	app.status = fmt.Sprintf(app.localized("请选择 %s %s PEM 文件…"), driverLabel, label)
	title := fmt.Sprintf(app.localized("选择 %s %s"), driverLabel, label)
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: title, Multiple: false, Filters: []mygo.FileFilter{{Name: "PEM", Extensions: []string{"pem", "crt", "key"}}}})
		app.updateUI(func() {
			app.dialogOpen = false
			if err != nil {
				app.reportError("选择 TLS 文件失败", err)
				return
			}
			if len(paths) == 0 {
				app.status = app.localized("已取消选择文件。")
				return
			}
			if clientCertificate {
				app.profileTLSCertPath = paths[0]
			} else {
				app.profileTLSKeyPath = paths[0]
			}
			app.status = app.localized("TLS 文件将在保存配置时加密写入本机凭据库。")
		})
	}()
}

func (app *workbench) etcdTLSFileLabel(path string, profiles []preferences.ConnectionProfile, id string, cert bool) string {
	if path != "" {
		if cert {
			return "更换客户端证书…"
		}
		return "更换客户端私钥…"
	}
	for _, profile := range profiles {
		if profile.ID == id {
			if cert && profile.TLSCertRef != "" {
				return "本机凭据库已有客户端证书"
			}
			if !cert && profile.TLSKeyRef != "" {
				return "本机凭据库已有客户端私钥"
			}
		}
	}
	if cert {
		return "选择客户端证书…"
	}
	return "选择客户端私钥…"
}

func (app *workbench) chooseNewSQLiteFile() {
	if app.readOnlyMode {
		app.status = app.localized("请关闭只读模式后再新建 SQLite 文件。")
		return
	}
	if app.busy || app.exporting || app.dialogOpen {
		return
	}
	app.dialogOpen = true
	app.status = app.localized("请选择新 SQLite 文件的位置…")
	defaultPath := sqliteuri.SuggestNewFilePath(app.path)
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       "新建 SQLite 文件",
			DefaultPath: defaultPath,
		})
		app.updateUI(func() {
			app.dialogOpen = false
			if err != nil {
				app.reportError("选择新文件位置失败", err)
				return
			}
			if path == "" {
				app.status = app.localized("已取消新建文件。")
				return
			}
			app.path = path
			app.openSQLite(sqlite.CreateNew)
		})
	}()
}

func (app *workbench) connections() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(6), s.Gap(4)).Children(func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			search := app.textInput(&app.connectionSearch).Placeholder(app.localized("⌕ 搜索连接或文件…")).Style(s.Height(30), s.Padding(2, 8), s.Grow(1)).Label(app.localized("搜索连接或文件"))
			search.Disabled(app.busy || app.exporting || app.dialogOpen)
			search.OnChange(func() { app.refreshUI() })
			activeOnly := app.localized("仅显示活跃连接")
			activeSig := app.sigBool(&app.activeConnectionsOnly)
			activeFilter := ui.Toggle(activeSig, "").Label(activeOnly).Tooltip(activeOnly).Style(s.Width(30), s.Height(30), s.Padding(0))
			activeFilter.OnChange(func() {
				app.activeConnectionsOnly = activeSig.Peek()
				app.refreshUI()
			})
			if app.activeConnectionsOnly {
				activeFilter.Style(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
			}
			activeFilter.Children(func() { ui.Icon(actionIcons["filter"]).Style(s.Width(16), s.Height(16)) })
		})
		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(1)).Role(ui.RoleTree).Children(func() { app.connectionTree() })
		})
		if app.objectsHasMore && app.store != nil {
			more := ui.Button(app.localized("加载更多对象")).Style(s.Height(32))
			more.Disabled(app.busy || app.exporting || app.dialogOpen)
			more.OnClick(func() {
				app.loadMoreObjects()
				app.refreshUI()
			})
		}
	})
}

func (app *workbench) openSavedProfile(profile preferences.ConnectionProfile) {
	if app.busy || app.exporting || app.dialogOpen {
		return
	}
	id := app.profileLiveSessionID(profile)
	if app.activateLiveConnectionMode(id, true, profile.Driver == preferences.DriverRedis) {
		if profile.Driver == preferences.DriverEtcd {
			*app.connectionTreeState("profile:"+profile.ID, true) = true
			app.etcdSidebarSection, app.etcdToolbarSection = "overview", "overview"
			app.etcdGlobalSearch = false
			app.setEtcdSection("overview")
		}
		switch profile.Driver {
		case preferences.DriverSQLite:
			app.sqliteOverview = true
		case preferences.DriverRedis:
		case preferences.DriverPostgreSQL, preferences.DriverMySQL:
			app.openConnectionView(id)
		default:
			app.activateConnectionWorkspace(id)
		}
		return
	}
	name := profile.Name
	if name == "" {
		name = welcomeDriverLabel(profile.Driver)
	}
	app.beginWelcomeConnectionAttempt(profile.ID, name)
	app.loadConnectionProfile(profile)
	switch profile.Driver {
	case preferences.DriverSQLite:
		access := sqlite.ReadWriteExisting
		if profile.ReadOnly {
			access = sqlite.ReadOnly
		}
		app.openSQLite(access)
	case preferences.DriverPostgreSQL:
		app.openPostgreSQLConnectionInfo(profile)
	case preferences.DriverMySQL:
		app.openMySQLConnectionInfo(profile)
	case preferences.DriverRedis:
		app.openRedis(profile, false)
	case preferences.DriverMongoDB:
		app.openMongo(profile)
	case preferences.DriverEtcd:
		app.openEtcd(profile)
	default:
		app.reportError("该连接驱动尚不可用。", nil)
		app.finishWelcomeConnectionAttempt(profile.ID, errors.New(app.status))
	}
}

func (app *workbench) profileSecretPlaceholder() string {
	if app.profileCredential != "" {
		return "••••••••"
	}
	return app.localized("输入密码")
}

func (app *workbench) connectionProfileTextField(label, placeholder string, value *string, password bool, grow float32) {
	field := ui.Column().Style(s.MinWidth(0), s.Gap(4))
	if grow > 0 {
		field.Style(s.Grow(grow))
	}
	field.Children(func() {
		ui.Text(app.localized(label)).Style(s.TextColor(s.Palette.TextMuted))
		if password {
			ui.Row().Style(s.Width(s.Fill), s.Gap(0), s.Align(s.Center)).Children(func() {
				input := app.textInput(value).Placeholder(app.localized(placeholder)).Password(!app.profileSecretVisible).Label(app.localized(label)).Style(s.Grow(1))
				input.Disabled(app.busy || app.exporting || app.dialogOpen || app.profileSecretLoading)
				input.OnChange(func() {
					app.profileSecretFromVault = false
				})
				label := "显示密码"
				icon := actionIcons["eye"]
				if app.profileSecretVisible {
					label = "隐藏密码"
					icon = actionIcons["eyeOff"]
				}
				toggle := iconButton(app.localized(label), icon).Style(s.Width(26), s.Height(26), s.Padding(3), s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted))
				toggle.Disabled(app.busy || app.exporting || app.dialogOpen || app.profileSecretLoading)
				toggle.OnClick(func() {
					app.toggleProfileSecretVisibility()
					app.refreshUI()
				})
			})
			return
		}
		input := app.textInput(value).Placeholder(app.localized(placeholder)).Style(s.Width(s.Fill)).Label(app.localized(label))
		input.Disabled(app.busy || app.exporting || app.dialogOpen)
	})
}

func (app *workbench) toggleProfileSecretVisibility() {
	if app.profileSecretVisible {
		if app.profileSecretFromVault {
			app.resetProfileSecret()
		} else {
			app.profileSecretVisible = false
		}
		return
	}
	if app.profileSecret != "" || app.profileCredential == "" {
		app.profileSecretVisible = true
		return
	}
	if app.profileSecretLoading {
		return
	}
	if app.vault == nil || app.window == nil {
		app.reportError("读取已保存密码失败", credentials.ErrUnavailable)
		return
	}
	credentialRef := app.profileCredential
	vault, window := app.vault, app.window
	app.profileSecretLoading = true
	app.profileSecretRequestID++
	requestID := app.profileSecretRequestID
	go func() {
		secret, err := vault.Load(credentials.Reference(credentialRef))
		window.Update(func() {
			app.finishProfileSecretRead(requestID, secret, err)
			app.refreshUI()
		})
	}()
}

func (app *workbench) finishProfileSecretRead(requestID uint64, secret []byte, err error) {
	defer clear(secret)
	if requestID != app.profileSecretRequestID || !app.profileSecretLoading || !app.showConnectionEditor || app.shuttingDown {
		return
	}
	app.profileSecretLoading = false
	if err != nil {
		app.reportError("读取已保存密码失败", err)
		return
	}
	app.profileSecret = string(secret)
	app.profileSecretFromVault = true
	app.profileSecretVisible = true
}

func (app *workbench) connectionProfileSelectField(label string, value *string, options []string, grow float32) {
	field := ui.Column().Style(s.MinWidth(0), s.Gap(4))
	if grow > 0 {
		field.Style(s.Grow(grow))
	}
	field.Children(func() {
		ui.Text(app.localized(label)).Style(s.TextColor(s.Palette.TextMuted))
		selectField := app.selectInput(value, options).Style(s.Width(s.Fill)).Label(app.localized(label))
		selectField.Disabled(app.busy || app.exporting || app.dialogOpen)
	})
}

func (app *workbench) changeConnectionProfileDriver(driver string) {
	if driver == app.profileDriver {
		return
	}
	app.profileDriver = driver
	app.resetConnectionProfileTest()
	app.selectedProfileID = ""
	app.profileHost, app.profilePort, app.profileDatabase, app.profileRedisDB = "", "", "", ""
	app.profileRedisAliases = nil
	app.profileUsername, app.profileAuthSource = "", ""
	app.profileTLSCAPath, app.profileTLSCertPath, app.profileTLSKeyPath = "", "", ""
	app.resetProfileSecret()
	if driver == preferences.DriverSQLite {
		app.profileTLSMode = ""
	} else {
		app.profileTLSMode = tlsModeLabel("disable")
	}
	app.profileCredential = ""
	app.removeCredential = false
}

func (app *workbench) connectionProfileForm() {
	disabled := app.busy || app.exporting || app.dialogOpen
	drivers := []string{preferences.DriverSQLite, preferences.DriverPostgreSQL, preferences.DriverMySQL, preferences.DriverRedis, preferences.DriverMongoDB, preferences.DriverEtcd}
	initialDriver := 0
	for i, driver := range drivers {
		if driver == app.profileDriver {
			initialDriver = i
			break
		}
	}
	selectedDriver := ui.NewSignal(initialDriver)
	driverPicker := ui.SegmentedBase(selectedDriver)
	driverPicker.Group.Style(s.Gap(4), s.Align(s.Center), s.Padding(2), s.Radius(currentTheme().Radius+2), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.AlignSelf(s.Start)).Label(app.localized("数据库类型")).Children(func() {
		for i, driver := range drivers {
			driver := driver
			label := welcomeDriverLabel(driver)
			option := driverPicker.Segment().Style(s.Width(40), s.Height(40), s.Padding(6), s.Radius(currentTheme().Radius)).Label(label).Tooltip(label)
			option.Disabled(disabled)
			if i == selectedDriver.Peek() {
				option.Style(s.Background(s.Palette.Accent))
			}
			option.Children(func() {
				if icon, color, ok := databaseicons.Icon(driver); ok {
					if i == selectedDriver.Peek() {
						color = s.Palette.AccentText
					}
					ui.Icon(icon).Style(s.Width(24), s.Height(24), s.TextColor(color))
				}
			})
		}
	})
	driverPicker.Group.OnChange(func() {
		idx := selectedDriver.Peek()
		if idx >= 0 && idx < len(drivers) {
			app.changeConnectionProfileDriver(drivers[idx])
			app.refreshUI()
		}
	})
	ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		app.connectionProfileTextField("连接名称", "例如：本地开发库", &app.profileName, false, 1)
		app.connectionProfileTextField("分组", "可选", &app.profileGroup, false, 1)
	})
	if strings.TrimSpace(app.profileName) == "" {
		ui.Text(app.localized("请填写连接名称。")).Style(s.TextColor(s.Palette.Danger))
	}

	if app.profileDriver == preferences.DriverSQLite {
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text(app.localized("SQLite 文件")).Style(s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				path := app.textInput(&app.path).Placeholder(app.localized("SQLite 数据库文件路径")).Style(s.Grow(1)).Label(app.localized("SQLite 文件路径"))
				path.Disabled(disabled)
				create := iconButton(app.localized("新建 SQLite 文件"), actionIcons["filePlus"]).Style(s.Width(32), s.Height(32), s.Padding(4), s.Radius(8))
				create.Disabled(disabled)
				create.OnClick(func() {
					defer app.refreshUI()
					app.chooseNewSQLiteProfileFile()
				})
				browse := iconButton(app.localized("浏览 SQLite 文件…"), actionIcons["folder"]).Style(s.Width(32), s.Height(32), s.Padding(4), s.Radius(8))
				browse.Disabled(disabled)
				browse.OnClick(func() {
					defer app.refreshUI()
					app.chooseSQLiteProfileFile()
				})
			})
		})
		if strings.TrimSpace(app.path) == "" {
			ui.Text(app.localized("请选择 SQLite 文件。")).Style(s.TextColor(s.Palette.Danger))
		}
	} else {
		hostPlaceholder := "localhost"
		if app.profileDriver == preferences.DriverEtcd {
			hostPlaceholder = app.localized("http://127.0.0.1:2379 或多个 endpoint（逗号分隔）")
		}
		portPlaceholder := "5432"
		switch app.profileDriver {
		case preferences.DriverMySQL:
			portPlaceholder = "3306"
		case preferences.DriverRedis:
			portPlaceholder = "6379"
		case preferences.DriverMongoDB:
			portPlaceholder = "27017"
		case preferences.DriverEtcd:
			portPlaceholder = "2379"
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			app.connectionProfileTextField("主机", hostPlaceholder, &app.profileHost, false, 3)
			app.connectionProfileTextField("端口", portPlaceholder, &app.profilePort, false, 1)
		})
		if strings.TrimSpace(app.profileHost) == "" {
			ui.Text(app.localized("请填写主机或 Endpoint。")).Style(s.TextColor(s.Palette.Danger))
		}

		if app.profileDriver == preferences.DriverMongoDB {
			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				app.connectionProfileTextField("数据库", "数据库名称", &app.profileDatabase, false, 1)
				app.connectionProfileTextField("认证数据库", "admin（可选）", &app.profileAuthSource, false, 1)
			})
		} else if app.profileDriver == preferences.DriverRedis {
			app.connectionProfileTextField("Redis DB 索引（非负整数）", "0", &app.profileRedisDB, false, 0)
		} else if app.profileDriver != preferences.DriverEtcd {
			app.connectionProfileTextField("数据库", "数据库名称", &app.profileDatabase, false, 0)
		}

		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			app.connectionProfileTextField("用户名", "用户名", &app.profileUsername, false, 1)
			app.connectionProfileTextField("密码", app.profileSecretPlaceholder(), &app.profileSecret, true, 1)
		})
		if app.profileCredential != "" {
			ui.Text(app.localized("本机加密凭据库中已有密码；留空则保留。")).Style(s.TextColor(s.Palette.TextMuted))
			remove := app.checkbox(&app.removeCredential, app.localized("保存时移除已保存密码"))
			remove.Disabled(disabled)
		}

		tlsOptions := []string{tlsModeLabel("verify-full"), tlsModeLabel("verify-ca"), tlsModeLabel("require"), tlsModeLabel("disable")}
		if app.profileDriver == preferences.DriverPostgreSQL || app.profileDriver == preferences.DriverMySQL {
			tlsOptions = []string{tlsModeLabel("verify-full"), tlsModeLabel("verify-ca"), tlsModeLabel("require"), tlsModeLabel("prefer"), tlsModeLabel("disable")}
		} else if app.profileDriver == preferences.DriverEtcd {
			tlsOptions = []string{tlsModeLabel("verify-full"), tlsModeLabel("disable")}
		}
		app.connectionProfileSelectField("TLS 模式", &app.profileTLSMode, tlsOptions, 0)

		if app.profileDriver != preferences.DriverSQLite {
			if app.profileDriver == preferences.DriverEtcd {
				app.connectionProfileTextField("自定义 CA（可选，PEM 文件路径）", "留空使用系统根证书", &app.profileTLSCAPath, false, 0)
			} else {
				app.connectionProfileTextField("自定义 CA（可选，PEM 文件路径；追加到系统根证书）", "留空使用系统根证书", &app.profileTLSCAPath, false, 0)
				if app.profileTLSCAPath != "" && profileTLSMode(app.profileTLSMode) != "verify-full" && profileTLSMode(app.profileTLSMode) != "verify-ca" {
					ui.Text(app.localized("自定义 CA 只适用于 verify-full/verify-ca；请清空 CA 路径或切换 TLS 模式。 ")).Style(s.TextColor(s.Palette.Warning))
				}
			}
			if profileTLSMode(app.profileTLSMode) != "disable" || app.profileDriver == preferences.DriverEtcd {
				ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					cert := ui.Button(app.localized(app.etcdTLSFileLabel(app.profileTLSCertPath, app.connectionProfiles, app.selectedProfileID, true)))
					cert.Disabled(disabled)
					cert.OnClick(func() {
						defer app.refreshUI()
						app.chooseEtcdTLSFile(true)
					})
					key := ui.Button(app.localized(app.etcdTLSFileLabel(app.profileTLSKeyPath, app.connectionProfiles, app.selectedProfileID, false)))
					key.Disabled(disabled)
					key.OnClick(func() {
						defer app.refreshUI()
						app.chooseEtcdTLSFile(false)
					})
				})
			}
		}

		if app.profileDriver == preferences.DriverMongoDB {
			switch profileTLSMode(app.profileTLSMode) {
			case "verify-full":
				ui.Text(app.localized("MongoDB TLS 使用系统根证书和可选自定义 CA 验证证书和主机名。")).Style(s.TextColor(s.Palette.TextMuted))
			case "verify-ca":
				ui.Text(app.localized("MongoDB TLS 使用系统根证书和可选自定义 CA 验证证书链，不验证主机名。")).Style(s.TextColor(s.Palette.TextMuted))
			case "require":
				ui.Text(app.localized("MongoDB TLS 加密但不验证服务器证书。")).Style(s.TextColor(s.Palette.TextMuted))
			case "disable":
				ui.Text(app.localized("MongoDB TLS 已关闭。")).Style(s.TextColor(s.Palette.TextMuted))
			}
		} else if app.profileDriver == preferences.DriverRedis {
			switch profileTLSMode(app.profileTLSMode) {
			case "verify-full":
				ui.Text(app.localized("Redis TLS 使用系统根证书验证证书和主机名。")).Style(s.TextColor(s.Palette.TextMuted))
			case "verify-ca":
				ui.Text(app.localized("Redis TLS 验证证书链，不验证主机名。")).Style(s.TextColor(s.Palette.TextMuted))
			case "require":
				ui.Text(app.localized("Redis TLS 加密但不验证服务器证书。")).Style(s.TextColor(s.Palette.TextMuted))
			case "disable":
				ui.Text(app.localized("Redis TLS 已关闭。")).Style(s.TextColor(s.Palette.TextMuted))
			}
		} else if app.profileDriver == preferences.DriverPostgreSQL || app.profileDriver == preferences.DriverMySQL {
			driverName := "MySQL"
			if app.profileDriver == preferences.DriverPostgreSQL {
				driverName = "PostgreSQL"
			}
			switch profileTLSMode(app.profileTLSMode) {
			case "verify-full":
				ui.Textf(app.localized("%s 使用系统根证书和可选自定义 CA 验证证书链及主机名；不支持客户端证书。"), driverName).Style(s.TextColor(s.Palette.TextMuted))
			case "verify-ca":
				ui.Textf(app.localized("%s 使用系统根证书和可选自定义 CA 验证证书链，但不验证主机名；不支持客户端证书。"), driverName).Style(s.TextColor(s.Palette.TextMuted))
			case "require":
				ui.Text(app.localized("加密连接，但不验证服务器证书。仅在信任网络环境中使用。")).Style(s.TextColor(s.Palette.TextMuted))
			case "prefer":
				ui.Text(app.localized("TLS 不可用时会回退到明文连接。")).Style(s.TextColor(s.Palette.TextMuted))
			case "disable":
				ui.Text(app.localized("TLS 已关闭，连接流量不会加密。")).Style(s.TextColor(s.Palette.TextMuted))
			}
		} else if app.profileDriver == preferences.DriverEtcd {
			ui.Text(app.localized("etcd 使用用户名/密码认证；endpoint scheme 决定 HTTP 或 HTTPS。HTTPS 使用系统根证书和可选自定义 CA，也可配置 vault 中的 mTLS 客户端证书/私钥。")).Style(s.TextColor(s.Palette.TextMuted))
		}
	}

	if app.profileEnvironment == "" {
		app.profileEnvironment = preferences.EnvironmentDevelopment
	}
	ui.Text(app.localized("环境")).Style(s.TextColor(s.Palette.TextMuted))
	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
		environment := app.selectInput(&app.profileEnvironment, []string{preferences.EnvironmentDevelopment, preferences.EnvironmentStaging, preferences.EnvironmentProduction}).Style(s.Grow(1)).Label(app.localized("连接环境"))
		environment.Disabled(disabled)
		readOnly := app.checkbox(&app.profileReadOnly, app.localized("以只读模式打开"))
		readOnly.Disabled(disabled)
		favorite := app.checkbox(&app.profileFavorite, app.localized("收藏"))
		favorite.Disabled(disabled)
	})
	if app.profileEnvironment == preferences.EnvironmentProduction {
		ui.Text(app.localized("生产环境：写操作会要求再次确认目标与语句。请核对连接信息。 ")).Style(s.TextColor(s.Palette.Warning))
	}

}

func (app *workbench) connectionProfileFormActions() {
	disabled := app.busy || app.exporting || app.dialogOpen
	profileTestMessage := app.profileTestMessage
	profileTestState := app.profileTestState
	if (app.profileTestState == profileTestPassed || app.profileTestState == profileTestFailed) && app.profileTestFingerprint != app.connectionProfileTestFingerprint() {
		profileTestMessage = "连接配置已更改，请重新测试。"
		profileTestState = profileTestNone
	}
	if profileTestMessage != "" {
		color := s.Palette.Warning
		switch profileTestState {
		case profileTestPassed:
			color = s.Palette.Success
		case profileTestFailed:
			color = s.Palette.Danger
		}
		ui.Text(app.localized(profileTestMessage)).Style(s.TextColor(color), s.Padding(4, 8))
	}
	if app.profileTestDetails != "" && profileTestState == profileTestFailed {
		ui.Text(app.profileTestDetails).Style(s.TextColor(s.Palette.TextMuted), s.Padding(4, 8)).Selectable()
	}
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Spacer()
		ui.Toolbar(func() {
			test := iconButton(app.localized("测试连接"), actionIcons["plug"]).Style(s.Width(32), s.Height(32), s.Padding(3), s.Radius(8))
			testDisabled := disabled || (app.profileDriver == preferences.DriverSQLite && strings.TrimSpace(app.path) == "") || (app.profileDriver != preferences.DriverSQLite && strings.TrimSpace(app.profileHost) == "")
			test.Disabled(testDisabled)
			test.OnClick(func() {
				defer app.refreshUI()
				app.testConnectionProfileFromForm()
			})
			saveDisabled := disabled || app.preferences == nil || strings.TrimSpace(app.profileName) == ""
			if app.profileTestState != profileTestPassed || app.profileTestFingerprint != app.connectionProfileTestFingerprint() {
				saveDisabled = true
			}
			if app.profileDriver == preferences.DriverSQLite && strings.TrimSpace(app.path) == "" {
				saveDisabled = true
			} else if app.profileDriver != preferences.DriverSQLite && strings.TrimSpace(app.profileHost) == "" {
				saveDisabled = true
			}
			save := iconButton(app.localized("保存连接配置"), actionIcons["save"]).Style(s.Width(32), s.Height(32), s.Padding(3), s.Radius(8))
			save.Disabled(saveDisabled)
			save.OnClick(func() {
				defer app.refreshUI()
				app.saveConnectionProfile(false)
			})
			saveConnect := iconPrimaryButton(app.localized("保存并连接"), actionIcons["saveConnect"]).Style(s.Width(32), s.Height(32), s.Padding(3), s.Radius(8))
			saveConnect.Disabled(saveDisabled)
			saveConnect.OnClick(func() {
				defer app.refreshUI()
				app.saveConnectionProfile(true)
			})
		}).Label(app.localized("连接配置操作"))
	})
}
