package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/config"
	"github.com/yann0917/course-downloader/internal/jobs"
	"github.com/yann0917/course-downloader/internal/platform"
)

// downloadsView 是下载任务页面。
func (a *App) downloadsView(c *ui.Context) {
	t := c.Theme()
	tasks := a.jobs.Tasks()
	ui.Column(c).Grow(1).FillHeight().Children(func() {
		ui.Row(c).FillWidth().Height(52).PaddingX(spaceXL).Gap(spaceMD).AlignItems(ui.Center).Children(func() {
			if n := a.jobs.RunningCount(); n > 0 {
				ui.Text(c, fmt.Sprintf("%d 个进行中", n)).FontSize(fontBody).TextColor(t.Text)
			} else {
				ui.Text(c, "所有任务都已结束").FontSize(fontBody).TextColor(t.TextMuted)
			}
			ui.Spacer(c)
			if ui.Button(c, "打开下载目录").FontSize(fontCaption).Padding(3, 8).Clicked() {
				a.openPath(config.OutputPath())
			}
			if ui.Button(c, "清除已完成").FontSize(fontCaption).Padding(3, 8).
				Disabled(!a.hasFinished(tasks)).Clicked() {
				a.jobs.DismissFinished()
			}
		})
		hairline(c)
		if len(tasks) == 0 {
			ui.Column(c).Grow(1).FillHeight().Center().Gap(spaceSM).Children(func() {
				ui.Icon(c, iconDownload).FontSize(iconLG).TextColor(t.TextMuted)
				ui.Text(c, "还没有下载任务").FontSize(fontBody).TextColor(t.TextMuted)
				ui.Text(c, "下载目录："+config.OutputPath()).FontSize(fontCaption).TextColor(t.TextMuted)
			})
			return
		}
		ui.Scroll(c).Grow(1).PaddingX(spaceXL).Children(func() {
			for _, task := range tasks {
				a.taskCard(c, task)
			}
		})
	})
}

// hasFinished 判断有没有已经结束的任务。
func (a *App) hasFinished(tasks []jobs.Task) bool {
	for _, task := range tasks {
		if !task.Running {
			return true
		}
	}
	return false
}

// taskCard 是一个下载任务。
// 任务之间用细线分开，不是一个个带边框的盒子。
func (a *App) taskCard(c *ui.Context, task jobs.Task) {
	t := c.Theme()
	ui.Column(c).FillWidth().PaddingY(spaceMD).Gap(spaceSM).Children(func() {
		ui.Row(c).Gap(spaceSM).AlignItems(ui.Center).Children(func() {
			if task.Running {
				ui.Spinner(c)
			} else {
				ui.Icon(c, iconDownload).FontSize(iconSM).TextColor(t.TextMuted)
			}
			ui.Text(c, task.Title).FontWeight(weightSemibold).FontSize(fontTitle).Grow(1).SingleLine()
			ui.Text(c, platformName(task.Platform)).FontSize(fontCaption).TextColor(t.TextMuted)
			iconButton(c, iconClose, "关闭任务", func() { a.jobs.Dismiss(task.ID) })
		})
		if task.Name != "" {
			ui.Text(c, task.Name).FontSize(fontBody).TextColor(t.TextMuted).SingleLine()
		}
		ui.Progress(c, task.Percent())
		ui.Row(c).Gap(spaceMD).AlignItems(ui.Center).Children(func() {
			ui.Text(c, fmt.Sprintf("成功 %d", task.Done)).FontSize(fontCaption).TextColor(t.TextMuted)
			if task.Failed > 0 {
				ui.Text(c, fmt.Sprintf("失败 %d", task.Failed)).FontSize(fontCaption).TextColor(t.Danger)
			}
			if task.Total > 0 {
				ui.Text(c, fmt.Sprintf("共 %d", task.Total)).FontSize(fontCaption).TextColor(t.TextMuted)
			}
			ui.Spacer(c)
			if task.Running {
				if ui.Button(c, "停止").FontSize(fontCaption).Padding(2, 8).Clicked() {
					a.jobs.Cancel(task.ID)
				}
			}
			if task.Dir != "" {
				if ui.Button(c, "打开目录").FontSize(fontCaption).Padding(2, 8).Clicked() {
					a.openPath(task.Dir)
				}
			}
		})
		if task.Message != "" {
			ui.Text(c, task.Message).FontSize(fontCaption).TextColor(t.Danger)
		}
		for _, f := range task.Files {
			name := f.Name
			if name == "" {
				name = f.Path
			}
			ui.Row(c).Gap(spaceSM).AlignItems(ui.Center).Padding(2, 0).Children(func() {
				ui.Text(c, name).Grow(1).SingleLine().FontSize(fontCaption).TextColor(t.TextMuted)
				if f.OK {
					if ui.Button(c, "打开").FontSize(fontCaption).Padding(2, 8).Clicked() {
						a.openPath(f.Path)
					}
				} else if f.Message != "" {
					ui.Text(c, f.Message).FontSize(fontCaption).TextColor(t.Danger).SingleLine()
				}
			})
		}
	})
}

