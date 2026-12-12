package app

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/connection"
	"github.com/magalab/dbl/internal/databaseicons"
	"github.com/magalab/dbl/internal/safeerror"
)

func (app *workbench) setEtcdSection(section string) {
	if app.etcdStore == nil {
		return
	}
	changed := app.etcdSection != section
	app.etcdSection = section
	switch section {
	case "keys":
		if !app.etcdKeysLoaded {
			app.refreshEtcd(true)
		}
	case "global-search":
		if !app.etcdKeysLoaded {
			app.refreshEtcd(true)
		}
	case "auth":
		if changed && app.etcdAuthLoaded {
			app.refreshEtcdAuth()
		} else {
			app.loadEtcdAuthOverview()
		}
	case "leases":
		if !app.etcdLeasesLoaded {
			app.refreshEtcdLeases()
		}
	case "overview":
		app.loadEtcdDashboard(false)
	case "dashboard":
		app.loadEtcdDashboard(changed)
	case "maintenance":
		app.loadEtcdDashboard(changed)
	}
}

func (app *workbench) etcdWorkspace() {
	if app.etcdSection == "overview" {
		app.etcdConnectionOverview()
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		app.etcdWorkspaceNavigation()
		switch app.etcdSection {
		case "auth":
			app.etcdAuthWorkspace()
		case "leases":
			app.etcdLeasesWorkspace()
		case "maintenance":
			app.etcdMaintenanceWorkspace()
		case "dashboard":
			app.etcdDashboardWorkspace()
		default:
			app.etcdKeysWorkspace()
		}
	})
}

func (app *workbench) etcdConnectionOverview() {
	c := ui.Current()
	profile := app.liveConnections[app.openedConnectionID].profile
	theme := c.Theme()
	name := profile.Name
	if name == "" {
		name = "etcd"
	}
	access := "读写"
	if app.openedReadOnly {
		access = "只读"
	}
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Width(680), s.MaxWidth(s.Percent(100)), s.Gap(14)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
					if icon, color, ok := databaseicons.Icon(string(connection.DriverEtcd)); ok {
						ui.Icon(icon).Style(s.Width(24), s.Height(24), s.TextColor(color)).Tooltip("etcd")
					}
					ui.Text(name).Style(s.Grow(1), s.MinWidth(0), s.FontSize(theme.FontSize+6), s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(1)
					ui.Text(app.localized("已连接")).Style(s.TextColor(s.Palette.Success))
					refresh := iconButton(app.localized("刷新"), actionIcons["refresh"])
					refresh.Disabled(app.etcdAdmin == nil || app.etcdDashboardLoading)
					refresh.OnClick(func() {
						defer app.refreshUI()
						app.loadEtcdDashboard(true)
					})
				})
				ui.Column().Style(s.Width(s.Fill), s.Padding(12, 16), s.Gap(10), s.Background(s.Palette.
					Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
					Border), s.Radius(theme.Radius)).Children(func() {
					app.connectionOverviewField(overviewField{"主机 / Endpoint", profileEndpoint(profile), "plug"})
					app.connectionOverviewField(overviewField{"访问模式", app.localized(access), "shield"})
					if app.openedEnvironment != "" {
						app.connectionOverviewField(overviewField{"环境", app.localized(environmentLabel(app.openedEnvironment)), "tag"})
					}
				})
				if app.etcdDashboardLoading {
					ui.Text(app.localized("正在读取集群概览…")).Style(s.TextColor(s.Palette.TextMuted))
				} else if app.etcdDashboardLoaded {
					app.etcdOverviewStats()
				}
			})
		})
	})
}

