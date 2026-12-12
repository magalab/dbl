package app

import (
	"fmt"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (app *workbench) redisKeyListPane() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0)).Label(app.localized("Redis 键列表")).Children(func() {
		ui.Row().Style(s.Padding(8, 8, 5, 8), s.Gap(4), s.Align(s.Center)).Children(func() {
			countLabel := fmt.Sprintf(app.localized("%d 个键"), len(app.redisKeys))
			if app.redisHasMore {
				countLabel = fmt.Sprintf(app.localized("已加载 %d 个键"), len(app.redisKeys))
			}
			ui.Text(countLabel).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			if app.redisKeySelection.Len() > 0 {
				ui.Textf(app.localized("已选择 %d 个键"), app.redisKeySelection.Len()).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1))
			} else {
				ui.Spacer().Style(s.Grow(1))
			}
			selectAllLabel := app.localized("全选")
			if len(app.redisKeys) > 0 && app.redisKeySelection.Len() == len(app.redisKeys) {
				selectAllLabel = app.localized("取消全选")
			}
			selectAll := ui.Button(selectAllLabel).Style(s.Padding(4, 7))
			selectAll.Disabled(app.busy || app.dialogOpen || len(app.redisKeys) == 0)
			selectAll.OnClick(func() {
				defer app.refreshUI()
				app.selectAllRedisKeys()
			})
			if app.redisKeySelection.Len() > 0 && app.redisKeySelection.Len() < len(app.redisKeys) {
				clear := iconButton(app.localized("清除选择"), actionIcons["close"]).Style(s.Width(30), s.Height(30), s.Padding(4))
				clear.Disabled(app.busy || app.dialogOpen)
				clear.OnClick(func() {
					defer app.refreshUI()
					app.redisKeySelection.Clear()
				})
			}
			if app.redisKeySelection.Len() > 0 {
				remove := iconButton(fmt.Sprintf(app.localized("删除所选键 (%d)"), app.redisKeySelection.Len()), actionIcons["trash"]).Style(s.Width(30), s.Height(30), s.Padding(4))
				remove.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
				remove.OnClick(func() {
					defer app.refreshUI()
					app.confirmDeleteSelectedRedisKeys()
				})
			}
			refresh := iconButton(app.localized("刷新"), actionIcons["refresh"]).Style(s.Width(30), s.Height(30), s.Padding(4))
			refresh.Disabled(app.busy || app.dialogOpen)
			refresh.OnClick(func() {
				defer app.refreshUI()
				app.scanRedis(true)
			})
			add := iconButton(app.localized("新增 Redis 键"), actionIcons["add"]).Style(s.Width(30), s.Height(30), s.Padding(4))
			add.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
			add.OnClick(func() {
				app.beginRedisKeyCreation()
			})
		})
		ui.Row().Style(s.Padding(0, 8, 8, 8), s.Gap(5)).Children(func() {
			match := app.textInput(&app.redisMatch).Placeholder(app.localized("键前缀 / 匹配模式")).Style(s.Height(32), s.Padding(4, 8), s.Grow(1)).Label(app.localized("键前缀 / 匹配模式"))
			match.Disabled(app.busy || app.dialogOpen)
			search := iconButton(app.localized("搜索"), actionIcons["search"]).Style(s.Width(30), s.Height(32), s.Padding(4))
			search.Disabled(app.busy || app.dialogOpen)
			search.OnClick(func() {
				app.scanRedis(true)
				app.refreshUI()
			})
		})
		ui.Row().Style(s.Padding(0, 8, 5, 8), s.Gap(4), s.Align(s.Center)).Children(func() {
			flat := ui.Button(app.localized("平铺列表")).Style(s.Padding(3, 7)).Selected(!app.redisGroupByPrefix)
			flat.Disabled(app.busy || app.dialogOpen)
			flat.OnClick(func() {
				app.cancelRedisDeleteConfirmation()
				app.redisGroupByPrefix = false
				app.refreshUI()
			})
			grouped := ui.Button(app.localized("前缀分组")).Style(s.Padding(3, 7)).Selected(app.redisGroupByPrefix)
			grouped.Disabled(app.busy || app.dialogOpen)
			grouped.OnClick(func() {
				app.cancelRedisDeleteConfirmation()
				app.redisGroupByPrefix = true
				app.refreshUI()
			})
			if app.redisGroupByPrefix {
				separator := app.textInput(&app.redisGroupDelimiter).Placeholder(":").Style(s.Width(48), s.Height(28), s.Padding(2, 5)).Label(app.localized("分组分隔符"))
				separator.Disabled(app.busy || app.dialogOpen)
				separator.OnChange(func() { app.refreshUI() })
			}
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(2, 5), s.Gap(1)).Children(func() {
				if len(app.redisKeys) == 0 && app.busy {
					ui.Text(app.localized("正在读取 Redis 键…")).Style(s.TextColor(s.Palette.TextMuted), s.Padding(12, 8))
				} else if len(app.redisKeys) == 0 {
					ui.Text(app.localized("没有匹配的键。")).Style(s.TextColor(s.Palette.TextMuted), s.Padding(12, 8))
				}
				if app.redisGroupByPrefix && app.redisGroupDelimiter != "" {
					for _, node := range buildRedisKeyTree(app.redisKeys, app.redisGroupDelimiter) {
						app.renderRedisKeyTreeNode(node, 0)
					}
				} else {
					for _, key := range app.redisKeys {
						app.redisKeyRow(key, key, 0)
					}
				}
				if app.redisHasMore {
					more := ui.Button(app.localized("继续扫描")).Style(s.Width(s.Fill))
					more.Disabled(app.busy || app.dialogOpen)
					more.OnClick(func() {
						defer app.refreshUI()
						app.scanRedis(false)
					})
				}
			})
		})
	})
}

