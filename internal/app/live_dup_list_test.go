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

// TestLiveListSearchDup 回归：看理想 + 列表视图 + 搜索，列表里不能出现一模一样的条目。
//
// 看理想的接口不分页（一次返回全量，page 参数不认），以前界面按
// 「一页满不满 15 条」猜还有没有下一页，猜错了，列表视图触底自动加载
// 每触发一次就把同一份全量再拼一遍，搜完词后触底条件永远成立，
// 一模一样的条目就不停地堆进来。现在平台直接说没有下一页了。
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
	items, hasMore, err := p.Items(cats[0].ID, nil, 0, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("一次返回 %d 条，hasMore=%v", len(items), hasMore)
	if hasMore {
		t.Errorf("看理想的接口不分页，hasMore 不该是 true，不然界面又会去翻第二页")
	}

	// 走一遍界面：列表视图 + 搜索 + 连续几帧（以前自动加载就是在帧间触发的）。
	a := newTestApp(t)
	a.platforms = []platform.Platform{p}
	a.active = 0
	a.state().catID = cats[0].ID
	a.state().items = items
	a.state().page = 2
	a.viewMode = 1 // 列表视图
	a.state().query = "电影"
	tt := ui.NewTester(a.view, 1180, 760)
	for i := 0; i < 12; i++ {
		tt.Frame()
		time.Sleep(400 * time.Millisecond)
		tt.Frame()
	}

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
