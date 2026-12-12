package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (app *workbench) savedQueryEditorModal() {
	c := ui.Current()
	app.dialog(&app.savedQueryEditorOpen, func() {
		if !app.savedQuerySaving {
			app.closeSavedQueryEditor()
		}
	}, func(_ ui.Element) {
		ui.Column().Style(s.Width(720), s.MaxWidth(s.Percent(90)), s.MaxHeight(s.Percent(90)), s.Padding(18), s.Gap(12), s.Background(s.Palette.
			Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border), s.Radius(c.Theme().Radius+4)).
			Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					title := "新建自定义查询"
					if app.savedQueryOriginalName != "" {
						title = "编辑自定义查询"
					}
					ui.Text(app.localized(title)).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(2)
					close := iconButton(app.localized("关闭"), actionIcons["close"]).Style(s.Width(32), s.Height(32), s.Padding(5))
					close.Disabled(app.savedQuerySaving)
					close.OnClick(func() {
						app.closeSavedQueryEditor()
						app.refreshUI()
					})
				})
				name := app.textInput(&app.savedQueryDraft.Name).Placeholder(app.localized("输入查询名称")).Label(app.localized("查询名称"))
				name.Disabled(app.savedQuerySaving)
				statement := app.textArea(&app.savedQueryDraft.SQL).Lines(12, 24).Placeholder(app.localized("输入 SQL 语句")).Style(s.Width(s.Fill)).Label(app.localized("SQL 查询"))
				statement.Disabled(app.savedQuerySaving)
				if validation := app.savedQueryValidationError(); validation != "" {
					ui.Text(app.localized(validation)).Style(s.TextColor(s.Palette.Danger))
				}
				ui.Row().Style(s.Gap(8)).Children(func() {
					ui.Spacer().Style(s.Grow(1))
					cancel := ui.Button(app.localized("取消"))
					cancel.Disabled(app.savedQuerySaving)
					cancel.OnClick(func() {
						app.closeSavedQueryEditor()
						app.refreshUI()
					})
					save := ui.PrimaryButton(app.localized("保存查询"))
					save.Disabled(app.savedQuerySaving || app.savedQueryValidationError() != "")
					save.OnClick(func() {
						app.saveSavedQuery()
						app.refreshUI()
					})
				})
			})
	})
}