type redisKeyTreeNode struct {
	name     string
	path     string
	key      string
	hasKey   bool
	keys     []string
	children map[string]*redisKeyTreeNode
}

func buildRedisKeyTree(keys []string, delimiter string) []*redisKeyTreeNode {
	root := &redisKeyTreeNode{children: make(map[string]*redisKeyTreeNode)}
	for _, key := range keys {
		parts := strings.Split(key, delimiter)
		parent := root
		path := ""
		for index, part := range parts {
			if index == 0 {
				path = part
			} else {
				path += delimiter + part
			}
			node := parent.children[part]
			if node == nil {
				node = &redisKeyTreeNode{name: part, path: path, children: make(map[string]*redisKeyTreeNode)}
				parent.children[part] = node
			}
			node.keys = append(node.keys, key)
			if index == len(parts)-1 {
				node.key = key
				node.hasKey = true
			}
			parent = node
		}
	}
	return sortedRedisKeyTreeChildren(root)
}

func sortedRedisKeyTreeChildren(node *redisKeyTreeNode) []*redisKeyTreeNode {
	children := make([]*redisKeyTreeNode, 0, len(node.children))
	for _, child := range node.children {
		children = append(children, child)
	}
	sort.Slice(children, func(i, j int) bool { return children[i].name < children[j].name })
	return children
}

func (app *workbench) renderRedisKeyTreeNode(node *redisKeyTreeNode, depth int) {
	if len(node.children) == 0 {
		if node.hasKey {
			app.redisKeyRow(node.key, redisTreeNodeLabel(node.name), depth)
		}
		return
	}

	selectedCount := 0
	for _, key := range node.keys {
		if app.redisKeySelection.Has(key) {
			selectedCount++
		}
	}
	selected := selectedCount == len(node.keys) && len(node.keys) > 0
	rowActionClicked := false
	expanded, hasExpandedState := app.redisGroupExpanded[node.path]
	if !hasExpandedState {
		expanded = true
	}
	groupLabel := redisTreeNodeLabel(node.name)
	selectedSig := ui.NewSignal(selected)
	item := ui.Button("").Label(fmt.Sprintf("%s (%d)", node.path, len(node.keys))).Tooltip(node.path).Style(s.Width(s.Fill), s.Padding(4, 6))
	item.Disabled(app.busy || app.dialogOpen)
	item.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(float32(depth*14)), s.NoShrink(true))
			check := ui.Checkbox(selectedSig, "").Label(app.localized("选择分组") + " " + node.path)
			if selectedCount > 0 && selectedCount < len(node.keys) {
				check.AccessMixed(true)
			}
			check.Disabled(app.busy || app.dialogOpen)
			check.OnChange(func() {
				rowActionClicked = true
				for _, key := range node.keys {
					if selectedSig.Peek() {
						app.redisKeySelection.Add(key)
					} else {
						app.redisKeySelection.Remove(key)
					}
				}
				app.refreshUI()
			})
			arrow := "▸"
			if expanded {
				arrow = "▾"
			}
			ui.Text(arrow).Style(s.TextColor(s.Palette.TextMuted), s.Width(12), s.SingleLine(true))
			ui.Icon(treeItemIcons["schema"]).Style(s.Width(16), s.Height(16), s.TextColor(treeItemIconColors["schema"]))
			ui.Text(groupLabel).Style(s.SingleLine(true), s.Grow(1))
			ui.Textf("(%d)", len(node.keys)).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
	})
	item.OnClick(func() {
		if rowActionClicked {
			rowActionClicked = false
			return
		}
		if app.redisGroupExpanded == nil {
			app.redisGroupExpanded = make(map[string]bool)
		}
		app.redisGroupExpanded[node.path] = !expanded
		app.refreshUI()
	})
	if !expanded {
		return
	}
	if node.hasKey {
		app.redisKeyRow(node.key, redisTreeNodeLabel(node.name), depth+1)
	}
	for _, child := range sortedRedisKeyTreeChildren(node) {
		app.renderRedisKeyTreeNode(child, depth+1)
	}
}

