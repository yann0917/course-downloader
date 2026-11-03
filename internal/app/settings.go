package app

import (
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/config"
	"github.com/yann0917/course-downloader/internal/platform"
)

// settingsView 是设置页面：下载目录、外部工具路径、接口密钥。
func (a *App) settingsView(c *ui.Context) {
	t := c.Theme()
	a.loadSettings()
	ui.Column(c).Grow(1).FillHeight().Padding(16).Gap(12).Children(func() {
		ui.Text(c, "设置").Bold().FontSize(17)
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Text(c, "下载").Bold().FontSize(14)
			ui.Text(c, "下载目录").FontSize(12).TextColor(t.TextMuted)
			ui.Row(c).Gap(8).Children(func() {
				ui.TextInput(c, &a.outDir).Grow(1).Placeholder("留空则用默认目录")
				if ui.Button(c, "浏览…").Clicked() {
					a.pickFolder()
				}
			})
			ui.Text(c, "当前生效："+config.OutputPath()).FontSize(12).TextColor(t.TextMuted)
			ui.Spacer(c).Height(8)

			ui.Text(c, "PDF 引擎").Bold().FontSize(14)
			ui.Text(c, "wkhtmltopdf 路径").FontSize(12).TextColor(t.TextMuted)
			ui.Row(c).Gap(8).Children(func() {
				ui.TextInput(c, &a.wkPath).Grow(1).Placeholder("留空则用内置引擎")
				if ui.Button(c, "浏览…").Clicked() {
					a.pickWkhtmltopdf()
				}
			})
			detected := config.DetectWkhtmltopdf()
			if detected != "" {
				ui.Text(c, "检测到："+detected).FontSize(12).TextColor(t.TextMuted)
			}
			ui.Spacer(c).Height(8)

			ui.Text(c, "樊登读书").Bold().FontSize(14)
			ui.Text(c, "AES 密钥").FontSize(12).TextColor(t.TextMuted)
			ui.TextInput(c, &a.aesKey).Grow(1).Placeholder("24 或 32 位密钥")
			ui.Text(c, "ffmpeg 路径").FontSize(12).TextColor(t.TextMuted)
			ui.TextInput(c, &a.ffmpegPath).Grow(1).Placeholder("留空则从 PATH 里找")
			ui.Spacer(c).Height(8)

			ui.Text(c, "账号").Bold().FontSize(14)
			for _, p := range a.platforms {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, platformIcon(string(p.ID())))
					ui.Text(c, p.Name()).Width(80)
					if p.LoggedIn() {
						ui.Text(c, "已登录").TextColor(t.Success).FontSize(12)
						if ui.Button(c, "退出登录").Clicked() {
							_ = p.Logout()
							a.detail = nil
							a.detailID = ""
						}
					} else {
						ui.Text(c, "未登录").TextColor(t.TextMuted).FontSize(12)
						if ui.Button(c, "登录").Clicked() {
							a.active = platformIndex(a.platforms, p.ID())
							a.loginOpen = true
							a.loginErr = ""
						}
					}
				})
			}
		})
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			if a.settingsMsg != "" {
				ui.Text(c, a.settingsMsg).FontSize(12).TextColor(t.Success)
			}
			if ui.PrimaryButton(c, "保存").Clicked() {
				a.saveSettings()
			}
		})
	})
}

// loadSettings 把配置读进表单，只在第一次进来时读。
func (a *App) loadSettings() {
	if a.settingsLoaded {
		return
	}
	a.settingsLoaded = true
	c := config.Get()
	a.outDir = c.OutputDir
	a.wkPath = c.Wkhtmltopdf
	a.aesKey = c.AESKey
	a.ffmpegPath = c.Ffmpeg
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
