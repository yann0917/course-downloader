package app

import (
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/config"
	"github.com/yann0917/course-downloader/internal/platform"
)

// settingRow 是一行设置：左边是名字，右边是控件。
// 名字和控件之间不画框，靠对齐和留白分开。
func (a *App) settingRow(c *ui.Context, label string, control func()) {
	t := c.Theme()
	ui.Row(c).FillWidth().Gap(spaceXL).AlignItems(ui.Start).Children(func() {
		ui.Text(c, label).Width(120).FontSize(fontBody).TextColor(t.TextMuted)
		ui.Column(c).Grow(1).Gap(spaceSM).Children(func() {
			control()
		})
	})
}

// settingsView 是设置页面：下载目录、外部工具路径、接口密钥、账号。
func (a *App) settingsView(c *ui.Context) {
	t := c.Theme()
	a.loadSettings()
	ui.Column(c).Grow(1).FillHeight().Children(func() {
		ui.Row(c).FillWidth().Height(52).PaddingX(spaceXL).AlignItems(ui.Center).Children(func() {
			ui.Spacer(c)
			if a.settingsMsg != "" {
				ui.Text(c, a.settingsMsg).FontSize(fontCaption).TextColor(t.Success)
			}
			if ui.PrimaryButton(c, "保存").Clicked() {
				a.saveSettings()
			}
		})
		ui.Divider(c).Background(t.Border)
		ui.Scroll(c).Grow(1).PaddingX(spaceXL).Gap(spaceXL).Children(func() {
			ui.Text(c, "外观").FontWeight(weightSemibold).FontSize(fontBody)
			a.settingRow(c, "显示模式", func() {
				// 套一层 Row：分段控件跟着内容走，不把这一行撑满。
				ui.Row(c).Gap(spaceSM).Children(func() {
					seg := ui.Segmented(c, &a.themeIdx, "浅色", "深色", "跟随系统").Label("显示模式")
					if seg.Changed() {
						a.applyThemeMode(themeNameOf(a.themeIdx))
					}
				})
			})

			ui.Text(c, "下载").FontWeight(weightSemibold).FontSize(fontBody)
			a.settingRow(c, "下载目录", func() {
				ui.Row(c).Gap(spaceSM).Children(func() {
					ui.TextInput(c, &a.outDir).Grow(1).Placeholder("留空则用默认目录")
					if ui.Button(c, "浏览…").Clicked() {
						a.pickFolder()
					}
				})
			})

			ui.Text(c, "PDF 引擎").FontWeight(weightSemibold).FontSize(fontBody)
			a.settingRow(c, "wkhtmltopdf", func() {
				ui.Row(c).Gap(spaceSM).Children(func() {
					ui.TextInput(c, &a.wkPath).Grow(1).Placeholder("留空则用内置引擎")
					if ui.Button(c, "浏览…").Clicked() {
						a.pickWkhtmltopdf()
					}
				})
			})

			ui.Text(c, "樊登读书").FontWeight(weightSemibold).FontSize(fontBody)
			a.settingRow(c, "AES 密钥", func() {
				ui.TextInput(c, &a.aesKey).Grow(1).Placeholder("24 或 32 位密钥")
			})
			a.settingRow(c, "ffmpeg 路径", func() {
				ui.TextInput(c, &a.ffmpegPath).Grow(1).Placeholder("留空则从 PATH 里找")
			})

			ui.Text(c, "账号").FontWeight(weightSemibold).FontSize(fontBody)
			for _, p := range a.platforms {
				p := p
				a.settingRow(c, p.Name(), func() {
					ui.Row(c).Gap(spaceSM).AlignItems(ui.Center).Children(func() {
						if p.LoggedIn() {
							ui.Text(c, "已登录").FontSize(fontBody).TextColor(t.Success)
							if ui.Button(c, "退出登录").FontSize(fontCaption).Padding(3, 8).Clicked() {
								_ = p.Logout()
								a.detail = nil
								a.detailID = ""
							}
						} else {
							ui.Text(c, "未登录").FontSize(fontBody).TextColor(t.TextMuted)
							if ui.Button(c, "登录").FontSize(fontCaption).Padding(3, 8).Clicked() {
								a.active = platformIndex(a.platforms, p.ID())
								a.loginOpen = true
								a.loginErr = ""
							}
						}
					})
				})
			}
		})
	})
}