func (app *workbench) etcdOverviewStats() {
	dashboard := app.etcdDashboard
	if app.etcdDashboardError != "" {
		ui.Text(app.localized("不可读取")).Style(s.TextColor(s.Palette.TextMuted))
		return
	}
	members, alarms, auth := "—", "—", "—"
	if dashboard.MemberListErr == "" {
		members = strconv.Itoa(len(dashboard.Members))
	}
	if dashboard.AlarmListErr == "" {
		alarms = strconv.Itoa(len(dashboard.Alarms))
	}
	if dashboard.AuthStatusErr == "" {
		auth = app.localized("未启用")
		if dashboard.AuthEnabled {
			auth = app.localized("已启用")
		}
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		app.etcdDashboardStat(app.localized("集群成员数"), members)
		app.etcdDashboardStat(app.localized("告警数"), alarms)
		app.etcdDashboardStat(app.localized("认证"), auth)
	})
	version, revision, backend := "—", "—", "—"
	var maxBackend int64
	for _, member := range dashboard.Members {
		if !member.Reachable {
			continue
		}
		if version == "—" && member.Version != "" {
			version = member.Version
		}
		revision = strconv.FormatInt(dashboard.Revision, 10)
		maxBackend = max(maxBackend, member.BackendSize)
	}
	if maxBackend > 0 {
		backend = formatIECBytes(maxBackend)
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		app.etcdDashboardStat(app.localized("etcd 版本"), version)
		app.etcdDashboardStat(app.localized("Key revision"), revision)
		app.etcdDashboardStat(app.localized("最大成员数据库大小"), backend)
	})
	if metrics := dashboard.Metrics; metrics.Available {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			app.etcdDashboardStat(app.localized("运行时长"), formatDuration(metrics.UptimeSeconds))
			app.etcdDashboardStat(app.localized("驻留内存"), formatIECBytes(int64(metrics.ResidentMemoryBytes)))
			app.etcdDashboardStat(app.localized("后端使用率"), percent(metrics.BackendSizeInUse, metrics.BackendQuota))
		})
	}
}

func (app *workbench) etcdWorkspaceNavigation() {
	c := ui.Current()
	ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12, 8, 12), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Gap(2), s.Padding(2), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Children(func() {
			app.etcdToolbarTab("keys", "Key", treeItemIcons["key"], "keys")
			app.etcdToolbarTab("global-search", "全局搜索", actionIcons["search"], "global-search")
		})
		app.etcdToolbarTab("maintenance", "维护", treeItemIcons["maintenance"], "maintenance")
		app.etcdToolbarTab("monitor", "监视器", actionIcons["activity"], "dashboard")
		app.etcdToolbarTab("leases", "租约", treeItemIcons["key"], "leases")
		ui.Spacer()
		app.etcdToolbarAction("导出", actionIcons["download"], app.etcdExportDisabled(), app.exportEtcdKeys)
		app.etcdToolbarAction("删除", actionIcons["trash"], app.etcdDeleteDisabled(), func() {
			app.etcdDeletePrefix = false
			app.previewDeleteEtcd()
		})
		app.etcdToolbarAction("导入", actionIcons["upload"], app.etcdImportDisabled(), app.importEtcdKeys)
		sync := ui.Button("").Label(app.localized("同步")).Tooltip(app.localized("etcd 同步暂不可用"))
		sync.Disabled(true)
		sync.Children(func() {
			ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
				ui.Icon(actionIcons["sync"]).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
				ui.Text(app.localized("同步"))
			})
		})
		if app.openedReadOnly {
			ui.Text(app.localized("只读")).Style(s.TextColor(s.Palette.Warning), s.Padding(0, 6))
		}
	})
	ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
}

func etcdToolbarSectionFor(section string) string {
	if section == "dashboard" {
		return "monitor"
	}
	return section
}

func (app *workbench) etcdToolbarTab(selected, label string, icon *ui.SVG, section string) {
	button := ui.Button("").Label(app.localized(label)).Tooltip(app.localized(label)).Style(s.Padding(8, 10)).Selected(app.etcdToolbarSection == selected)
	button.Children(func() {
		ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
			ui.Icon(icon).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
			ui.Text(app.localized(label))
		})
	})
	button.Disabled(app.busy || app.exporting || app.dialogOpen)
	button.OnClick(func() {
		app.etcdToolbarSection = selected
		if selected == "global-search" {
			app.etcdGlobalSearch = true
			app.etcdPrefix = ""
			app.etcdUsePrefix = true
			app.etcdStartKey = ""
			app.etcdKeysLoaded = false
			app.setEtcdSection(section)
			app.refreshUI()
			return
		}
		if selected == "keys" {
			app.etcdGlobalSearch = false
		}
		app.setEtcdSection(section)
		app.refreshUI()
	})
}

