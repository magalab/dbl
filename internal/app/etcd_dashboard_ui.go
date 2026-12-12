package app

import (
	"fmt"
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (app *workbench) etcdDashboardWorkspace() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(app.localized("集群概览")).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(2)
			if app.etcdDashboard.Metrics.SampledAt.IsZero() == false {
				ui.Textf(app.localized("采集于 %s"), app.etcdDashboard.Metrics.SampledAt.Local().Format("15:04:05")).Style(s.TextColor(s.Palette.TextMuted))
			}
			refresh := iconButton(app.localized("刷新仪表盘"), actionIcons["refresh"])
			refresh.Disabled(app.etcdDashboardLoading || app.busy || app.dialogOpen)
			refresh.OnClick(func() {
				defer app.refreshUI()
				app.refreshEtcdDashboard()
			})
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(12)).Children(func() {
				ui.Text(app.localized("可访问成员数仅表示当前客户端能够读取的成员状态，不代表 etcd 集群 Quorum 健康检查。")).Style(s.TextColor(s.Palette.TextMuted))
				if app.etcdDashboardLoading {
					ui.Text(app.localized("正在读取集群状态…")).Style(s.TextColor(s.Palette.TextMuted))
					return
				}
				if app.etcdDashboardError != "" {
					ui.Text(app.localized("读取仪表盘失败：") + app.etcdDashboardError).Style(s.TextColor(s.Palette.Danger))
					return
				}
				app.etcdDashboardSummary()
				app.etcdDashboardMembers()
				app.etcdDashboardAlarms()
				app.etcdDashboardMetrics()
			})
		})
	})
}

func (app *workbench) etcdDashboardSummary() {
	dashboard := app.etcdDashboard
	reachable := 0
	leader, size := "—", "—"
	var maxSize int64
	var version string
	for _, member := range dashboard.Members {
		if member.Reachable {
			maxSize = max(maxSize, member.BackendSize)
			reachable++
			if version == "" {
				version = member.Version
			}
			if member.ReportedMemberID == member.LeaderID && member.LeaderID != 0 {
				leader = fmt.Sprintf("%d", member.LeaderID)
			}
		}
	}
	if maxSize > 0 {
		size = formatIECBytes(maxSize)
	}
	if version == "" {
		version = "—"
	}
	if len(dashboard.Members) == 0 {
		leader = "—"
	}
	accessibleLabel := app.localized("客户端可访问成员")
	if dashboard.MemberListErr != "" {
		accessibleLabel = app.localized("客户端可访问端点")
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		app.etcdDashboardStat(accessibleLabel, fmt.Sprintf("%d / %d", reachable, len(dashboard.Members)))
		app.etcdDashboardStat(app.localized("Leader ID"), leader)
		app.etcdDashboardStat(app.localized("Key revision"), fmt.Sprintf("%d", dashboard.Revision))
		app.etcdDashboardStat(app.localized("告警数"), fmt.Sprintf("%d", len(dashboard.Alarms)))
	})
	ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		app.etcdDashboardStat(app.localized("集群 ID"), fmt.Sprintf("%d", dashboard.ClusterID))
		app.etcdDashboardStat(app.localized("etcd 版本"), version)
		auth := app.localized("未启用")
		if dashboard.AuthEnabled {
			auth = app.localized("已启用")
		}
		if dashboard.AuthStatusErr != "" {
			auth = app.localized("不可读取")
		}
		app.etcdDashboardStat(app.localized("认证"), auth)
		app.etcdDashboardStat(app.localized("认证 revision"), fmt.Sprintf("%d", dashboard.AuthRevision))
	})
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text(app.localized("最大成员数据库大小")).Style(s.TextColor(s.Palette.TextMuted))
		ui.Text(size).Selectable()
	})
	if dashboard.MemberListErr != "" {
		ui.Text(app.localized("读取成员列表失败：") + dashboard.MemberListErr).Style(s.TextColor(s.Palette.Warning))
	}
}

