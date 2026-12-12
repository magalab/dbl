package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (app *workbench) sqlDatabaseCreateModal() {
	app.dialog(&app.sqlDatabaseCreateOpen, func() {
		app.closeSQLDatabaseCreator()
	}, func(_ ui.Element) {
		ui.Column().Style(s.Width(440), s.MaxHeight(s.Percent(80)), s.Padding(14), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(app.localized("新建数据库")).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(2)
				close := iconButton(app.localized("关闭"), actionIcons["close"]).Style(s.Width(30), s.Height(30), s.Padding(4))
				close.OnClick(func() {
					app.closeSQLDatabaseCreator()
					app.refreshUI()
				})
			})
			ui.Text(app.localized("在当前连接中新建一个数据库。创建后可从连接树刷新并打开。 ")).Style(s.TextColor(s.Palette.TextMuted))
			name := app.textInput(&app.sqlDatabaseCreateName).Placeholder(app.localized("数据库名称")).Style(s.Width(s.Fill)).Label(app.localized("数据库名称"))
			name.Disabled(app.busy || app.exporting)
			name.OnChange(func() { app.refreshUI() })
			ui.Row().Style(s.Gap(8)).Children(func() {
				ui.Spacer().Style(s.Grow(1))
				cancel := ui.Button(app.localized("取消"))
				cancel.Disabled(app.busy || app.exporting)
				cancel.OnClick(func() {
					app.closeSQLDatabaseCreator()
					app.refreshUI()
				})
				create := ui.PrimaryButton(app.localized("创建数据库"))
				create.Disabled(app.busy || app.exporting || app.openedReadOnly || app.sqlDatabaseCreateName == "")
				create.OnClick(func() {
					app.confirmSQLDatabaseCreate()
					app.refreshUI()
				})
			})
		})
	})
}