func (app *workbench) etcdToolbarAction(label string, icon *ui.SVG, disabled bool, action func()) {
	button := ui.Button("").Label(app.localized(label)).Tooltip(app.localized(label)).Style(s.Padding(8, 10))
	button.Children(func() {
		ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
			ui.Icon(icon).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
			ui.Text(app.localized(label))
		})
	})
	button.Disabled(disabled)
	button.OnClick(func() {
		defer app.refreshUI()
		action()
	})
}

func (app *workbench) etcdKeysWorkspace() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12, 4, 12), s.Gap(8), s.Align(s.Center)).Children(func() {
			count := fmt.Sprintf(app.localized("%d 个键"), len(app.etcdEntries))
			if app.etcdStartKey != "" {
				count = fmt.Sprintf(app.localized("已加载 %d 个键"), len(app.etcdEntries))
			}
			ui.Text(count).Style(s.TextColor(s.Palette.TextMuted), s.Grow(1), s.SingleLine(true))
			refresh := iconButton(app.localized("刷新 etcd 键"), actionIcons["refresh"]).Style(s.Width(32), s.Height(32), s.Padding(5))
			refresh.Disabled(app.busy || app.dialogOpen)
			refresh.OnClick(func() {
				defer app.refreshUI()
				app.refreshEtcd(true)
			})
			add := iconPrimaryButton(app.localized("新建 etcd 键"), actionIcons["add"]).Style(s.Width(32), s.Height(32), s.Padding(5))
			add.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
			add.OnClick(func() {
				defer app.refreshUI()
				app.beginEtcdCreateKey()
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(4, 12, 8, 12), s.Gap(8), s.Align(s.Center)).Children(func() {
			placeholder := "搜索 Key 路径，例如 /app/ 或 service"
			label := "搜索 etcd 键"
			if app.etcdGlobalSearch {
				placeholder = "搜索所有 Key"
				label = "全局搜索 etcd 键"
			}
			input := app.textInput(&app.etcdPrefix).
				Placeholder(app.localized(placeholder)).Style(s.Height(34), s.Padding(5, 10), s.Grow(1)).Label(app.localized(label))
			input.Disabled(app.busy || app.dialogOpen)
			if !app.etcdGlobalSearch {
				prefix := app.checkbox(&app.etcdUsePrefix, app.localized("前缀匹配"))
				prefix.Disabled(app.busy || app.dialogOpen)
			}
			search := iconButton(app.localized("搜索键"), actionIcons["search"]).Style(s.Width(34), s.Height(34), s.Padding(5))
			search.Disabled(app.busy || app.dialogOpen)
			search.OnClick(func() {
				app.refreshEtcd(true)
				app.refreshUI()
			})
		})
		app.splitHorizontal(&app.etcdPaneWidth, func() {
			app.etcdKeyListPane()
		}, func() {
			app.etcdKeyDetailPane()
		}).Style(s.Grow(1))
	})
}

func (app *workbench) etcdKeyListPane() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0)).Label(app.localized("etcd 键列表")).Children(func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(3, 6), s.Gap(2)).Children(func() {
				if app.busy && !app.etcdKeysLoaded {
					ui.Text(app.localized("正在读取 etcd 键…")).Style(s.TextColor(s.Palette.TextMuted), s.Padding(12, 8))
				} else if !app.etcdKeysLoaded {
					ui.Text(app.localized("输入键或前缀并搜索。 ")).Style(s.TextColor(s.Palette.TextMuted), s.Padding(12, 8))
				} else if len(app.filteredEtcdEntries()) == 0 {
					ui.Text(app.localized("没有匹配的键。 ")).Style(s.TextColor(s.Palette.TextMuted), s.Padding(12, 8))
				}
				for _, entry := range app.filteredEtcdEntries() {
					entry := entry
					button := ui.Button(entry.Key).Style(s.Width(s.Fill), s.Padding(6, 8)).Selected(entry.Key == app.etcdSelectedKey).Tooltip(entry.Key)
					button.Disabled(app.busy || app.dialogOpen)
					button.OnClick(func() {
						defer app.refreshUI()
						app.selectEtcdKey(entry.Key)
					})
				}
				if app.etcdStartKey != "" {
					more := iconButton(app.localized("继续读取下一页"), actionIcons["nextBatch"]).Style(s.Width(s.Fill), s.Height(32))
					more.Disabled(app.busy || app.dialogOpen)
					more.OnClick(func() {
						defer app.refreshUI()
						app.refreshEtcd(false)
					})
				}
			})
		})
	})
}

