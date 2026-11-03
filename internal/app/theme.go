package app

import (
	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/platform"
)

// 界面上的间距，都按 4 / 8 的倍数来，看着才整齐。
const (
	spaceXS = 4
	spaceSM = 8
	spaceMD = 12
	spaceLG = 16
	spaceXL = 24
)

// 图标的尺寸也是定好的，不随手写大小，不然一层一个样。
const (
	iconSM = 14
	iconMD = 16
	iconLG = 20
	iconXL = 24
)

// 平台各自的颜色。界面主体用系统主题的颜色，跟着桌面走，
// 只有平台标识用这两个颜色，好让人一眼看出当前在哪个平台。
const (
	fsAccentColor       = "#c0392b"
	vistopiaAccentColor = "#a9754a"
)

// appTheme 在系统主题的基础上调一调。
// 系统主题跟着桌面的明暗和强调色走，这里只把圆角调大一点。
func appTheme(c *ui.Context) *ui.Theme {
	t := *c.Theme()
	t.Radius = 8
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

// iconBadge 是平台标识：一个圆角方块，里面是平台图标。
func iconBadge(c *ui.Context, kind platform.Kind, size float32) {
	accent := platformAccent(kind)
	ui.Box(c).Size(size, size).Radius(size / 4).Background(accent.Alpha(0.12)).Children(func() {
		ui.Icon(c, platformIcon(string(kind))).FontSize(size * 0.55).TextColor(accent)
	})
}

// chip 是筛选用的一个小按钮，选中的时候用强调色。
func chip(c *ui.Context, label string, on bool, action func()) {
	t := c.Theme()
	btn := ui.Button(c, label).Padding(4, 10).Radius(6).FontSize(12)
	if on {
		btn = btn.Background(t.Accent).TextColor(t.AccentText)
	} else {
		btn = btn.Background(t.Surface)
	}
	if btn.Clicked() {
		action()
	}
}

// segmented 是一组二选一的按钮，像系统里的分段控件。
//
// 点了会改 selected；给了 onChange 就交给它改，
// 因为改完之后通常还得重新取数据，这时候不能只改个数字就完事。
func segmented(c *ui.Context, selected *int, labels []string, onChange func(int)) {
	t := c.Theme()
	ui.Row(c).Gap(2).Padding(2).Radius(t.Radius).Background(t.Surface).Border(1, t.Border).Children(func() {
		for i, label := range labels {
			seg := ui.Button(c, label).FontSize(12).Padding(5, 14).Radius(t.Radius - 2)
			if i == *selected {
				seg = seg.Background(t.Background).Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.10))
			}
			if seg.Clicked() && i != *selected {
				if onChange != nil {
					onChange(i)
				} else {
					*selected = i
				}
			}
		}
	})
}

// sectionLabel 是侧边栏里的小标题。
func sectionLabel(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(11).Bold().TextColor(c.Theme().TextMuted).Padding(spaceSM, spaceSM, spaceXS, spaceSM)
}
