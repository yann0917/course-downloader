package app

import (
	"fmt"
	"image"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/platform"
)

// TestReproBarPixelsVisible 播放条不光要在树里，还要真的画出来：
// 卡在入场动效（Opacity 0）里的播放条，找得到、量得到，就是看不见。
func TestReproBarPixelsVisible(t *testing.T) {
	srv := httptest.NewServer(http.FileServer(http.Dir("testdata")))
	defer srv.Close()
	a, f := newFakeApp(t)
	f.details["course:2"].Chapters = []platform.Chapter{
		{ID: "1", Title: "第一节", Seq: "01", AudioURL: srv.URL + "/player-long1.mp3"},
	}
	a.setVolume(0)
	tt := ui.NewTester(a.view, 1180, 760)

	if err := tt.Click("高效阅读必修课"); err != nil {
		t.Fatalf("点不到课程: %v", err)
	}
	for i := 0; i < 50 && a.detail == nil; i++ {
		tt.Frame()
	}
	tt.Frame()
	if err := tt.Click("播放 第一节"); err != nil {
		t.Fatalf("点不到播放: %v", err)
	}
	waitPlaying(t, a, "course:2/1")
	settleMotion(tt)

	var rect ui.Rect
	found := false
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "播放/暂停 ") {
			rect, found = tt.Find(s)
			break
		}
	}
	if !found {
		t.Fatalf("播放条定位不到: %q", tt.Texts())
	}
	img := tt.Image()
	if img == nil {
		t.Fatal("没有渲染出图像")
	}
	if drawn := pixelsDrawn(img, rect); drawn < 20 {
		t.Fatalf("播放/暂停按钮在 %+v，但那里只画出了 %d 个像素——播放条卡在透明度 0", rect, drawn)
	}
}

// TestReproBarVisibleWithTallGrid 网格铺满窗口时播放条也得在：
// 主内容曾用 Fill 抢满父高度，内容一高播放条就被顶出窗口裁掉，
// 内容矮（下载任务、几本书的小数据）时条又露出来，故只有矮数据的老测试全绿。
func TestReproBarVisibleWithTallGrid(t *testing.T) {
	srv := httptest.NewServer(http.FileServer(http.Dir("testdata")))
	defer srv.Close()
	a, f := newFakeApp(t)
	// 三十本书把网格撑过窗口高度，复现「内容一高条就没了」。
	// ID 用 extra 前缀，别跟假平台已有的 book:1 撞了 key。
	for i := range 30 {
		f.items = append(f.items, platform.Item{
			ID: fmt.Sprintf("extra:%d", i), Title: fmt.Sprintf("书 %d", i),
			Author: "作者", Meta: "2024", Kind: "book",
		})
	}
	f.details["course:2"].Chapters = []platform.Chapter{
		{ID: "1", Title: "第一节", Seq: "01", AudioURL: srv.URL + "/player-long1.mp3"},
	}
	a.setVolume(0)
	tt := ui.NewTester(a.view, 1180, 760)

	if err := tt.Click("高效阅读必修课"); err != nil {
		t.Fatalf("点不到课程: %v", err)
	}
	for i := 0; i < 50 && a.detail == nil; i++ {
		tt.Frame()
	}
	tt.Frame()
	if err := tt.Click("播放 第一节"); err != nil {
		t.Fatalf("点不到播放: %v", err)
	}
	waitPlaying(t, a, "course:2/1")
	settleMotion(tt)
	checkBarPixels(t, tt, "网格撑满时")

	// 播放中切分类（详情关掉、网格重载），条不能跟着消失。
	if err := tt.Click("樊登讲书"); err != nil {
		t.Fatalf("点不到分类: %v", err)
	}
	pumpFrame(tt, 20)
	settleMotion(tt)
	checkBarPixels(t, tt, "切分类之后")
}

// checkBarPixels 播放/暂停按钮既要在树里，也要真的画出像素来。
func checkBarPixels(t *testing.T, tt *ui.Tester, where string) {
	t.Helper()
	var rect ui.Rect
	found := false
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "播放/暂停 ") {
			rect, found = tt.Find(s)
			break
		}
	}
	if !found {
		t.Fatalf("%s: 播放条定位不到: %q", where, tt.Texts())
	}
	img := tt.Image()
	if img == nil {
		t.Fatalf("%s: 没有渲染出图像", where)
	}
	if drawn := pixelsDrawn(img, rect); drawn < 20 {
		t.Fatalf("%s: 播放/暂停按钮在 %+v，但那里只画出了 %d 个像素", where, rect, drawn)
	}
}

// pixelsDrawn 数出矩形里和窗口底色不一样的像素个数。
// 一行图标和文字远不止 20 个，卡在 Opacity 0 时接近 0。
func pixelsDrawn(img *image.RGBA, rect ui.Rect) int {
	x0, y0 := int(rect.X), int(rect.Y)
	x1, y1 := int(rect.X+rect.W), int(rect.Y+rect.H)
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > img.Bounds().Dx() {
		x1 = img.Bounds().Dx()
	}
	if y1 > img.Bounds().Dy() {
		y1 = img.Bounds().Dy()
	}
	if x1 <= x0 || y1 <= y0 {
		return 0
	}
	// 底色取窗口右上角（标题栏下面一点），播放条在那里没有东西。
	base := img.RGBAAt(img.Bounds().Dx()-8, 8)
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := img.RGBAAt(x, y)
			dr := int(c.R) - int(base.R)
			dg := int(c.G) - int(base.G)
			db := int(c.B) - int(base.B)
			if dr*dr+dg*dg+db*db > 600 {
				n++
			}
		}
	}
	return n
}
