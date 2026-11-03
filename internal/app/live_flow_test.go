package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/config"
	"github.com/yann0917/course-downloader/internal/platform"
)

// waitFor 一直走到条件满足为止，中间要睡觉，因为取数据是后台线程在做。
func waitFor(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if cond() {
			// 状态变了，再走一帧，让它画出来。
			tt.Frame()
			return
		}
		time.Sleep(50 * time.Millisecond)
		tt.Frame()
	}
	t.Fatalf("等了太久还没%s", what)
}

// TestLiveFlow 用真的接口把整个流程走一遍：取分类、点课程、打开详情、换排序。
func TestLiveFlow(t *testing.T) {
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

	a := New()
	tt := ui.NewTester(a.view, 1180, 760)
	st := a.state()
	// 启动：取分类、取用户。
	a.Start()

	// 1. 分类自己会出来。
	waitFor(t, tt, "取到分类", func() bool { return len(st.cats) > 0 })
	t.Logf("分类: %d 个", len(st.cats))
	for _, c := range st.cats {
		t.Logf("  %s", c.Name)
	}

	// 2. 点「课程」这个分类。
	if err := tt.Click("课程"); err != nil {
		t.Fatalf("点不到课程分类: %v", err)
	}
	// 要等分类真的切过去、内容重新取回来，不能只看列表非空。
	waitFor(t, tt, "切到课程分类", func() bool {
		return st.catID == "4" && !st.loading && len(st.items) > 0 && strings.HasPrefix(st.items[0].ID, "course:")
	})
	if st.catID != "4" {
		t.Errorf("分类没有切过去，当前是 %q", st.catID)
	}
	t.Logf("课程 %d 门:", len(st.items))
	for _, it := range st.items {
		t.Logf("  %s", it.Title)
	}
	if len(st.items) == 0 {
		t.Fatal("没有课程")
	}

	// 3. 点开一门课，要能看到详情和章节。
	// 有些课上游本来就没有节目，所以挑一门有的来验。
	opened := false
	for _, it := range st.items {
		// 屏幕外的点不到，就不试了。
		if r, ok := tt.Find(it.Title); !ok || r.Y > 700 {
			continue
		}
		// 每次都要把上一次的详情清掉，不然等不到新的。
		a.detail = nil
		a.detailID = ""
		a.detailErr = ""
		if err := tt.Click(it.Title); err != nil {
			t.Logf("点不到 %q: %v", it.Title, err)
			continue
		}
		waitFor(t, tt, "打开课程详情", func() bool { return a.detail != nil || a.detailErr != "" })
		if a.detailErr != "" {
			t.Fatalf("取《%s》详情出错: %s", it.Title, a.detailErr)
		}
		t.Logf("详情《%s》章节 %d 个", a.detail.Title, len(a.detail.Chapters))
		if len(a.detail.Chapters) == 0 {
			t.Log("  （这门课上游本来就没有节目，换一门）")
			continue
		}
		tt.Frame()
		if !tt.HasText(a.detail.Chapters[0].Title) {
			t.Errorf("详情面板里没有第一章节 %q，文字是 %q", a.detail.Chapters[0].Title, tt.Texts())
		}
		opened = true
		break
	}
	if !opened {
		t.Fatal("所有课程都没有章节，没验到章节列表")
	}

	// 4. 换排序，要重新取数据，而且结果得不一样。
	before := append([]string{}, titles(st.items)...)
	if err := tt.Click("最热"); err != nil {
		t.Fatalf("点不到最热: %v", err)
	}
	waitFor(t, tt, "按最热重新取", func() bool { return !st.loading && len(st.items) > 0 && titles(st.items)[0] != before[0] })
	after := titles(st.items)
	t.Logf("最新: %s", before[0])
	t.Logf("最热: %s", after[0])
	if before[0] == after[0] {
		t.Errorf("换了排序结果没变")
	}
}

// titles 把标题列表取出来。
func titles(items []platform.Item) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.Title)
	}
	return out
}

