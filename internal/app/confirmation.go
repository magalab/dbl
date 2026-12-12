package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/magalab/dbl/internal/credentials"
	"github.com/magalab/dbl/internal/databaseicons"
)

func (app *workbench) requestConfirmation(title, message, detail string, buttons []string, primary int, onChoose func(int)) {
	if app.dialogOpen || len(buttons) == 0 {
		return
	}
	app.confirmation = &appConfirmation{
		title: title, message: message, detail: detail,
		buttons: append([]string(nil), buttons...), primary: primary, onChoose: onChoose,
	}
	app.confirmationOpen = true
	app.dialogOpen = true
}

func (app *workbench) resolveConfirmation(choice int) {
	request := app.confirmation
	app.confirmation = nil
	app.confirmationOpen = false
	app.dialogOpen = false
	if request != nil {
		clear(request.password)
		request.password = nil
		if request.onChoose != nil {
			request.onChoose(choice)
		}
	}
}

func (app *workbench) confirmationModal() {
	c := ui.Current()
	app.dialog(&app.confirmationOpen, func() {
		app.resolveConfirmation(0)
	}, func(_ ui.Element) {
		if app.confirmation == nil {
			return
		}
		request := app.confirmation
		dialogWidth := float32(480)
		if len(request.fields) > 0 || len(request.detail) > 600 {
			dialogWidth = 600
		}
		ui.Column().Style(s.Width(dialogWidth), s.MaxWidth(s.Percent(90)), s.Padding(18), s.Gap(12), s.Background(s.Palette.
			Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border), s.Radius(c.Theme().Radius+4)).
			Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					if icon, color, ok := databaseicons.Icon(request.driver); ok {
						driverLabel := welcomeDriverLabel(request.driver)
						ui.Icon(icon).Style(s.Width(20), s.Height(20), s.NoShrink(true), s.TextColor(color)).Label(driverLabel).Tooltip(driverLabel)
					}
					ui.Text(app.localized(request.title)).Style(s.FontWeight(s.Bold), s.Grow(1)).Role(ui.RoleHeading).Level(2)
					if len(request.fields) > 0 {
						iconButton(app.localized("关闭"), actionIcons["close"]).Style(s.BorderWidth(0)).OnClick(func() {
							app.resolveConfirmation(0)
							app.refreshUI()
						})
					}
				})
				ui.Text(app.localized(request.message))
				if len(request.fields) > 0 {
					ui.ScrollView().Style(s.MaxHeight(300)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
							for _, field := range request.fields {
								if field.label == "DSN" && request.passwordRef != "" && dsnSupportsPassword(request.driver) {
									app.connectionDSNField(field, request)
								} else {
									app.connectionOverviewField(field)
								}
							}
							if request.passwordRef != "" && !dsnSupportsPassword(request.driver) {
								app.instancePasswordRow(request)
							}
						})
					})
				}
				if request.detail != "" {
					ui.ScrollView().Style(s.MaxHeight(160), s.MinHeight(0)).Children(func() {
						ui.Text(request.detail).Selectable()
					})
				}
				if len(request.fields) == 0 {
					ui.Row().Style(s.Gap(8)).Children(func() {
						for index, label := range request.buttons {
							idx := index
							var button ui.Element
							if idx == request.primary {
								button = ui.PrimaryButton(app.localized(label))
							} else {
								button = ui.Button(app.localized(label))
							}
							button.OnClick(func() {
								app.resolveConfirmation(idx)
								app.refreshUI()
							})
						}
					})
				}
			})
	})
}

func (app *workbench) instancePasswordRow(request *appConfirmation) {
	label := app.localized("密码")
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Role(ui.RoleGroup).Label(label)
	row.Children(func() {
		ui.Icon(treeItemIcons["key"]).Style(s.Width(18), s.Height(18), s.NoShrink(true), s.TextColor(s.Palette.TextMuted)).Tooltip(label)
		ui.Text(instancePasswordDisplay(request)).Style(s.Grow(1), s.MinWidth(0))
		app.instancePasswordActions(request)
	})
	app.instancePasswordError(request)
}

func (app *workbench) connectionDSNField(field overviewField, request *appConfirmation) {
	label := app.localized(field.label)
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Role(ui.RoleGroup).Label(label)
	row.Children(func() {
		ui.Icon(actionIcons[field.icon]).Style(s.Width(18), s.Height(18), s.NoShrink(true), s.TextColor(s.Palette.TextMuted)).Tooltip(label)
		password := []byte("********")
		if request.password != nil {
			password = request.password
		}
		ui.Text(dsnWithPassword(request.driver, field.value, password)).Style(s.Grow(1), s.MinWidth(0)).Selectable()
		app.instancePasswordVisibility(request)
		app.copyInstanceDSNButton(row, field, request)
	})
	app.instancePasswordError(request)
}

func instancePasswordDisplay(request *appConfirmation) string {
	if request.password == nil {
		return "********"
	}
	return string(request.password)
}