func (app *workbench) redisKeyRow(key, label string, depth int) {
	if label == "" {
		label = "∅"
	}
	chosen := app.redisKeySelection.Has(key)
	confirmingDelete := app.redisDeleteConfirmKey == key
	rowActionClicked := false
	hovered := ui.NewSignal(false)
	item := ui.Button("").Label(key).Tooltip(key).Style(s.Width(s.Fill), s.Height(36), s.Padding(4, 6)).Selected(key == app.redisSelectedKey)
	item.OnHover(func(in bool) { hovered.Set(in) })
	item.Disabled(app.busy || app.dialogOpen)
	item.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(float32(depth*14)), s.NoShrink(true))
			ui.Box().Style(s.Width(18), s.Height(18), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Show(func() bool { return hovered.Get() || chosen || confirmingDelete }, func() {
					chosenSig := ui.NewSignal(chosen)
					check := ui.Checkbox(chosenSig, "").Label(app.localized("选择键")+" "+key).Style(s.Width(18), s.Height(18), s.Padding(0))
					check.Disabled(app.busy || app.dialogOpen)
					check.OnChange(func() {
						rowActionClicked = true
						if chosenSig.Peek() {
							app.redisKeySelection.Add(key)
						} else {
							app.redisKeySelection.Remove(key)
						}
						app.refreshUI()
					})
				}, func() {
					ui.Icon(treeItemIcons["key"]).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.Text(label).Style(s.SingleLine(true), s.Grow(1))
			if info, ok := app.redisKeyMetadata[key]; ok {
				typeColor := redisTypeColor(info.Type)
				ui.Text(info.Type).Style(s.TextColor(typeColor), s.Padding(2, 6), s.BorderWidth(1), s.BorderColor(typeColor.Alpha(0.35)), s.Radius(20), s.SingleLine(true))
				ttl, expiringSoon, expired := app.redisKeyTTLPresentation(key, info.TTL)
				ttlColor := s.Palette.TextMuted
				if expired {
					ttlColor = s.Palette.Danger
				} else if expiringSoon {
					ttlColor = s.Palette.Danger
				} else if info.TTL > 0 {
					ttlColor = s.Palette.Warning
				}
				ui.Text(app.localized(ttl)).Style(s.TextColor(ttlColor), s.Padding(2, 6), s.BorderWidth(1), s.BorderColor(ttlColor.Alpha(0.35)), s.Radius(20), s.SingleLine(true))
			} else {
				ui.Text("…").Style(s.TextColor(s.Palette.TextMuted))
			}
			if confirmingDelete {
				ui.Row().Style(s.Width(58), s.Height(26), s.Gap(4), s.NoShrink(true)).Children(func() {
					confirm := iconButton(app.localized("确认删除")+" "+key, actionIcons["trash"]).Style(
						s.Width(26), s.Height(26), s.Padding(3),
						s.TextColor(s.Palette.Danger), s.Background(s.Palette.Danger.Alpha(0.12)),
						s.BorderWidth(1), s.BorderColor(s.Palette.Danger.Alpha(0.5)),
					)
					confirm.Disabled(app.busy || app.dialogOpen || app.openedReadOnly)
					confirm.OnClick(func() {
						rowActionClicked = true
						store, connectionID := app.keyStore, app.openedConnectionID
						app.cancelRedisDeleteConfirmation()
						app.deleteRedisKeyConfirmed(key, store, connectionID)
						app.refreshUI()
					})
					cancel := iconButton(app.localized("取消删除")+" "+key, actionIcons["close"]).Style(s.Width(26), s.Height(26), s.Padding(3))
					cancel.Disabled(app.busy || app.dialogOpen)
					cancel.OnClick(func() {
						rowActionClicked = true
						app.cancelRedisDeleteConfirmation()
						app.refreshUI()
					})
				})
			} else {
				ui.Show(func() bool { return hovered.Get() && !app.openedReadOnly }, func() {
					remove := iconButton(app.localized("删除 Redis 键")+" "+key, actionIcons["trash"]).Style(s.Width(26), s.Height(26), s.Padding(3))
					remove.Disabled(app.busy || app.dialogOpen)
					remove.OnClick(func() {
						rowActionClicked = true
						app.armRedisDeleteConfirmation(key)
						app.refreshUI()
					})
				}, func() {
					ui.Box().Style(s.Width(26), s.Height(26), s.NoShrink(true))
				})
			}
		})
	})
	item.OnClick(func() {
		if rowActionClicked {
			rowActionClicked = false
			return
		}
		if app.redisDeleteConfirmKey != "" {
			app.cancelRedisDeleteConfirmation()
		}
		app.inspectRedisKey(key)
		app.refreshUI()
	})
}

func redisTreeNodeLabel(label string) string {
	if label == "" {
		return "∅"
	}
	return label
}