// themeNames 是显示模式的取值，和分段控件的「浅色 / 深色 / 跟随系统」一一对应。
var themeNames = [3]string{config.ThemeLight, config.ThemeDark, config.ThemeSystem}

// themeIndexOf 把显示模式的值换成分段控件的下标。
// 空值和老配置文件里没有的键都是跟随系统。
func themeIndexOf(mode string) int {
	for i, m := range themeNames {
		if m == mode {
			return i
		}
	}
	return len(themeNames) - 1
}

// themeNameOf 把分段控件的下标换回显示模式的值。
func themeNameOf(idx int) string {
	if idx < 0 || idx >= len(themeNames) {
		return config.ThemeSystem
	}
	return themeNames[idx]
}

// loadSettings 把配置读进表单，只在第一次进来时读。
func (a *App) loadSettings() {
	if a.settingsLoaded {
		return
	}
	a.settingsLoaded = true
	c := config.Get()
	a.themeIdx = themeIndexOf(a.themeMode)
	a.outDir = c.OutputDir
	a.wkPath = c.Wkhtmltopdf
	a.aesKey = c.AESKey
	a.ffmpegPath = c.Ffmpeg
}

// applyThemeMode 切换显示模式：存进配置，原生外观（标题栏这些）也跟着切；
// 自绘的界面由 appTheme 每帧按 themeMode 画。点了分段就调用，不等「保存」。
func (a *App) applyThemeMode(mode string) {
	if a.themeMode == mode {
		return
	}
	a.themeMode = mode
	if err := config.SetTheme(mode); err != nil {
		a.settingsMsg = "保存显示模式失败：" + err.Error()
		return
	}
	// 原生那半边要走应用级的外观。测试里没有跑起来的应用，
	// SetSource 会一直等 App.Run，所以只在有窗口时调。
	if a.win != nil {
		mygo.Theme.SetSource(mygo.ThemeSource(mode))
	}
}

// saveSettings 保存设置。
func (a *App) saveSettings() {
	a.settingsMsg = ""
	if err := config.SetOutputDir(strings.TrimSpace(a.outDir)); err != nil {
		a.settingsMsg = "保存下载目录失败：" + err.Error()
		return
	}
	if err := config.SetWkhtmltopdf(strings.TrimSpace(a.wkPath)); err != nil {
		a.settingsMsg = "保存 wkhtmltopdf 路径失败：" + err.Error()
		return
	}
	if err := config.SetAESKey(strings.TrimSpace(a.aesKey)); err != nil {
		a.settingsMsg = "保存 AES 密钥失败：" + err.Error()
		return
	}
	if err := config.SetFfmpeg(strings.TrimSpace(a.ffmpegPath)); err != nil {
		a.settingsMsg = "保存 ffmpeg 路径失败：" + err.Error()
		return
	}
	a.settingsMsg = "已保存"
}

// pickFolder 弹出系统的目录选择框。
func (a *App) pickFolder() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    a.win,
			Title:     "选择下载目录",
			Directory: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.update(func() { a.outDir = paths[0] })
	}()
}

// pickWkhtmltopdf 弹出系统的文件选择框，选 wkhtmltopdf。
func (a *App) pickWkhtmltopdf() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  a.win,
			Title:   "选择 wkhtmltopdf",
			Filters: []mygo.FileFilter{{Name: "wkhtmltopdf", Extensions: []string{"", "exe"}}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.update(func() { a.wkPath = paths[0] })
	}()
}

// platformIndex 找出平台在列表里的位置。
func platformIndex(list []platform.Platform, kind platform.Kind) int {
	for i, p := range list {
		if p.ID() == kind {
			return i
		}
	}
	return 0
}