func (app *workbench) instancePasswordActions(request *appConfirmation) {
	c := ui.Current()
	app.instancePasswordVisibility(request)
	copyLabel, copyIcon := "复制%s", "copy"
	remaining := request.passwordCopiedUntil.Sub(c.Now())
	if remaining > 0 {
		copyLabel, copyIcon = "已复制%s", "check"
		c.After(remaining, func() { app.refreshUI() })
	}
	copyButton := iconButton(fmt.Sprintf(app.localized(copyLabel), app.localized("密码")), actionIcons[copyIcon]).Style(s.BorderWidth(0))
	copyButton.Disabled(request.passwordLoading)
	if remaining > 0 {
		copyButton.Style(s.TextColor(s.Palette.Success))
	}
	copyButton.OnClick(func() {
		app.readInstancePassword(request, true)
		app.refreshUI()
	})
}

func (app *workbench) instancePasswordVisibility(request *appConfirmation) {
	visibility, visibilityIcon := "显示密码", "eye"
	if request.password != nil {
		visibility, visibilityIcon = "隐藏密码", "eyeOff"
	}
	toggle := iconButton(app.localized(visibility), actionIcons[visibilityIcon]).Style(s.BorderWidth(0))
	toggle.Disabled(request.passwordLoading)
	toggle.OnClick(func() {
		if request.password != nil {
			clear(request.password)
			request.password = nil
		} else {
			app.readInstancePassword(request, false)
		}
		app.refreshUI()
	})
}

func (app *workbench) copyInstanceDSNButton(_ ui.Element, field overviewField, request *appConfirmation) {
	c := ui.Current()
	copied := ui.NewSignal(false)
	ui.Dynamic(func() {
		isCopied := copied.Get()
		label, icon := "复制%s", "copy"
		if isCopied {
			label, icon = "已复制%s", "check"
		}
		button := iconButton(fmt.Sprintf(app.localized(label), app.localized(field.label)), actionIcons[icon]).Style(s.BorderWidth(0))
		button.Disabled(request.passwordLoading)
		if isCopied {
			button.Style(s.TextColor(s.Palette.Success))
		}
		button.OnClick(func() {
			if request.password != nil {
				if err := writeClipboardText(dsnWithPassword(request.driver, field.value, request.password)); err != nil {
					request.passwordError = "复制失败"
					copied.Set(false)
					app.refreshUI()
					return
				}
				copied.Set(true)
				c.After(1500*time.Millisecond, func() { copied.Set(false) })
				return
			}
			vault, window := app.vault, app.window
			if vault == nil || window == nil {
				request.passwordError = "读取已保存密码失败"
				app.refreshUI()
				return
			}
			request.passwordError = ""
			request.passwordLoading = true
			app.refreshUI()
			ref := credentials.Reference(request.passwordRef)
			go func() {
				secret, err := vault.Load(ref)
				app.updateUI(func() {
					defer clear(secret)
					if app.confirmation != request || app.shuttingDown {
						return
					}
					request.passwordLoading = false
					if err != nil {
						request.passwordError = "读取已保存密码失败"
						return
					}
					if err := writeClipboardText(dsnWithPassword(request.driver, field.value, secret)); err != nil {
						request.passwordError = "复制失败"
						return
					}
					copied.Set(true)
					c.After(1500*time.Millisecond, func() { copied.Set(false) })
				})
			}()
		})
	})
}

func (app *workbench) instancePasswordError(request *appConfirmation) {
	if request.passwordError != "" {
		ui.Text(app.localized(request.passwordError)).Style(s.TextColor(s.Palette.Danger)).Role(ui.RoleStatus)
	}
}

func (app *workbench) readInstancePassword(request *appConfirmation, copyPassword bool) {
	request.passwordError = ""
	if copyPassword {
		request.passwordCopiedUntil = time.Time{}
	}
	vault, window := app.vault, app.window
	if vault == nil || window == nil {
		request.passwordError = "读取已保存密码失败"
		return
	}
	ref := credentials.Reference(request.passwordRef)
	request.passwordLoading = true
	go func() {
		secret, err := vault.Load(ref)
		app.updateUI(func() {
			defer clear(secret)
			if app.confirmation != request || app.shuttingDown {
				return
			}
			request.passwordLoading = false
			if err != nil {
				request.passwordError = "读取已保存密码失败"
				return
			}
			if !copyPassword {
				request.password = append([]byte{}, secret...)
				return
			}
			if err := writeClipboardText(string(secret)); err != nil {
				request.passwordError = "复制失败"
				return
			}
			request.passwordCopiedUntil = time.Now().Add(1500 * time.Millisecond)
		})
	}()
}

func writeClipboardText(value string) error {
	return mygo.Clipboard.Write(transfer.TextData(value))
}

func (app *workbench) copyFieldButton(_ ui.Element, label, value string, write func(string) error) {
	c := ui.Current()
	const feedbackDuration = 1500 * time.Millisecond
	copied := ui.NewSignal(false)
	ui.Dynamic(func() {
		isCopied := copied.Get()
		action, icon := app.localized("复制%s"), "copy"
		if isCopied {
			action, icon = app.localized("已复制%s"), "check"
		}
		button := iconButton(fmt.Sprintf(action, label), actionIcons[icon]).Style(s.BorderWidth(0))
		if isCopied {
			button.Style(s.TextColor(s.Palette.Success))
		}
		button.OnClick(func() {
			if err := write(value); err != nil {
				copied.Set(false)
				c.Toast(app.localized("复制失败"))
				return
			}
			copied.Set(true)
			c.After(feedbackDuration, func() { copied.Set(false) })
		})
	})
}
