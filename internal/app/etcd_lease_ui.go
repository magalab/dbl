package app

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (app *workbench) etcdLeasesWorkspace() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Padding(14, 12), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text(app.localized("租约")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(2)
				ui.Text(app.localized("租约到期后，其附着 Key 会自动删除。")).Style(s.TextColor(s.Palette.TextMuted))
			})
			grant := iconPrimaryButton(app.localized("授予租约"), actionIcons["add"])
			grant.Disabled(app.busy || app.etcdLeasesLoading || app.dialogOpen || app.openedReadOnly)
			grant.OnClick(func() {
				defer app.refreshUI()
				app.beginEtcdGrantLease()
			})
			refresh := iconButton(app.localized("刷新租约"), actionIcons["refresh"])
			refresh.Disabled(app.busy || app.etcdLeasesLoading || app.dialogOpen)
			refresh.OnClick(func() {
				defer app.refreshUI()
				app.refreshEtcdLeases()
			})
		})
		app.splitHorizontal(&app.etcdPaneWidth, func() {
			app.etcdLeaseListPane()
		}, func() {
			app.etcdLeaseDetailPane()
		}).Style(s.Grow(1))
	})
}

func (app *workbench) etcdLeaseListPane() {
	c := ui.Current()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.Padding(10), s.Gap(8), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Label(app.localized("etcd 租约列表")).Children(func() {
		ui.Textf(app.localized("%d 个租约"), len(app.etcdLeases)).Style(s.FontWeight(s.Bold))
		if app.etcdLeasesLoading && !app.etcdLeasesLoaded {
			ui.Text(app.localized("正在读取 etcd 租约…")).Style(s.TextColor(s.Palette.TextMuted), s.Padding(8))
			return
		}
		if app.etcdLeaseListError != "" {
			ui.Text(app.localized("读取 etcd 租约失败：") + app.etcdLeaseListError).Style(s.TextColor(s.Palette.Danger))
			return
		}
		if len(app.etcdLeases) == 0 {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(100), s.Justify(s.Center), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Children(func() {
				ui.Text(app.localized("当前会话没有已知 Lease")).Style(s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				for _, leaseID := range app.etcdLeases {
					leaseID := leaseID
					row := ui.Button("").Style(s.Width(s.Fill), s.Padding(8, 10)).Selected(leaseID == app.etcdSelectedLeaseID).Label(fmt.Sprintf(app.localized("Lease ID %d"), leaseID))
					row.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
							ui.Icon(treeItemIcons["lease"]).Style(s.Width(18), s.Height(18), s.TextColor(treeItemIconColors["lease"]))
							ui.Textf(app.localized("Lease ID %d"), leaseID).Style(s.Grow(1))
							if leaseID == app.etcdSelectedLeaseInfo.ID {
								ui.Text(app.etcdLeaseTTLText(app.etcdSelectedLeaseInfo.TTL)).Style(s.TextColor(s.Palette.TextMuted))
							}
						})
					})
					row.Disabled(app.busy || app.etcdLeasesLoading || app.etcdLeaseDetailsLoading || app.dialogOpen)
					row.OnClick(func() {
						defer app.refreshUI()
						app.loadEtcdLeaseDetails(leaseID)
					})
				}
			})
		})
	})
}

func (app *workbench) etcdLeaseDetailPane() {
	c := ui.Current()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.Padding(14), s.Gap(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Children(func() {
		if app.etcdLeaseDetailsLoading {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				ui.Text(app.localized("正在读取租约详情…")).Style(s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		if app.etcdLeaseDetailsError != "" {
			ui.Text(app.localized("读取租约详情失败：") + app.etcdLeaseDetailsError).Style(s.TextColor(s.Palette.Danger))
			return
		}
		if app.etcdSelectedLeaseID <= 0 {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				ui.Text(app.localized("选择 Lease 查看详情")).Style(s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		info := app.etcdSelectedLeaseInfo
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Textf(app.localized("Lease ID %d"), app.etcdSelectedLeaseID).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(2)
			revoke := iconButton(app.localized("撤销租约…"), actionIcons["trash"])
			revoke.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
			revoke.OnClick(func() {
				defer app.refreshUI()
				app.revokeEtcdLease()
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			app.etcdLeaseStat(app.localized("剩余 TTL"), app.etcdLeaseTTLText(info.TTL))
			app.etcdLeaseStat(app.localized("授予 TTL"), fmt.Sprintf(app.localized("%d 秒"), info.GrantedTTL))
			app.etcdLeaseStat(app.localized("附着 Key"), fmt.Sprintf("%d", info.KeyCount))
		})
		ui.Text(app.localized("附着的 Key")).Style(s.FontWeight(s.Bold), s.Padding(4, 0))
		if len(info.Keys) == 0 {
			ui.Text(app.localized("此租约当前没有附着 Key。 ")).Style(s.TextColor(s.Palette.TextMuted))
		} else {
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
					for _, key := range info.Keys {
						ui.Text(key).Selectable().Style(s.Padding(5, 8), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius))
					}
				})
			})
		}
		if info.KeysTruncated {
			ui.Textf(app.localized("仅显示前 %d 个 Key。"), len(info.Keys)).Style(s.TextColor(s.Palette.TextMuted))
		}
	})
}

func (app *workbench) etcdLeaseStat(label, value string) {
	c := ui.Current()
	ui.Column().Style(s.Grow(1), s.MinWidth(100), s.Padding(10), s.Gap(5), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Children(func() {
		ui.Text(label).Style(s.TextColor(s.Palette.TextMuted))
		ui.Text(value).Style(s.FontWeight(s.Bold))
	})
}

func (app *workbench) etcdLeaseTTLText(ttl int64) string {
	if ttl < 0 {
		return app.localized("已过期")
	}
	return fmt.Sprintf(app.localized("%d 秒"), ttl)
}

func (app *workbench) etcdGrantLeaseModal() {
	c := ui.Current()
	app.dialog(&app.etcdGrantLeaseOpen, func() {
		app.closeEtcdGrantLeaseModal()
	}, func(_ ui.Element) {
		if app.etcdGrantLeaseTTL == "" {
			app.etcdGrantLeaseTTL = "60"
		}
		ui.Column().Style(s.Width(520), s.MaxWidth(s.Percent(92)), s.Padding(16), s.Gap(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius+4)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(app.localized("授予 etcd 租约")).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(2)
				close := iconButton(app.localized("关闭"), actionIcons["close"]).Style(s.Width(30), s.Height(30), s.Padding(4))
				close.OnClick(func() {
					app.closeEtcdGrantLeaseModal()
					app.refreshUI()
				})
			})
			ui.Text(app.localized("创建一个独立的租约，之后可将新 Key 绑定到此 Lease ID。")).Style(s.TextColor(s.Palette.TextMuted))
			ttl := app.textInput(&app.etcdGrantLeaseTTL).Placeholder("60").Label(app.localized("TTL 秒数"))
			ttl.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
			ui.Row().Style(s.Gap(8)).Children(func() {
				ui.Spacer()
				cancel := iconButton(app.localized("取消"), actionIcons["close"])
				cancel.OnClick(func() {
					app.closeEtcdGrantLeaseModal()
					app.refreshUI()
				})
				grant := iconPrimaryButton(app.localized("授予租约"), actionIcons["add"])
				grant.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				grant.OnClick(func() {
					app.grantEtcdLease()
					app.refreshUI()
				})
			})
		})
	})
}
