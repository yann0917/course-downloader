package app

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/config"
)

// bgIsDark 看窗口右上角的底色是不是深色那档。
// 右上角只有窗口背景，显示模式换档的时候它最先变。
func bgIsDark(img *image.RGBA) bool {
	c := img.RGBAAt(img.Bounds().Dx()-8, 8)
	return c.R < 128 && c.G < 128 && c.B < 128
}

// TestThemeSetting 显示模式点了分段马上生效：界面换色调，配置也存下来；
// 切回跟随系统再变回来。
func TestThemeSetting(t *testing.T) {
	a := newTestApp(t)
	// 新配置没设显示模式，按跟随系统算。
	if a.themeMode != "" {
		t.Fatalf("新配置的 themeMode 应该是空，实际 %q", a.themeMode)
	}
	a.section = sectionSettings
	a.sideSel = "nav:" + sectionSettings
	tt := ui.NewTester(a.view, 1180, 760)
	if !tt.HasText("显示模式") {
		t.Errorf("设置页里没有显示模式: %q", tt.Texts())
	}
	if a.themeIdx != 2 {
		t.Errorf("默认应该选中「跟随系统」，实际下标 %d", a.themeIdx)
	}
	img := tt.Image()
	if img == nil {
		t.Fatal("没有渲染出图像")
	}
	if bgIsDark(img) {
		t.Fatal("还没选深色，窗口底色就是深的")
	}
	if err := tt.Click("深色"); err != nil {
		t.Fatalf("点不到深色: %v", err)
	}
	tt.Frame()
	if a.themeMode != config.ThemeDark {
		t.Errorf("点了深色 themeMode = %q，不是 dark", a.themeMode)
	}
	if got := config.Get().Theme; got != config.ThemeDark {
		t.Errorf("配置里的显示模式 = %q，不是 dark", got)
	}
	if !bgIsDark(tt.Image()) {
		t.Fatalf("点了深色，窗口底色还是浅的 (%v)", tt.Image().RGBAAt(tt.Image().Bounds().Dx()-8, 8))
	}
	// 切回跟随系统：测试器的系统是浅色，界面跟着变回去。
	if err := tt.Click("跟随系统"); err != nil {
		t.Fatalf("点不到跟随系统: %v", err)
	}
	tt.Frame()
	if a.themeMode != config.ThemeSystem {
		t.Errorf("切回跟随系统 themeMode = %q，不是 system", a.themeMode)
	}
	if got := config.Get().Theme; got != config.ThemeSystem {
		t.Errorf("配置里的显示模式 = %q，不是 system", got)
	}
	if bgIsDark(tt.Image()) {
		t.Fatal("切回跟随系统后，窗口底色还是深的")
	}
}

// TestThemeFollowsSystem 跟随系统时，系统换深浅界面就跟着换。
func TestThemeFollowsSystem(t *testing.T) {
	a := newTestApp(t)
	a.themeMode = config.ThemeSystem
	tt := ui.NewTester(a.view, 1180, 760)
	img := tt.Image()
	if img == nil {
		t.Fatal("没有渲染出图像")
	}
	if bgIsDark(img) {
		t.Fatal("系统是浅色，界面不该是深色")
	}
	tt.SetDark(true)
	tt.Frame()
	img = tt.Image()
	if !bgIsDark(img) {
		t.Fatalf("系统换成深色，界面还是浅的 (%v)", img.RGBAAt(img.Bounds().Dx()-8, 8))
	}
}

// TestThemeForcedMode 固定浅色或深色时，系统的深浅影响不到界面。
func TestThemeForcedMode(t *testing.T) {
	t.Run("固定浅色，系统是深色", func(t *testing.T) {
		a := newTestApp(t)
		a.themeMode = config.ThemeLight
		tt := ui.NewTesterWith(a.view, 1180, 760, ui.TesterOptions{Dark: true})
		tt.Frame()
		img := tt.Image()
		if img == nil {
			t.Fatal("没有渲染出图像")
		}
		if bgIsDark(img) {
			t.Fatalf("固定浅色时窗口底色是深的 (%v)", img.RGBAAt(img.Bounds().Dx()-8, 8))
		}
	})
	t.Run("固定深色，系统是浅色", func(t *testing.T) {
		a := newTestApp(t)
		a.themeMode = config.ThemeDark
		tt := ui.NewTester(a.view, 1180, 760)
		tt.Frame()
		img := tt.Image()
		if img == nil {
			t.Fatal("没有渲染出图像")
		}
		if !bgIsDark(img) {
			t.Fatalf("固定深色时窗口底色是浅的 (%v)", img.RGBAAt(img.Bounds().Dx()-8, 8))
		}
	})
}
