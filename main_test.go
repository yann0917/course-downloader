package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/app"
)

// TestView 窗口的界面能构建出来，两个平台都在侧边栏里。
func TestView(t *testing.T) {
	a := app.New()
	tt := ui.NewTester(a.ViewFunc(), 1180, 760)
	texts := tt.Texts()
	if !tt.HasText("樊登读书") {
		t.Errorf("界面上没有樊登读书，文字是 %q", texts)
	}
	if !tt.HasText("看理想") {
		t.Errorf("界面上没有看理想，文字是 %q", texts)
	}
}
