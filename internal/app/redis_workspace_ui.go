package app

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/connection"
	"github.com/magalab/dbl/internal/databaseicons"
)

func (app *workbench) redisWorkspace() {
	app.redisTTLNow = time.Now()
	app.ensureRedisTTLRefresh()
	if app.redisDeleteConfirmKey != "" && !app.dialogOpen {
		ui.Shortcut(0, ui.KeyEscape, func() {
			app.cancelRedisDeleteConfirmation()
			app.refreshUI()
		})
	}
	app.splitHorizontal(&app.redisKeyListWidth, func() {
		app.redisKeyListPane()
	}, func() {
		app.redisKeyDetailPane()
	}).Style(s.Grow(1))
}

func (app *workbench) redisInstanceOverview() {
	c := ui.Current()
	id := app.openedConnectionID
	live := app.liveConnections[id]
	profile := live.profile
	if !live.redisInfoRead && !live.redisInfoLoading {
		app.refreshRedisInstance()
		live = app.liveConnections[id]
	}
	theme := c.Theme()
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Align(s.Center), s.Padding(16, 24)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(760), s.MaxWidth(s.Percent(100)), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
					name, address := profile.Name, profileEndpoint(profile)
					if name == "" {
						name = "Redis"
					}
					if icon, color, ok := databaseicons.Icon(string(connection.DriverRedis)); ok {
						ui.Icon(icon).Style(s.Width(24), s.Height(24), s.NoShrink(true), s.TextColor(color))
					}
					ui.Text(name).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.FontSize(theme.FontSize+6), s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(1)
					if address != "" {
						ui.Text(address).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(s.Palette.TextMuted)).Tooltip(address)
					}
				})
				ui.Text(app.localized("已连接")).Style(s.TextColor(s.Palette.Success))
				iconButton(app.localized("刷新 Redis 指标"), actionIcons["refresh"]).Style(s.BorderWidth(0)).
					Disabled(live.redisInfoLoading).OnClick(func() {
					app.refreshRedisInstance()
				})
			})
			if live.redisInfoLoading {
				ui.Text(app.localized("正在读取 Redis 指标…")).Style(s.TextColor(s.Palette.TextMuted)).Role(ui.RoleStatus)
			}
			if live.redisInfoError != "" {
				ui.Text(app.localized("无法读取 Redis 指标，请检查 INFO 权限。")).Style(s.TextColor(s.Palette.Warning))
				ui.Text(live.redisInfoError).Style(s.TextColor(s.Palette.TextMuted)).Selectable()
			}
			if len(live.redisInfo) > 0 {
				app.redisInfoMetrics(live.redisInfo)
				app.redisInfoDetails(id, live.redisInfo)
			}
		})
	})
}

type redisMetric struct {
	label, value string
	icon         *ui.SVG
}

func redisMetrics(sections []connection.RedisInfoSection) []redisMetric {
	fields := make(map[string]string)
	keyCount := "—"
	var keys uint64
	for _, section := range sections {
		if strings.EqualFold(section.Name, "keyspace") {
			keyCount = "0"
			for _, field := range section.Fields {
				if !strings.HasPrefix(field.Name, "db") {
					continue
				}
				value, _, _ := strings.Cut(field.Value, ",")
				if count, ok := strings.CutPrefix(value, "keys="); ok {
					n, err := strconv.ParseUint(count, 10, 64)
					if err == nil {
						keys += n
					}
				}
			}
			keyCount = strconv.FormatUint(keys, 10)
		}
		for _, field := range section.Fields {
			fields[field.Name] = field.Value
		}
	}
	hitRate := "—"
	hits, hitErr := strconv.ParseUint(fields["keyspace_hits"], 10, 64)
	misses, missErr := strconv.ParseUint(fields["keyspace_misses"], 10, 64)
	if total := float64(hits) + float64(misses); hitErr == nil && missErr == nil && total > 0 {
		hitRate = fmt.Sprintf("%.2f%%", float64(hits)/total*100)
	}
	value := func(name string) string {
		if fields[name] != "" {
			return fields[name]
		}
		return "—"
	}
	return []redisMetric{
		{"主机总内存", value("total_system_memory_human"), actionIcons["system"]},
		{"Redis 已用内存", value("used_memory_human"), actionIcons["memory"]},
		{"累计命令数", value("total_commands_processed"), actionIcons["terminal"]},
		{"缓存命中率", hitRate, actionIcons["target"]},
		{"实例键数量", keyCount, treeItemIcons["key"]},
		{"客户端连接数", value("connected_clients"), treeItemIcons["users"]},
	}
}