func (app *workbench) etcdDashboardStat(label, value string) {
	c := ui.Current()
	ui.Column().Style(s.Grow(1), s.MinWidth(130), s.Padding(10), s.Gap(5), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Children(func() {
		ui.Text(label).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		ui.Text(value).Style(s.FontWeight(s.Bold), s.SingleLine(true)).Tooltip(value)
	})
}

func (app *workbench) etcdDashboardMembers() {
	c := ui.Current()
	dashboard := app.etcdDashboard
	ui.Column().Style(s.Width(s.Fill), s.Padding(10), s.Gap(7), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Children(func() {
		ui.Text(app.localized("端点 / 成员")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(3)
		if len(dashboard.Members) == 0 {
			if dashboard.MemberListErr == "" {
				ui.Text(app.localized("没有返回成员信息。 ")).Style(s.TextColor(s.Palette.TextMuted))
			}
			return
		}
		for _, member := range dashboard.Members {
			member := member
			name := member.Name
			if name == "" {
				name = fmt.Sprintf("member-%d", member.ID)
			}
			status := app.localized("不可访问")
			if member.Reachable {
				status = app.localized("可访问")
			}
			ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(5), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Textf("%s · ID %d", name, member.ID).Style(s.FontWeight(s.Bold), s.Grow(1), s.SingleLine(true)).Tooltip(name)
					ui.Text(status).Style(s.TextColor(s.Palette.TextMuted))
					if member.Reachable && !app.openedReadOnly && member.Endpoint != "" {
						compact := iconButton(app.localized("整理此成员后端数据库"), actionIcons["settings"]).Style(s.Width(30), s.Height(30), s.Padding(4))
						compact.Disabled(app.busy || app.dialogOpen)
						compact.OnClick(func() {
							defer app.refreshUI()
							app.confirmEtcdDefragment(member.Endpoint)
						})
					}
				})
				details := fmt.Sprintf(app.localized("版本 %s · Leader %d · revision %d · Raft term %d · index %d / applied %d"), member.Version, member.LeaderID, member.Revision, member.RaftTerm, member.RaftIndex, member.RaftAppliedIndex)
				ui.Text(details).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true)).Tooltip(details)
				if member.Endpoint != "" {
					ui.Text(member.Endpoint).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true)).Tooltip(member.Endpoint)
				}
				if member.BackendSize > 0 || member.BackendSizeQuota > 0 {
					ui.Textf(app.localized("后端已用 %s / 数据库大小 %s / 配额 %s"), formatIECBytes(member.BackendSizeInUse), formatIECBytes(member.BackendSize), formatIECBytes(member.BackendSizeQuota)).Style(s.TextColor(s.Palette.TextMuted))
				}
				if member.StatusError != "" {
					ui.Text(app.localized("读取状态失败：") + member.StatusError).Style(s.TextColor(s.Palette.Warning))
				}
				for _, serverError := range member.ServerErrors {
					ui.Text(serverError).Style(s.TextColor(s.Palette.Warning))
				}
				if len(member.ClientURLs) > 0 {
					ui.Text(app.localized("客户端 URL：") + strings.Join(member.ClientURLs, ", ")).Style(s.TextColor(s.Palette.TextMuted))
				}
			})
		}
	})
}

func (app *workbench) etcdDashboardAlarms() {
	c := ui.Current()
	dashboard := app.etcdDashboard
	ui.Column().Style(s.Width(s.Fill), s.Padding(10), s.Gap(6), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Children(func() {
		ui.Text(app.localized("集群告警")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(3)
		if dashboard.AlarmListErr != "" {
			ui.Text(app.localized("读取告警失败：") + dashboard.AlarmListErr).Style(s.TextColor(s.Palette.Warning))
			return
		}
		if len(dashboard.Alarms) == 0 {
			ui.Text(app.localized("当前没有活动告警。 ")).Style(s.TextColor(s.Palette.TextMuted))
			return
		}
		for _, alarm := range dashboard.Alarms {
			alarm := alarm
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Icon(actionIcons["warning"]).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Warning))
				ui.Textf("%s · member %d", alarm.Type, alarm.MemberID).Style(s.Grow(1))
				if !app.openedReadOnly {
					disarm := iconButton(app.localized("请求解除告警"), actionIcons["check"])
					disarm.Disabled(app.busy || app.dialogOpen)
					disarm.OnClick(func() {
						defer app.refreshUI()
						app.confirmEtcdAlarmDisarm(alarm)
					})
				}
			})
		}
	})
}

