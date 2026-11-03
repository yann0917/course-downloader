package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/app"
	"github.com/yann0917/course-downloader/internal/config"
)

// TestView 窗口的界面能构建出来，两个平台都在侧边栏里。
func TestView(t *testing.T) {
	// 配置放到临时目录里，别动用户真的配置。
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("aeskey: \"\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	config.SetDir(dir)
	if err := config.Load(); err != nil {
		t.Fatal(err)
	}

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
