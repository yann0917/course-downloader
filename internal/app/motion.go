package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// 动效设计，一套原则全应用共用：
//
//   - 大件进场用弹簧（播放条、弹窗、详情侧栏），有生命感；
//     小件过渡用短曲线（悬停变色、行进出），克制不抢戏。
//   - 出场要比进场快，别让离开的东西拖泥带水。
//   - 列表进场逐项错峰，但封顶 180ms，翻页追加的行不越等越久。
//   - 系统开了「减少动态效果」时，Transition 自动不位移只变色，不用自己管。
//
// 预设都放在这一个文件里，调手感只动这里。

var (
	// hoverFade 是悬停变色的过渡，短到几乎只是「不跳」。
	hoverFade = ui.Animation{Duration: 120 * time.Millisecond}
	// fadeFast 是进出场的快速淡入淡出。
	fadeFast = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}
)

// barMotion 是底部播放条的动效：从窗口底下滑上来，
// 收起时滑回去。弹簧让它带一点过冲，像被吸进去的。
var barMotion = ui.ElementTransition{
	Animation: &ui.Snappy,
	Enter:     &ui.Motion{Y: 64, Opacity: 0},
	Exit:      &ui.Motion{Y: 64, Opacity: 0},
}

// rowMotion 是列表行的动效：淡入时往上浮 8，退出快速淡出。
// 第 i 项晚 i*15ms 出发，一批一起进时有个先后，
// 超过 180ms 封顶，翻页追加的行不越等越久。
func rowMotion(i int) ui.ElementTransition {
	delay := time.Duration(i) * 15 * time.Millisecond
	if delay > 180*time.Millisecond {
		delay = 180 * time.Millisecond
	}
	in := fadeFast
	in.Delay = delay
	return ui.ElementTransition{
		Animation: &in,
		Enter:     &ui.Motion{Y: 8, Opacity: 0},
		Exit:      &ui.Motion{Opacity: 0, Scale: 0.98},
	}
}

// detailMotion 是详情侧栏的动效：从右边 24 的地方滑进来，
// 关掉时滑回去。
var detailMotion = ui.ElementTransition{
	Animation: &ui.Snappy,
	Enter:     &ui.Motion{X: 24, Opacity: 0},
	Exit:      &ui.Motion{X: 24, Opacity: 0},
}

// modalPanelMotion 是弹窗面板的动效：从 96% 的大小缩放浮现，
// 关掉时缩回去淡出。
var modalPanelMotion = ui.ElementTransition{
	Animation: &ui.Smooth,
	Enter:     &ui.Motion{Scale: 0.96, Opacity: 0},
	Exit:      &ui.Motion{Scale: 0.97, Opacity: 0},
}

// modalBackdropMotion 是弹窗背后压暗层的动效：淡入淡出。
var modalBackdropMotion = ui.ElementTransition{
	Animation: &fadeFast,
	Enter:     &ui.Motion{Opacity: 0},
	Exit:      &ui.Motion{Opacity: 0},
}

// appModal 是应用统一的弹窗：背景压暗，面板带缩放浮现。
// 各弹窗自己的内容写在 body 里。
func appModal(c *ui.Context, open *bool, body func()) {
	t := c.Theme()
	ui.DialogBase(c, open, func(back, panel ui.Element) {
		back.Background(ui.RGBA(0, 0, 0, 0.4)).Transition(modalBackdropMotion)
		panel.Background(t.Background).Radius(t.Radius+4).
			Shadow(0, 10, 30, 0, ui.RGBA(0, 0, 0, 0.3)).
			Transition(modalPanelMotion)
		body()
	})
}

// hoverColor 是悬停变色的过渡：指过去渐变成 hot，移开渐变回 base。
// e 既是被变色的元素，也是动画状态的挂靠。
func hoverColor(e ui.Element, base, hot ui.Color) ui.Color {
	c := base
	if e.Hovered() {
		c = hot
	}
	return e.AnimateColor("hover", c, hoverFade)
}

// progressBar 是平滑增长的进度条：百分比一跳一跳地报上来，
// 弹簧把它追成连续的爬升。
func progressBar(c *ui.Context, pct float64) {
	t := c.Theme()
	track := ui.Row(c).FillWidth().Height(t.Space(1.5)).Radius(t.Space(0.75)).
		Background(t.Border).Clip().AlignItems(ui.Stretch)
	p := track.AnimateTo("进度", float32(pct), ui.Smooth)
	if p < 0 {
		p = 0
	}
	track.Children(func() {
		ui.Box(c).Background(t.Accent).Grow(p)
	})
}