func (app *workbench) etcdDashboardMetrics() {
	c := ui.Current()
	metrics := app.etcdDashboard.Metrics
	ui.Column().Style(s.Width(s.Fill), s.Padding(10), s.Gap(8), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(c.Theme().Radius)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(app.localized("Prometheus 运行指标")).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(3)
			if metrics.Endpoint != "" {
				ui.Text(metrics.Endpoint).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true)).Tooltip(metrics.Endpoint)
			}
		})
		if !metrics.Available {
			message := app.localized("指标端点暂不可用。 ")
			if metrics.Error != "" {
				message += metrics.Error
			}
			ui.Text(message).Style(s.TextColor(s.Palette.TextMuted))
			return
		}
		ui.Text(app.localized("指标来自 etcd /metrics；速率类数据需比较两次采样。 ")).Style(s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			app.etcdDashboardStat(app.localized("运行时长"), formatDuration(metrics.UptimeSeconds))
			app.etcdDashboardStat(app.localized("后端使用率"), percent(metrics.BackendSizeInUse, metrics.BackendQuota))
			app.etcdDashboardStat(app.localized("驻留内存"), formatIECBytes(int64(metrics.ResidentMemoryBytes)))
			app.etcdDashboardStat(app.localized("Goroutine"), compactFloat(metrics.Goroutines))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			app.etcdDashboardStat(app.localized("Leader 变更累计"), compactFloat(metrics.LeaderChanges))
			app.etcdDashboardStat(app.localized("待处理 Proposal"), compactFloat(metrics.ProposalsPending))
			app.etcdDashboardStat(app.localized("失败 Proposal"), compactFloat(metrics.ProposalsFailed))
			app.etcdDashboardStat(app.localized("gRPC 失败累计"), compactFloat(metrics.GRPCFailuresTotal))
		})
		requestRate, failureRate := "—", "—"
		if app.etcdMetricsRateAvailable {
			requestRate = fmt.Sprintf("%.1f/s", app.etcdGRPCRequestRate)
			failureRate = fmt.Sprintf("%.2f%%", app.etcdGRPCFailureRate)
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			app.etcdDashboardStat(app.localized("gRPC 请求速率"), requestRate)
			app.etcdDashboardStat(app.localized("gRPC 失败率"), failureRate)
			app.etcdDashboardStat(app.localized("已提交 Proposal"), compactFloat(metrics.ProposalsCommitted))
			app.etcdDashboardStat(app.localized("已应用 Proposal"), compactFloat(metrics.ProposalsApplied))
		})
		if metrics.Error != "" {
			ui.Text(metrics.Error).Style(s.TextColor(s.Palette.Warning))
		}
	})
}

func formatDuration(seconds float64) string {
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds < 0 {
		return "—"
	}
	duration := time.Duration(seconds * float64(time.Second))
	hours := int64(duration.Hours())
	if hours >= 24 {
		return fmt.Sprintf("%dd %dh", hours/24, (hours % 24))
	}
	return fmt.Sprintf("%dh %dm", hours, int64(duration.Minutes())%60)
}

func percent(used, quota float64) string {
	if quota <= 0 || math.IsNaN(used) || math.IsInf(used, 0) {
		return "—"
	}
	return fmt.Sprintf("%.1f%%", used/quota*100)
}

func compactFloat(value float64) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return "—"
	}
	if math.Abs(value) >= 1_000_000 {
		return fmt.Sprintf("%.1fM", value/1_000_000)
	}
	if math.Abs(value) >= 10_000 {
		return fmt.Sprintf("%.1fk", value/1_000)
	}
	return fmt.Sprintf("%.0f", value)
}

func formatIECBytes(value int64) string {
	if value < 0 {
		return "—"
	}
	units := []string{"B", "KiB", "MiB", "GiB", "TiB"}
	amount := float64(value)
	unit := 0
	for amount >= 1024 && unit < len(units)-1 {
		amount /= 1024
		unit++
	}
	if unit == 0 {
		return fmt.Sprintf("%d %s", value, units[unit])
	}
	return fmt.Sprintf("%.1f %s", amount, units[unit])
}