func (app *workbench) filteredEtcdEntries() []connection.EtcdEntry {
	query := strings.ToLower(strings.TrimSpace(app.etcdPrefix))
	entries := make([]connection.EtcdEntry, 0, len(app.etcdEntries))
	for _, entry := range app.etcdEntries {
		if query != "" && !strings.Contains(strings.ToLower(entry.Key), query) {
			continue
		}
		entries = append(entries, entry)
	}
	return entries
}

func (app *workbench) etcdKeyDetailPane() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
		if app.etcdSelectedKey == "" {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				ui.Text(app.localized("选择一个键查看值")).Style(s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		entry := app.selectedEtcdEntry()
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(entry.Key).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(2).Selectable()
			remove := iconButton(app.localized("删除此键…"), actionIcons["trash"])
			remove.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
			remove.OnClick(func() {
				defer app.refreshUI()
				app.previewDeleteEtcd()
			})
		})
		ui.Textf(app.localized("创建修订 %d · 修改修订 %d · 版本 %d · Lease ID %d"), entry.CreateRevision, entry.ModRevision, entry.Version, entry.Lease).Style(s.TextColor(s.Palette.TextMuted))
		if entry.Lease > 0 {
			if app.etcdLeaseInfoLoading {
				ui.Text(app.localized("正在读取租约 TTL…")).Style(s.TextColor(s.Palette.TextMuted))
			} else if app.etcdLeaseInfoErr != "" {
				ui.Text(app.localized("租约 TTL 暂不可用：") + app.etcdLeaseInfoErr).Style(s.TextColor(s.Palette.TextMuted))
			} else if app.etcdLeaseInfo.TTL < 0 {
				ui.Text(app.localized("租约已过期；键值等待服务端清理。 ")).Style(s.TextColor(s.Palette.Warning))
			} else {
				ui.Textf(app.localized("租约剩余 TTL %d 秒 · 授予 TTL %d 秒"), app.etcdLeaseInfo.TTL, app.etcdLeaseInfo.GrantedTTL).Style(s.TextColor(s.Palette.TextMuted))
			}
		}
		if entry.ValueTruncated {
			ui.Text(app.localized("值超过 1 MiB，编辑内容已截断。为避免覆盖，禁止保存。")).Style(s.TextColor(s.Palette.Warning))
		}
		value := app.textInput(&app.etcdValue).Placeholder(app.localized("键值")).Style(s.Width(s.Fill), s.Grow(1)).Label(app.localized("值"))
		value.Disabled(app.busy || app.dialogOpen || app.openedReadOnly || entry.ValueTruncated)
		lease := app.textInput(&app.etcdLease).Placeholder("0").Style(s.Width(180)).Label(app.localized("Lease ID（可选）"))
		lease.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
		if !app.openedReadOnly && !entry.ValueTruncated {
			ui.Row().Style(s.Gap(6)).Children(func() {
				preview := iconButton(app.localized("预览写入"), actionIcons["edit"])
				preview.Disabled(app.busy || app.dialogOpen)
				preview.OnClick(func() {
					defer app.refreshUI()
					app.previewEtcdWrite()
				})
				if app.etcdWriteReady {
					confirmation := app.etcdWriteConfirmation
					if !confirmation.matches(app.etcdSelectedKey, app.etcdValue, strings.TrimSpace(app.etcdLease), app.selectedEtcdEntry().Lease) {
						ui.Text(app.localized("待确认内容已变化，请重新预览写入。 ")).Style(s.TextColor(s.Palette.Warning))
					} else {
						ui.Text(app.localized("写入目标：") + confirmation.Key).Style(s.TextColor(s.Palette.TextMuted))
						if confirmation.ExistingLeaseID > 0 && confirmation.LeaseID != strconv.FormatInt(confirmation.ExistingLeaseID, 10) {
							if confirmation.LeaseID == "" {
								ui.Textf(app.localized("写入后将移除现有租约（Lease ID %d）"), confirmation.ExistingLeaseID).Style(s.TextColor(s.Palette.Warning))
							} else {
								ui.Textf(app.localized("写入后将替换现有租约（Lease ID %d）为 Lease ID %s"), confirmation.ExistingLeaseID, confirmation.LeaseID).Style(s.TextColor(s.Palette.Warning))
							}
						}
						ui.Textf(app.localized("待写入值（%d 字节）"), len(confirmation.Value)).Style(s.TextColor(s.Palette.TextMuted))
						ui.Text(truncateText(confirmation.Value, 4096)).Selectable()
						commit := iconPrimaryButton(app.localized("确认写入"), actionIcons["save"])
						commit.Disabled(app.busy || app.dialogOpen)
						commit.OnClick(func() {
							defer app.refreshUI()
							app.commitEtcdValue()
						})
					}
				}
			})
			ui.Row().Style(s.Gap(6)).Children(func() {
				deletePrefix := app.checkbox(&app.etcdDeletePrefix, app.localized("按前缀删除"))
				deletePrefix.Disabled(app.busy || app.dialogOpen)
				previewDelete := iconButton(app.localized("预览删除影响"), actionIcons["trash"])
				previewDelete.Disabled(app.busy || app.dialogOpen || app.etcdDeleteTarget() == "" || (app.etcdDeletePrefix && app.etcdPrefix == ""))
				previewDelete.OnClick(func() {
					defer app.refreshUI()
					app.previewDeleteEtcd()
				})
			})
			if app.etcdDeleteReady {
				if app.etcdDeleteTargetPrefix {
					ui.Textf(app.localized("将删除前缀 %q 匹配的 %d 个键。"), app.etcdDeleteTargetKey, app.etcdDeleteCount).Style(s.TextColor(s.Palette.Warning))
				} else {
					ui.Textf(app.localized("将删除键 %q。"), app.etcdDeleteTargetKey).Style(s.TextColor(s.Palette.Warning))
				}
				remove := iconPrimaryButton(app.localized("确认删除"), actionIcons["trash"])
				remove.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				remove.OnClick(func() {
					defer app.refreshUI()
					app.deleteEtcdKeys()
				})
			}
		}
		app.etcdWatchControls()
	})
}

