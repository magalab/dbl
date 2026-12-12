package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (app *workbench) etcdMaintenanceWorkspace() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(10, 16), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
				ui.Text(app.localized("维护")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(2)
				ui.Text(app.localized("整理成员后端数据库并查看或解除集群告警。 ")).Style(s.TextColor(s.Palette.TextMuted))
			})
			refresh := iconButton(app.localized("刷新维护状态"), actionIcons["refresh"])
			refresh.Disabled(app.busy || app.dialogOpen || app.etcdDashboardLoading)
			refresh.OnClick(func() {
				defer app.refreshUI()
				app.refreshEtcdDashboard()
			})
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				if app.etcdDashboardLoading {
					ui.Text(app.localized("正在读取集群状态…")).Style(s.TextColor(s.Palette.TextMuted))
					return
				}
				if app.etcdDashboardError != "" {
					ui.Text(app.localized("读取仪表盘失败：") + app.etcdDashboardError).Style(s.TextColor(s.Palette.Danger))
					return
				}
				app.etcdDashboardMembers()
				app.etcdDashboardAlarms()
			})
		})
	})
}
