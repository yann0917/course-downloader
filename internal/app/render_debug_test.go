package app

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/platform"
)

// snapshot 把界面渲染成 PNG 存下来，用来看一眼到底画出来没有。
func snapshot(t *testing.T, name string, a *App) {
	t.Helper()
	tt := ui.NewTester(a.view, 1180, 760)
	img := tt.Image()
	if img == nil {
		t.Fatalf("%s: 没有渲染出图像", name)
	}
	dir := os.Getenv("SNAPSHOT_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	out := filepath.Join(dir, name+".png")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	t.Logf("%s -> %s", name, out)
}

// fakeData 装一份假数据，界面才有东西可画。
func fakeData(a *App) {
	st := a.state()
	st.cats = []platform.Category{
		{ID: "1", Name: "樊登讲书", Subs: []platform.SubCategory{{ID: "10", Name: "心理学", IDs: []int{101}}}, Years: []platform.Year{{ID: 0, Name: "不限"}, {ID: 2024, Name: "2024"}}},
		{ID: "4", Name: "课程"},
	}
	st.catID = "1"
	st.items = []platform.Item{
		{ID: "book:1", Title: "被讨厌的勇气", Author: "岸见一郎", Summary: "用阿德勒心理学讲人际关系", Meta: "2024-03-01", Kind: "book"},
		{ID: "book:2", Title: "认知觉醒", Author: "周岭", Summary: "打开大脑觉察的底层逻辑", Meta: "2024-01-15", Kind: "book"},
		{ID: "book:3", Title: "金钱心理学", Author: "摩根·豪泽尔", Summary: "关于金钱的思考", Meta: "2023-11-02", Kind: "book"},
	}
}

// TestRenderSnapshots 把各个页面都渲染一遍存成图。
func TestRenderSnapshots(t *testing.T) {
	t.Setenv("SNAPSHOT_DIR", "/tmp/course-downloader-shots")

	a := newTestApp(t)
	fakeData(a)
	snapshot(t, "1-library", a)

	a2 := newTestApp(t)
	fakeData(a2)
	a2.detail = &platform.Detail{
		Item: platform.Item{ID: "book:1", Title: "被讨厌的勇气", Author: "岸见一郎", Summary: "用阿德勒心理学讲人际关系", Kind: "book"},
		Chapters: []platform.Chapter{
			{ID: "1", Title: "第一讲", Seq: "01", Duration: 1800},
			{ID: "2", Title: "第二讲", Seq: "02", Duration: 2400},
		},
		CanAudio: true,
	}
	a2.detailID = "book:1"
	snapshot(t, "2-detail", a2)

	a3 := newTestApp(t)
	fakeData(a3)
	a3.loginOpen = true
	snapshot(t, "3-login", a3)

	a4 := newTestApp(t)
	fakeData(a4)
	a4.downloadOpen = true
	a4.downloadTarget = "book:1"
	a4.downloadTitle = "被讨厌的勇气"
	snapshot(t, "4-download", a4)

	// 有会员提醒的下载弹窗。
	a4b := newTestApp(t)
	fakeData(a4b)
	a4b.detail = &platform.Detail{
		Item:     platform.Item{ID: "book:1", Title: "被讨厌的勇气", Author: "岸见一郎"},
		NeedsVIP: true,
	}
	a4b.downloadOpen = true
	a4b.downloadTarget = "book:1"
	a4b.downloadTitle = "被讨厌的勇气"
	snapshot(t, "9-download-vip", a4b)

	// 更新提示，带着更新说明。
	a4c := newTestApp(t)
	fakeData(a4c)
	a4c.upd = updateState{found: true, prompted: true, open: true, phase: updateAvailable, progress: -1, info: &updateInfo{
		version: "1.1.0",
		notes:   "- 加了自动更新，有新版本会提示\n- 修了进度滑块拖不动的问题",
	}}
	snapshot(t, "10-update", a4c)

	a5 := newTestApp(t)
	a5.section = sectionDownloads
	a5.sideSel = "nav:" + sectionDownloads
	snapshot(t, "5-downloads", a5)

	a6 := newTestApp(t)
	a6.section = sectionSettings
	a6.sideSel = "nav:" + sectionSettings
	snapshot(t, "6-settings", a6)

	// 列表视图。
	a7 := newTestApp(t)
	fakeData(a7)
	a7.viewMode = 1
	snapshot(t, "7-list", a7)

	// 深色模式。
	a8 := newTestApp(t)
	fakeData(a8)
	tt := ui.NewTester(a8.view, 1180, 760)
	tt.SetDark(true)
	tt.Frame()
	img := tt.Image()
	out := filepath.Join(os.Getenv("SNAPSHOT_DIR"), "8-dark.png")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	t.Logf("8-dark -> %s", out)
}

// savePNG 把当前这一帧存成图片。
func savePNG(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	out := filepath.Join(os.Getenv("SNAPSHOT_DIR"), name+".png")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
	t.Logf("%s -> %s", name, out)
}
