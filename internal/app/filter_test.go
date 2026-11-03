package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/platform"
)

// newFilterApp 造一个带真实数量子分类的应用。
func newFilterApp(t *testing.T) *App {
	t.Helper()
	a := newTestApp(t)
	st := a.state()
	st.cats = []platform.Category{{
		ID:   "1",
		Name: "樊登讲书",
		Subs: []platform.SubCategory{
			{ID: "s0", Name: "全部"}, {ID: "s1", Name: "心安之地"}, {ID: "s2", Name: "自我进阶"},
			{ID: "s3", Name: "亲子家庭"}, {ID: "s4", Name: "人文历史"}, {ID: "s5", Name: "财富思维"},
			{ID: "s6", Name: "社会与科学"}, {ID: "s7", Name: "健康生活"}, {ID: "s8", Name: "作者光临"},
		},
		Years: []platform.Year{
			{ID: 0, Name: "全部"}, {ID: 2026, Name: "2026年"}, {ID: 2025, Name: "2025年"},
			{ID: 2024, Name: "2024年"}, {ID: 2023, Name: "2023年"},
		},
	}}
	st.catID = "1"
	st.items = []platform.Item{{ID: "book:1", Title: "被讨厌的勇气", Kind: "book"}}
	return a
}

// allSubs 是上面那个分类的全部子分类名字。
var allSubs = []string{"全部", "心安之地", "自我进阶", "亲子家庭", "人文历史",
	"财富思维", "社会与科学", "健康生活", "作者光临"}

// TestAllSubChipsVisible 所有子分类都要看得见，不能挤到屏幕外面去。
func TestAllSubChipsVisible(t *testing.T) {
	for _, width := range []int{1180, 900, 700} {
		a := newFilterApp(t)
		tt := ui.NewTester(a.view, width, 760)
		tt.Frame()
		for _, name := range allSubs {
			r, ok := tt.Find(name)
			if !ok {
				t.Errorf("宽度 %d：找不到子分类 %q", width, name)
				continue
			}
			if r.X < 0 || r.X+r.W > float32(width) || r.Y < 0 || r.Y+r.H > 760 {
				t.Errorf("宽度 %d：子分类 %q 在 (%.0f, %.0f) 宽 %.0f，在屏幕外面", width, name, r.X, r.Y, r.W)
			}
		}
	}
}

// TestSubChipSelect 点了子分类要真的选中它，窄窗口下也要点得到。
func TestSubChipSelect(t *testing.T) {
	a := newFilterApp(t)
	tt := ui.NewTester(a.view, 700, 760)
	st := a.state()
	tt.Frame()
	cases := map[string]string{"作者光临": "s8", "健康生活": "s7", "人文历史": "s4", "全部": "s0"}
	for name, want := range cases {
		if err := tt.Click(name); err != nil {
			t.Fatalf("点不到 %q: %v", name, err)
		}
		tt.Frame()
		if st.subID != want {
			t.Errorf("点了 %q 之后选中的子分类是 %q，应该是 %q", name, st.subID, want)
		}
	}
}

// TestYearSelect 年份下拉框要能选，选完要记下年份。
func TestYearSelect(t *testing.T) {
	a := newFilterApp(t)
	tt := ui.NewTester(a.view, 1180, 760)
	st := a.state()

	// 下拉框要显示当前选中的年份。
	if !tt.HasText("年份：全部") {
		t.Errorf("年份下拉框没有显示: %q", tt.Texts())
	}
	// 打开下拉框。
	if err := tt.Click("年份：全部"); err != nil {
		t.Fatalf("点不到年份下拉框: %v", err)
	}
	tt.Frame()
	if !tt.HasText("2024年") {
		t.Fatalf("下拉框没有打开，文字是 %q", tt.Texts())
	}
	// 选 2024年。
	if err := tt.Click("2024年"); err != nil {
		t.Fatalf("点不到 2024年: %v", err)
	}
	for i := 0; i < 20; i++ {
		tt.Frame()
	}
	if st.yearLabel != "2024年" {
		t.Errorf("下拉框选的是 %q", st.yearLabel)
	}
	if st.year != 2024 {
		t.Errorf("传给接口的年份是 %d，应该是 2024", st.year)
	}
}

// TestToolbarNarrow 窗口窄的时候工具栏不能坏，名字不能挤成一竖列。
func TestToolbarNarrow(t *testing.T) {
	a := newFilterApp(t)
	tt := ui.NewTester(a.view, 700, 760)
	tt.Frame()
	r, ok := tt.Find("樊登读书")
	if !ok {
		t.Fatal("找不到平台名")
	}
	// 挤成一竖列的话，高度就很大了。
	if r.H > 30 {
		t.Errorf("平台名高 %.0f，窗口太窄的时候换行了", r.H)
	}
	if r.X+r.W > 700 {
		t.Errorf("平台名跑到屏幕外面了: x=%.0f 宽 %.0f", r.X, r.W)
	}
}