func (app *workbench) redisInfoMetrics(sections []connection.RedisInfoSection) {
	c := ui.Current()
	theme := c.Theme()
	ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.GapX(8), s.GapY(8), s.Width(s.Fill)).Children(func() {
		for _, metric := range redisMetrics(sections) {
			label := app.localized(metric.label)
			ui.Row().Style(s.Width(s.Fill), s.MinHeight(36), s.Padding(6, 10), s.Gap(8), s.Align(s.Center), s.Background(s.Palette.
				Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Radius(theme.Radius)).
				Role(ui.RoleGroup).Label(label).Tooltip(label).Children(func() {
				ui.Icon(metric.icon).Style(s.Width(16), s.Height(16), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
				ui.Spacer()
				ui.Text(metric.value).Style(s.SingleLine(true), s.NoShrink(true), s.FontWeight(s.Bold)).Selectable()
			})
		}
	})
}

func (app *workbench) redisInfoDetails(_ string, sections []connection.RedisInfoSection) {
	c := ui.Current()
	theme := c.Theme()
	sectionsWithFields := make([]connection.RedisInfoSection, 0, len(sections))
	for _, section := range sections {
		if len(section.Fields) > 0 {
			sectionsWithFields = append(sectionsWithFields, section)
		}
	}
	if len(sectionsWithFields) == 0 {
		return
	}
	initialSection := sectionsWithFields[0].Name
	for _, section := range sectionsWithFields {
		if strings.EqualFold(section.Name, "server") {
			initialSection = section.Name
			break
		}
	}
	sectionSig := ui.NewSignal(initialSection)
	searchSig := ui.NewSignal("")
	panel := ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Gap(8))
	panel.Children(func() {
		ui.Text(app.localized("Redis 指标详情")).Style(s.FontWeight(s.Bold)).Role(ui.RoleHeading).Level(2)
		ui.SearchField(searchSig).
			Placeholder(app.localized("搜索 Redis 指标")).Style(s.Width(s.Fill)).Label(app.localized("搜索 Redis 指标"))
		const groupHeight, groupGap, groupPadding = 30, 2, 3
		detailHeight := float32(len(sectionsWithFields)*groupHeight + (len(sectionsWithFields)-1)*groupGap + 2*(groupPadding+1))
		ui.Dynamic(func() {
			query := strings.ToLower(strings.TrimSpace(searchSig.Get()))
			currentSection := sectionSig.Get()
			selected := 0
			for index, section := range sectionsWithFields {
				if section.Name == currentSection {
					selected = index
					break
				}
			}
			ui.Row().Style(s.Grow(1), s.MinHeight(0), s.MaxHeight(max(detailHeight, 112)), s.Width(s.Fill), s.Gap(10), s.Align(s.Stretch)).Children(func() {
				ui.ScrollView().Style(s.Width(156), s.MinHeight(0), s.NoShrink(true), s.Padding(groupPadding), s.BorderWidth(1), s.BorderColor(s.Palette.
					Border), s.Radius(theme.Radius), s.Overflow(s.Clip)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(groupGap)).Children(func() {
						for index, section := range sectionsWithFields {
							secName := section.Name
							name := app.redisInfoSectionName(secName)
							active := query == "" && index == selected
							button := ui.Button("").Style(s.Width(s.Fill), s.Height(groupHeight), s.Padding(3, 8), s.BorderWidth(0)).
								Label(name).Selected(active)
							button.Children(func() {
								ui.Text(name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
								countColor := s.Palette.TextMuted
								if active {
									countColor = s.Palette.AccentText
								}
								ui.Text(fmt.Sprint(len(section.Fields))).Style(s.TextColor(countColor))
							})
							button.OnClick(func() {
								sectionSig.Set(secName)
								searchSig.Set("")
							})
						}
					})
				})
				app.redisInfoTable(sectionsWithFields, selected, query)
			})
		})
	})
}

func (app *workbench) redisInfoTable(sections []connection.RedisInfoSection, selected int, query string) {
	c := ui.Current()
	theme := c.Theme()
	type metricRow struct {
		index int
		group string
		field connection.RedisInfoField
	}
	var rows []metricRow
	if query == "" {
		sections = sections[selected : selected+1]
	}
	for _, section := range sections {
		name := app.redisInfoSectionName(section.Name)
		groupMatches := strings.Contains(strings.ToLower(section.Name), query) || strings.Contains(strings.ToLower(name), query)
		for _, field := range section.Fields {
			if groupMatches || strings.Contains(strings.ToLower(field.Name), query) || strings.Contains(strings.ToLower(field.Value), query) {
				rows = append(rows, metricRow{index: len(rows), group: name, field: field})
			}
		}
	}
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(theme.Radius), s.Overflow(s.Clip)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(30), s.Padding(0, 8), s.Gap(8), s.Align(s.Center), s.Background(s.Palette.Surface)).Children(func() {
			if query != "" {
				ui.Text(app.localized("分组")).Style(s.Width(s.Percent(22)), s.MinWidth(0), s.TextColor(s.Palette.TextMuted))
			}
			ui.Text(app.localized("指标")).Style(s.Width(s.Percent(41)), s.MinWidth(0), s.TextColor(s.Palette.TextMuted))
			ui.Text(app.localized("值")).Style(s.Grow(1), s.MinWidth(0), s.TextColor(s.Palette.TextMuted))
		})
		if len(rows) == 0 {
			ui.Text(app.localized("没有匹配的 Redis 指标")).Style(s.Padding(12), s.TextColor(s.Palette.TextMuted))
			return
		}
		ui.List(rows, func(r metricRow) int { return r.index }, func(entry metricRow, _ ui.ListRow) {
			row := ui.Row().Style(s.Width(s.Fill), s.Padding(5, 8), s.Gap(8), s.Align(s.Center))
			if entry.index%2 == 1 {
				row.Style(s.Background(theme.Surface.Mix(theme.Background, 0.5)))
			}
			row.Children(func() {
				if query != "" {
					ui.Text(entry.group).Style(s.Width(s.Percent(22)), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(s.Palette.TextMuted))
				}
				ui.Text(entry.field.Name).Style(s.Width(s.Percent(41)), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).Tooltip(entry.field.Name)
				ui.Text(entry.field.Value).Style(s.Grow(1), s.MinWidth(0)).Selectable()
			})
		}).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Overflow(s.Clip))
	})
}
