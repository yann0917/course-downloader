package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/platform"
)

// TestRenderFilterBar 拿真实的分类数量渲染一下筛选条。
func TestRenderFilterBar(t *testing.T) {
	t.Setenv("SNAPSHOT_DIR", "/tmp/course-downloader-shots")
	a := newTestApp(t)
	st := a.state()
	// 樊登讲书真实的子分类和年份数量。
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
			{ID: 2024, Name: "2024年"}, {ID: 2023, Name: "2023年"}, {ID: 2022, Name: "2022年"},
			{ID: 2021, Name: "2021年"}, {ID: 2020, Name: "2020年"}, {ID: 2019, Name: "2019年"},
			{ID: 2018, Name: "2018年"}, {ID: 2017, Name: "2017年"}, {ID: 2016, Name: "2016年"},
			{ID: 2015, Name: "2015年"}, {ID: 2014, Name: "2014年"}, {ID: 2013, Name: "2013年"},
		},
	}}
	st.catID = "1"
	st.subID = "s1"
	st.items = []platform.Item{
		{ID: "book:1", Title: "被讨厌的勇气", Author: "岸见一郎", Meta: "2024-03-01", Kind: "book"},
	}
	tt := ui.NewTester(a.view, 1180, 760)
	tt.Frame()
	savePNG(t, tt, "9-filter")
	// 顺便看看窄窗口（详情面板占着位置）是什么样。
	tt2 := ui.NewTester(a.view, 900, 760)
	tt2.Frame()
	savePNG(t, tt2, "10-filter-narrow")
	// 最窄的情况。
	tt3 := ui.NewTester(a.view, 700, 760)
	tt3.Frame()
	savePNG(t, tt3, "11-filter-tiny")
}