// platformName 返回平台的名字。
func platformName(kind platform.Kind) string {
	if kind == platform.Vistopia {
		return "看理想"
	}
	return "樊登读书"
}

// downloadModal 是选下载格式的弹窗。
func (a *App) downloadModal(c *ui.Context) {
	if !a.downloadOpen {
		return
	}
	t := c.Theme()
	formats := a.formatsFor(a.downloadTarget)
	if len(formats) == 0 {
		return
	}
	// 当前选中的格式要是已经没有了，就退回第一个。
	choice := a.downloadFormat
	found := false
	for _, f := range formats {
		if f.ID == choice {
			found = true
			break
		}
	}
	if !found {
		choice = formats[0].ID
		a.downloadFormat = choice
	}
	ui.Modal(c, &a.downloadOpen, func() {
		ui.Column(c).Width(360).Padding(spaceXL).Gap(spaceMD).Children(func() {
			ui.Text(c, "下载").FontWeight(weightSemibold).FontSize(fontHeading)
			ui.Text(c, a.downloadTitle).TextColor(t.TextMuted).FontSize(fontBody).MaxLines(2)
			if a.downloadChapter != "" {
				ui.Text(c, "只下载选中的这一节").TextColor(t.TextMuted).FontSize(fontCaption)
			}
			ui.Text(c, "保存到 "+config.OutputPath()).TextColor(t.TextMuted).FontSize(fontCaption).MaxLines(2)
			// 不是会员的话，接口不会返回资源链接，先说清楚。
			if hint := a.vipHint(); hint != "" {
				ui.Row(c).Gap(spaceXS).AlignItems(ui.Start).Children(func() {
					ui.Icon(c, iconAlert).FontSize(iconSM).TextColor(t.Warning)
					ui.Text(c, hint).Grow(1).FontSize(fontCaption).TextColor(t.Warning).MaxLines(3)
				})
			}
			hairline(c)
			ui.RadioGroup(c, func() {
				for _, f := range formats {
					ui.Radio(c, &choice, f.ID, f.Label)
				}
			})
			if choice != a.downloadFormat {
				a.downloadFormat = choice
			}
			ui.Row(c).Gap(spaceSM).Justify(ui.End).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.downloadOpen = false
				}
				if ui.PrimaryButton(c, "开始下载").Clicked() {
					a.startDownload()
				}
			})
		})
	})
}

// vipHint 是下载前的会员提醒，不是会员而且内容要会员时才有。
func (a *App) vipHint() string {
	p := a.platform()
	if p.User().VIP {
		return ""
	}
	d := a.detail
	if d == nil || !d.NeedsVIP {
		return ""
	}
	if d.VIPHint != "" {
		return d.VIPHint
	}
	return "这个内容要会员才能拿到全部资源，不是会员的话接口不会返回资源链接。"
}
