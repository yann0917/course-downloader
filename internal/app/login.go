package app

import (
	"errors"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
)

// 登录方式。
const (
	loginByCode     = 0
	loginByPassword = 1
)

// loginModal 是登录弹窗：手机号加验证码，或者手机号加密码。
func (a *App) loginModal(c *ui.Context) {
	if !a.loginOpen {
		return
	}
	p := a.platform()
	t := c.Theme()
	ui.Modal(c, &a.loginOpen, func() {
		ui.Column(c).Width(360).Padding(20).Gap(12).Children(func() {
			ui.Text(c, "登录 "+p.Name()).Bold().FontSize(16)
			ui.Row(c).Gap(8).Children(func() {
				tab := ui.Button(c, "验证码登录").Padding(6, 12).Radius(6)
				if a.loginMode == loginByCode {
					tab = tab.Background(t.Accent).TextColor(t.AccentText)
				}
				if tab.Clicked() {
					a.loginMode = loginByCode
					a.loginErr = ""
				}
				tab = ui.Button(c, "密码登录").Padding(6, 12).Radius(6)
				if a.loginMode == loginByPassword {
					tab = tab.Background(t.Accent).TextColor(t.AccentText)
				}
				if tab.Clicked() {
					a.loginMode = loginByPassword
					a.loginErr = ""
				}
			})
			ui.TextInput(c, &a.loginPhone).Placeholder("手机号").Label("手机号")
			if a.loginMode == loginByCode {
				ui.Row(c).Gap(8).AlignItems(ui.End).Children(func() {
					ui.TextInput(c, &a.loginCode).Placeholder("验证码").Grow(1).Label("验证码")
					if a.smsUntil.After(time.Now()) {
						left := int(time.Until(a.smsUntil).Seconds()) + 1
						c.After(time.Second)
						ui.Button(c, strconv.Itoa(left)+" 秒").Disabled(true)
					} else if ui.Button(c, "获取验证码").Clicked() {
						a.sendSMS()
					}
				})
			} else {
				ui.TextInput(c, &a.loginPassword).Placeholder("密码").Password().Label("密码")
			}
			if a.loginErr != "" {
				ui.Text(c, a.loginErr).TextColor(t.Danger).FontSize(12)
			}
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.loginOpen = false
				}
				if ui.PrimaryButton(c, "登录").Disabled(a.loginBusy).Clicked() {
					a.doLogin()
				}
			})
		})
	})
}

// sendSMS 给输入的手机号发验证码。
func (a *App) sendSMS() {
	p := a.platform()
	phone := a.loginPhone
	if phone == "" {
		a.loginErr = "请先填写手机号"
		return
	}
	a.loginErr = ""
	a.loginBusy = true
	go func() {
		err := p.SendSMS(phone)
		a.update(func() {
			a.loginBusy = false
			if err != nil {
				a.loginErr = err.Error()
				return
			}
			a.smsUntil = time.Now().Add(60 * time.Second)
			a.loginMode = loginByCode
		})
	}()
}

// doLogin 用当前填的内容登录。
func (a *App) doLogin() {
	p := a.platform()
	phone := a.loginPhone
	code := a.loginCode
	password := a.loginPassword
	mode := a.loginMode

	if phone == "" {
		a.loginErr = "请填写手机号"
		return
	}
	if mode == loginByCode && code == "" {
		a.loginErr = "请填写验证码"
		return
	}
	if mode == loginByPassword && password == "" {
		a.loginErr = "请填写密码"
		return
	}

	a.loginErr = ""
	a.loginBusy = true
	go func() {
		var err error
		if mode == loginByCode {
			_, err = p.Login(phone, code)
		} else {
			_, err = p.LoginByPassword(phone, password)
		}
		a.update(func() {
			a.loginBusy = false
			if err != nil {
				a.loginErr = err.Error()
				return
			}
			a.loginOpen = false
			a.loginCode = ""
			a.loginPassword = ""
			a.loadCategories()
			a.refreshUser(p)
		})
	}()
}

// errNoLogin 是没登录时的提示。
var errNoLogin = errors.New("请先登录")
