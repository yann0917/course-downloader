package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/config"
	"github.com/yann0917/course-downloader/internal/platform"
	"github.com/yann0917/course-downloader/internal/vistopia"
)

// TestLiveListSearchDup 复现：看理想 + 列表视图 + 搜索，列表里出现一模一样的条目。
func TestLiveListSearchDup(t *testing.T) {
	if os.Getenv("LIVE") == "" {
		t.Skip("设置 LIVE=1 才会真的联网")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), config.SeedYAML(), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := config.Load(); err != nil {
		t.Fatal(err)
	}
	p := vistopia.New()
	cats, err := p.Categories()
	if err != nil {
		t.Fatal(err)
	}
	items, err := p.Items(cats[0].ID, nil, 0, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("第一页 %d 条，hasMore 应该是 %v", len(items), len(items) >= 15)

	// 直接看接口翻页到底返回什么。
	if len(items) >= 15 {
		p2, err := p.Items(cats[0].ID, nil, 0, 1, 2)
		if err != nil {
			t.Logf("第二页报错: %v", err)
		} else {
			t.Logf("第二页 %d 条", len(p2))
			if len(p2) > 0 && items[0].ID == p2[0].ID {
				t.Errorf("第二页跟第一页的第一条一样（%s），翻页没翻，append 会重复", items[0].ID)
			}
		}
	}

	// 完整走一遍界面：列表视图 + 搜索 + 连续几帧（自动加载会在帧间触发）。
	a := newTestApp(t)
	a.platforms = []platform.Platform{p}
	a.active = 0
	a.state().catID = cats[0].ID
	a.state().items = items
	a.state().page = 2
	a.state().hasMore = true
	a.viewMode = 1 // 列表视图
	a.state().query = "电影"
	tt := ui.NewTester(a.view, 1180, 760)
	for i := 0; i < 12; i++ {
		tt.Frame()
		time.Sleep(400 * time.Millisecond) // 等自动加载的请求回来
		tt.Frame()
	}

	// 数 st.items 里重复的条目。
	st := a.state()
	seen := map[string]int{}
	for _, it := range st.items {
		seen[it.ID]++
	}
	dups := 0
	for id, n := range seen {
		if n > 1 {
			dups++
			if dups <= 3 {
				t.Logf("  id=%s 出现 %d 次", id, n)
			}
		}
	}
	t.Logf("列表里共 %d 条，其中 %d 个 id 重复了；hasMore=%v", len(st.items), dups, st.hasMore)
	if dups > 0 {
		t.Errorf("列表里有 %d 个重复条目", dups)
	}
}