// TestLiveVistopiaFlow 换到看理想，把同样的流程再走一遍。
func TestLiveVistopiaFlow(t *testing.T) {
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

	a := New()
	tt := ui.NewTester(a.view, 1180, 760)
	a.Start()

	// 切到看理想。
	if err := tt.Click("看理想"); err != nil {
		t.Fatalf("点不到看理想: %v", err)
	}
	// 换了平台之后，浏览状态也跟着换，所以要拿当前的状态。
	waitFor(t, tt, "切到看理想", func() bool {
		return a.platform().ID() == platform.Vistopia && len(a.state().cats) > 0
	})
	st := a.state()
	t.Logf("看理想 %d 个专栏", len(st.cats))
	for _, c := range st.cats {
		t.Logf("  %s", c.Name)
	}

	// 第一个专栏里的第一门课。
	waitFor(t, tt, "取到课程", func() bool { return !st.loading && len(st.items) > 0 })
	t.Logf("专栏 %s 里 %d 门课", st.cats[0].Name, len(st.items))
	if len(st.items) == 0 {
		t.Skip("这个专栏没有课")
	}

	// 打开详情。
	title := st.items[0].Title
	if r, ok := tt.Find(title); !ok || r.Y > 700 {
		t.Skipf("第一门课在屏幕外，跳过: %s", title)
	}
	a.detail = nil
	a.detailID = ""
	a.detailErr = ""
	if err := tt.Click(title); err != nil {
		t.Fatalf("点不到 %q: %v", title, err)
	}
	waitFor(t, tt, "打开详情", func() bool { return a.detail != nil || a.detailErr != "" })
	if a.detailErr != "" {
		t.Fatalf("取详情出错: %s", a.detailErr)
	}
	t.Logf("详情《%s》章节 %d 个", a.detail.Title, len(a.detail.Chapters))
	tt.Frame()
	if len(a.detail.Chapters) > 0 && !tt.HasText(a.detail.Chapters[0].Title) {
		t.Errorf("详情面板里没有第一章节 %q，文字是 %q", a.detail.Chapters[0].Title, tt.Texts())
	}
}

// TestLiveBookDetail 用真的书验证详情面板。
func TestLiveBookDetail(t *testing.T) {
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

	a := New()
	tt := ui.NewTester(a.view, 1180, 760)
	a.Start()
	st := a.state()
	waitFor(t, tt, "取到分类", func() bool { return len(st.cats) > 0 })
	waitFor(t, tt, "取到书", func() bool { return !st.loading && len(st.items) > 0 })
	if len(st.items) == 0 {
		t.Skip("没有书")
	}

	title := st.items[0].Title
	r, ok := tt.Find(title)
	t.Logf("第一本书 %q 位置 %+v ok=%v", title, r, ok)
	if !ok || r.Y > 700 {
		t.Skipf("第一本书在屏幕外，跳过: %s", title)
	}
	a.detail = nil
	a.detailID = ""
	a.detailErr = ""
	if err := tt.Click(title); err != nil {
		t.Fatalf("点不到 %q: %v", title, err)
	}
	waitFor(t, tt, "打开详情", func() bool { return a.detail != nil || a.detailErr != "" })
	if a.detailErr != "" {
		t.Fatalf("取详情出错: %s", a.detailErr)
	}
	t.Logf("《%s》 文字稿 %d 字，可用格式 %v", a.detail.Title, len(a.detailMD), a.detail.AvailableFormats)
	tt.Frame()

	// 面板上要有只有详情接口才有的东西。
	if !tt.HasText("文字稿") {
		t.Errorf("面板上没有「文字稿」: %q", tt.Texts())
	}
	// 文字稿要真的渲染出来（取第一句话的一部分）。
	if len(a.detailMD) > 120 {
		// 找一句正文里的字，看它有没有画出来。
		// 去掉 Markdown 的标记再找一句正文。
		line := a.detailMD
		if i := strings.IndexByte(line, 10); i > 0 {
			line = line[:i]
		}
		line = strings.TrimLeft(line, "#*>- ")
		if len(line) > 8 && !tt.HasText(line[:8]) {
			t.Errorf("文字稿没显示出来（找 %q），文字是 %q", line[:8], tt.Texts())
		}
	} else {
		t.Logf("  （这本书的文字稿很短：%q）", a.detailMD)
	}
	// 格式按钮按接口给的显示。
	for _, want := range []string{"MP3 音频"} {
		if !tt.HasText(want) {
			t.Errorf("面板上没有 %q: %q", want, tt.Texts())
		}
	}
}
