package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func (app *workbench) etcdCreateKeyModal() {
	c := ui.Current()
	app.dialog(&app.etcdCreateKeyOpen, func() {
		app.closeEtcdCreateKeyModal()
	}, func(_ ui.Element) {
		app.ensureEtcdNewValueEditor()
		ui.Column().Style(s.Width(920), s.MaxWidth(s.Percent(92)), s.MaxHeight(s.Percent(92)), s.Padding(16), s.Gap(12), s.Background(s.Palette.
			Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border), s.Radius(c.Theme().Radius+4)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(app.localized("新建 etcd 键")).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(2)
				close := iconButton(app.localized("关闭"), actionIcons["close"]).Style(s.Width(30), s.Height(30), s.Padding(4))
				close.OnClick(func() {
					app.closeEtcdCreateKeyModal()
					app.refreshUI()
				})
			})
			ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Gap(12), s.Padding(2, 2, 10, 2)).Children(func() {
					key := app.textInput(&app.etcdNewKey).Placeholder(app.localized("键名，例如 /services/api")).Style(s.Width(s.Fill)).Label(app.localized("Key"))
					key.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)

					ui.Column().Style(s.Gap(8), s.Padding(10, 12), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Children(func() {
						ui.Text(app.localized("有效期策略")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(3)
						ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
							app.etcdLeasePolicyCard("permanent", "长期有效", "不绑定租约，Key 不自动过期")
							app.etcdLeasePolicyCard("ttl", "设置 TTL", "按指定秒数自动过期")
							app.etcdLeasePolicyCard("existing", "绑定租约", "使用已有 Lease ID")
						})
						if app.etcdNewLeasePolicy == "ttl" {
							ttl := app.textInput(&app.etcdNewLeaseTTL).Placeholder("60").Style(s.Width(220)).Label(app.localized("TTL 秒数"))
							ttl.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
						} else if app.etcdNewLeasePolicy == "existing" {
							lease := app.textInput(&app.etcdNewLease).Placeholder(app.localized("输入已有 Lease ID")).Style(s.Width(280)).Label(app.localized("Lease ID"))
							lease.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
							ui.Text(app.localized("可在顶栏租约页面创建租约并查看 Lease ID。")).Style(s.TextColor(s.Palette.TextMuted))
						}
					})

					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
							ui.Text(app.localized("Value 内容")).Style(s.FontWeight(s.Bold))
							ui.Textf(app.localized("%d / %d 字节"), len(app.etcdNewValueEditor.Buffer.String()), 1<<20).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
						})
						format := []string{"Text", "Blob (Base64)", "JSON", "YAML", "XML", "SQL", "Properties", "Shell", "Dockerfile"}
						if !containsString(format, app.etcdNewValueFormat) {
							app.etcdNewValueFormat = format[0]
						}
						formatSelect := app.selectInput(&app.etcdNewValueFormat, format).Style(s.Width(190)).Label(app.localized("值格式"))
						formatSelect.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
						formatSelect.OnChange(func() {
							app.etcdNewValueEditor.Buffer.SetLanguage(etcdEditorLanguage(app.etcdNewValueFormat))
						})
					})
					app.applyEditorFont(app.etcdNewValueEditor)
					value := editor.View(app.etcdNewValueEditor).Style(s.Width(s.Fill), s.Height(360)).Label(app.localized("值编辑器"))
					value.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
					ui.Text(app.localized("格式仅控制语法高亮，值会按输入内容原样保存。")).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					if len(app.etcdNewValueEditor.Buffer.String()) > 1<<20 {
						ui.Text(app.localized("etcd 值不能超过 1 MiB。")).Style(s.TextColor(s.Palette.Danger))
					}
				})
			})
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Spacer()
				cancel := iconButton(app.localized("取消"), actionIcons["close"]).Style(s.Width(34), s.Height(34), s.Padding(5))
				cancel.OnClick(func() {
					app.closeEtcdCreateKeyModal()
					app.refreshUI()
				})
				create := iconPrimaryButton(app.localized("预览并创建"), actionIcons["add"]).Style(s.Width(34), s.Height(34), s.Padding(5))
				create.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				create.OnClick(func() {
					app.etcdNewValue = app.etcdNewValueEditor.Buffer.String()
					app.confirmEtcdKeyCreation()
					app.refreshUI()
				})
			})
		})
	})
}

func (app *workbench) etcdLeasePolicyCard(policy, title, description string) {
	selected := app.etcdNewLeasePolicy == policy
	card := ui.Button("").Label(app.localized(title)).Tooltip(app.localized(description)).Style(s.Grow(1), s.Height(88), s.Padding(10, 12)).Selected(selected)
	card.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			mark := "○"
			if selected {
				mark = "◉"
			}
			ui.Text(mark).Style(s.TextColor(s.Palette.Accent))
			ui.Column().Style(s.Gap(3)).Children(func() {
				ui.Text(app.localized(title)).Style(s.FontWeight(s.Bold))
				ui.Text(app.localized(description)).Style(s.TextColor(s.Palette.TextMuted))
			})
		})
	})
	card.OnClick(func() {
		defer app.refreshUI()
		app.etcdNewLeasePolicy = policy
	})
}

func (app *workbench) ensureEtcdNewValueEditor() {
	if app.etcdNewValueFormat == "" {
		app.etcdNewValueFormat = "Text"
	}
	if app.etcdNewLeasePolicy == "" {
		app.etcdNewLeasePolicy = "permanent"
	}
	if app.etcdNewLeaseTTL == "" {
		app.etcdNewLeaseTTL = "60"
	}
	if app.etcdNewValueEditor == nil {
		buffer := editor.NewBuffer(app.etcdNewValue)
		app.etcdNewValueEditor = &editor.State{Buffer: buffer, SoftWrap: true}
	}
	app.etcdNewValueEditor.Buffer.SetLanguage(etcdEditorLanguage(app.etcdNewValueFormat))
}

func (app *workbench) closeEtcdCreateKeyModal() {
	app.etcdCreateKeyOpen = false
	app.etcdNewKey, app.etcdNewValue, app.etcdNewLease = "", "", ""
	app.etcdNewLeaseTTL, app.etcdNewLeasePolicy, app.etcdNewValueFormat = "", "", ""
	app.etcdNewValueEditor = nil
}

func (app *workbench) beginEtcdCreateKey() {
	app.closeEtcdCreateKeyModal()
	app.etcdCreateKeyOpen = true
	app.ensureEtcdNewValueEditor()
}

func etcdEditorLanguage(format string) *editor.Language {
	name := strings.ToLower(format)
	switch format {
	case "Text", "Blob (Base64)":
		return nil
	case "Properties":
		name = "ini"
	case "Dockerfile":
		name = "dockerfile"
	}
	return editor.LanguageNamed(name)
}
