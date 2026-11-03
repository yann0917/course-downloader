package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/config"
)

// TestLiveSnapshot 用真的数据渲染一遍，把图存下来。
func TestLiveSnapshot(t *testing.T) {
	if os.Getenv("LIVE") == "" {
		t.Skip("设置 LIVE=1 才会真的联网")
	}
	dir := t.TempDir()
	config.SetDir(dir)
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), config.SeedYAML(), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := config.Load(); err != nil {
		t.Fatal(err)
	}
	out := os.Getenv("SNAPSHOT_DIR")
	if out == "" {
		out = "/tmp/course-downloader-shots"
	}
	os.MkdirAll(out, 0o755)

	a := New()
	tt := ui.NewTester(a.view, 1180, 760)
	a.Start()
	st := a.state()
	waitFor(t, tt, "取到内容", func() bool { return !st.loading && len(st.items) > 0 })

	// 等封面下下来。
	for i := 0; i < 100; i++ {
		ready := true
		for _, it := range st.items {
			if it.Cover != "" && a.images.get(it.Cover) == nil {
				ready = false
				break
			}
		}
		if ready {
			break
		}
		time.Sleep(100 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	savePNG(t, tt, "live-library")

	// 打开第一本书的详情。
	if len(st.items) > 0 {
		title := st.items[0].Title
		if r, ok := tt.Find(title); ok && r.Y < 700 {
			a.detail = nil
			a.detailID = ""
			if err := tt.Click(title); err == nil {
				waitFor(t, tt, "打开详情", func() bool { return a.detail != nil || a.detailErr != "" })
				tt.Frame()
				savePNG(t, tt, "live-detail")
			}
		}
	}
}
