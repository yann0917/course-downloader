package app

import (
	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/config"
	"github.com/yann0917/course-downloader/internal/platform"
)

// 这套界面按 ui-ux-pro-max 生成的 Minimalism & Swiss 风格做的，
// 规范存在 design-system/default/MASTER.md：
// 高对比的近黑文字、浅细的分割线、靠留白分组，
// 不用大圆角，也不把什么都做成按钮。
//
// 间距用 density 8 的刻度：2 / 4 / 8 / 12 / 16 / 24 / 32。
const (
	spaceXXS = 2
	spaceXS  = 4
	spaceSM  = 8
	spaceMD  = 12
	spaceLG  = 16
	spaceXL  = 24
	space2XL = 32
)

// 字号刻度。
const (
	fontMicro   = 11
	fontCaption = 12
	fontBody    = 13
	fontTitle   = 14
	fontHeading = 17
)

// 字重。
const (
	weightRegular  = 400
	weightMedium   = 500
	weightSemibold = 600
)

// 图标尺寸，定死了不随手写。
const (
	iconSM = 14
	iconMD = 16
	iconLG = 20
)

// 平台各自的颜色。界面主体用系统主题的颜色，跟着桌面走，
// 只有平台标识用这两个颜色，好让人一眼看出当前在哪个平台。
const (
	fsAccentColor       = "#c0392b"
	vistopiaAccentColor = "#a9754a"
)

// appTheme 把系统主题调成规范里的样子：
// 纸一样的背景、浮在上面的控件、浅细的分割线、小圆角。
// 显示模式在设置里选：浅色、深色，或者跟随系统（默认）。
// 原生外观（标题栏、菜单）归 mygo.Theme.SetSource 管，settings.go 里切；
// 这里把自绘这半边的 Dark 和调色板一起定死，不然图标的深浅变体还跟着系统走。
func (a *App) appTheme(c *ui.Context) *ui.Theme {
	t := *c.Theme()
	switch a.themeMode {
	case config.ThemeLight:
		t.Dark = false
	case config.ThemeDark:
		t.Dark = true
	}
	if t.Dark {
		t.Background = ui.Hex("#09090b")
		t.Surface = ui.Hex("#18181b")
		t.SurfaceHover = ui.Hex("#27272a")
		t.SurfacePressed = ui.Hex("#3f3f46")
		t.Border = ui.Hex("#27272a")
		t.Text = ui.Hex("#fafafa")
		t.TextMuted = ui.Hex("#a1a1aa")
	} else {
		t.Background = ui.Hex("#fafafa")
		t.Surface = ui.Hex("#ffffff")
		t.SurfaceHover = ui.Hex("#f4f4f5")
		t.SurfacePressed = ui.Hex("#e4e4e7")
		t.Border = ui.Hex("#e4e4e7")
		t.Text = ui.Hex("#09090b")
		t.TextMuted = ui.Hex("#52525b")
	}
	// Swiss 风格要利落的角，别做圆鼓鼓的。
	t.Radius = 4
	return &t
}

// accentOf 返回平台的强调色。
func accentOf(p platform.Platform) ui.Color {
	return ui.Hex(p.Accent())
}

// platformAccent 返回平台标识用的颜色。
func platformAccent(kind platform.Kind) ui.Color {
	if kind == platform.Vistopia {
		return ui.Hex(vistopiaAccentColor)
	}
	return ui.Hex(fsAccentColor)
}

// filterItem 是筛选条上的一项：就是一行字。
// 选中的用深色加一条短横线，不做成一堆小按钮。
// 没选中的地方也留一条同高的空条，切换的时候版面不会跳。
func filterItem(c *ui.Context, label string, on bool, action func()) {
	t := c.Theme()
	var text ui.Element
	item := ui.ButtonBase(c).Column().AlignItems(ui.Stretch).Gap(spaceXXS)
	item.Children(func() {
		color := t.TextMuted
		weight := weightRegular
		if on {
			color = t.Text
			weight = weightSemibold
		}
		text = ui.Text(c, label).FontSize(fontBody).FontWeight(weight).TextColor(color)
		if on {
			ui.Box(c).Height(2).Background(t.Accent)
		} else {
			ui.Box(c).Height(2)
		}
	})
	if item.Hovered() {
		text.TextColor(t.Text)
	}
	if item.Clicked() {
		action()
	}
}

// iconButton 是一个只有图标的按钮：没有边框，没有底色，
// 平时是灰的，指过去渐变成深色。action 是 nil 时灰着不可点。
func iconButton(c *ui.Context, icon *ui.SVG, tip string, action func()) {
	t := c.Theme()
	var ic ui.Element
	btn := ui.ButtonBase(c).Padding(spaceXS).Label(tip)
	btn.Children(func() {
		ic = ui.Icon(c, icon).FontSize(iconSM)
	})
	if action == nil {
		ic.TextColor(t.TextMuted)
		return
	}
	ic.TextColor(hoverColor(ic, t.TextMuted, t.Text))
	if btn.Clicked() {
		action()
	}
}

// hairline 是一条分割线。
func hairline(c *ui.Context) {
	ui.Divider(c).Background(c.Theme().Border)
}