func (app *workbench) etcdWatchControls() {
	ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
		ui.Text(app.localized("Watch")).Style(s.FontWeight(s.Bold))
		revision := app.textInput(&app.etcdWatchRevision).Placeholder(app.localized("留空从当前开始；或输入起始 revision")).Style(s.Width(200)).Label(app.localized("起始 revision"))
		revision.Disabled(app.busy || app.dialogOpen || app.etcdWatching)
		if app.etcdWatching {
			stop := iconButton(app.localized("停止 Watch"), actionIcons["stop"])
			stop.OnClick(func() {
				defer app.refreshUI()
				app.stopEtcdWatch()
			})
		} else {
			start := iconButton(app.localized("开始 Watch 当前键/前缀"), actionIcons["play"])
			start.Disabled(app.busy || app.dialogOpen)
			start.OnClick(func() {
				defer app.refreshUI()
				app.startEtcdWatch()
			})
		}
	})
	ui.ScrollView().Style(s.Height(150)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			for _, event := range app.etcdWatchEvents {
				line := fmt.Sprintf("%s · revision %d · %s", event.Type, event.Revision, event.Key)
				if event.Err != nil {
					line = app.localized("Watch 错误：") + safeerror.Display(event.Err)
				} else {
					line += " → " + event.Value
					if event.ValueTruncated {
						line += app.localized("…（值已截断，超过 1 MiB）")
					}
				}
				ui.Text(line).Selectable()
			}
		})
	})
}
