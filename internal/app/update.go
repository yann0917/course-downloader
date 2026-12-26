package app

import (
	"context"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// 更新提示的三个阶段。
const (
	updateAvailable  = iota // 查到了新版本，等用户决定
	updateInstalling        // 正在下载并安装
	updateFailed            // 下载或安装出了错
)

// updateCheckDelay 是启动后等多久再查新版本：
// 先让分类和列表加载起来，别一启动就跟它们抢网络。
var updateCheckDelay = 10 * time.Second

// updateRelease 是一次装得上的更新，*mygo.Update 就是它。
type updateRelease interface {
	Install(ctx context.Context, progress func(downloaded, total int64)) error
}

// updateInfo 是查到的新版本。
type updateInfo struct {
	version string
	// notes 是这次的更新说明，Markdown。
	notes   string
	release updateRelease
}

// 更新用到的几个外部调用，测试里换成假的。
var (
	// updateEnabled 说这个程序能不能自己更新：
	// 开发时跑的和用包管理器装的不行。
	updateEnabled = mygo.Updater.Enabled
	updateCheck   = checkUpdate
	relaunchApp   = func() { mygo.App.Relaunch() }
)

// checkUpdate 问更新源有没有比自己新的版本，有才返回。
func checkUpdate(ctx context.Context) (*updateInfo, error) {
	up, err := mygo.Updater.Check(ctx)
	if err != nil || up == nil {
		return nil, err
	}
	return &updateInfo{version: up.Version, notes: up.Notes, release: up}, nil
}

// updateState 是更新提示的状态。
type updateState struct {
	// found 是查到了新版本，prompted 是已经弹出来问过了：
	// 用户选「稍后再说」之后，这次运行里不再打扰。
	found, prompted, open bool
	phase                 int
	info                  *updateInfo
	// progress 是下载进度，0 到 1；还没报上来的时候是 -1。
	progress float64
	// err 是下载或安装的错误。
	err    string
	mdOpts markdown.Options
}

// scheduleUpdateCheck 启动一小会儿后在后台查一次新版本。
func (a *App) scheduleUpdateCheck() {
	if !updateEnabled() {
		return
	}
	time.AfterFunc(updateCheckDelay, a.checkForUpdates)
}

// checkForUpdates 问一次更新源，查到了就记下来，下一帧弹窗。
func (a *App) checkForUpdates() {
	info, err := updateCheck(context.Background())
	if err != nil || info == nil {
		// 没连上网，或者已经是最新，都不打扰。
		return
	}
	a.update(func() {
		a.upd = updateState{found: true, phase: updateAvailable, info: info, progress: -1}
	})
}

// installUpdate 下载并安装新版本，装好了应用自己重启。
func (a *App) installUpdate() {
	u := &a.upd
	if u.info == nil || u.phase == updateInstalling {
		return
	}
	u.phase = updateInstalling
	u.progress = -1
	u.err = ""
	release := u.info.release
	go func() {
		err := release.Install(context.Background(), func(downloaded, total int64) {
			pct := -1.0
			if total > 0 {
				pct = float64(downloaded) / float64(total)
			}
			a.update(func() { a.upd.progress = pct })
		})
		a.update(func() {
			if err != nil {
				a.upd.phase = updateFailed
				a.upd.err = err.Error()
				return
			}
			relaunchApp()
		})
	}()
}

// updateModal 是更新提示：查到新版本时问要不要现在更新，
// 更新的时候显示进度，装好了应用自己会重启。
func (a *App) updateModal(c *ui.Context) {
	u := &a.upd
	// 等登录和下载的弹窗先关掉再出来，两个弹窗叠在一起没法看。
	if u.found && !u.prompted && !a.loginOpen && !a.downloadOpen {
		u.prompted = true
		u.open = true
	}
	// 下载安装期间不让关：关了之后出了错也没人看见。
	if u.prompted && u.phase == updateInstalling {
		u.open = true
	}
	if !u.open {
		return
	}
	t := c.Theme()
	version, notes := "", ""
	if u.info != nil {
		version, notes = u.info.version, u.info.notes
	}
	appModal(c, &u.open, func() {
		ui.Column(c).Width(380).Padding(spaceXL).Gap(spaceMD).Children(func() {
			ui.Text(c, "发现新版本 "+version).FontWeight(weightSemibold).FontSize(fontHeading)
			if cur := mygo.App.Version(); cur != "" {
				ui.Text(c, "当前版本 "+cur).FontSize(fontCaption).TextColor(t.TextMuted)
			}
			hairline(c)
			switch u.phase {
			case updateAvailable:
				if notes != "" {
					ui.Scroll(c).MaxHeight(220).Children(func() {
						markdown.View(c, notes, &u.mdOpts)
					})
				} else {
					ui.Text(c, "更新会自动下载并安装，装好后应用自己重启。").
						FontSize(fontBody).TextColor(t.TextMuted)
				}
			case updateInstalling:
				updateProgress(c, u.progress)
			case updateFailed:
				ui.Text(c, "更新失败："+u.err).FontSize(fontBody).TextColor(t.Danger).MaxLines(3)
			}
			ui.Row(c).Gap(spaceSM).Justify(ui.End).Children(func() {
				if u.phase != updateInstalling && ui.Button(c, "稍后再说").Clicked() {
					u.open = false
				}
				primary := ""
				switch u.phase {
				case updateAvailable:
					primary = "立即更新"
				case updateFailed:
					primary = "重试"
				}
				if primary != "" && ui.PrimaryButton(c, primary).Clicked() {
					a.installUpdate()
				}
			})
		})
	})
}

// updateProgress 是下载安装时的进度：知道总量就显示百分比，
// 下载完了就是在安装，不知道总量就只说在准备。
func updateProgress(c *ui.Context, progress float64) {
	t := c.Theme()
	status := "正在准备更新…"
	switch {
	case progress < 0:
	case progress < 1:
		status = "正在下载 " + strconv.Itoa(int(progress*100)) + "%"
	default:
		status = "正在安装…"
	}
	ui.Column(c).Gap(spaceSM).Children(func() {
		ui.Text(c, status).FontSize(fontBody).TextColor(t.TextMuted)
		progressBar(c, progress)
	})
}
