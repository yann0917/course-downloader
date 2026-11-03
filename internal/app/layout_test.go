package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/platform"
)

// TestLayoutPositions 界面上各个部分要待在它该在的位置。
//
// 之前顶栏和筛选条用了 Fill（撑满父容器），把整列的高度吃光，
// 下面的列表被挤成 0，窗口看起来就是一片白。这个测试盯住位置，
// 免得以后再犯。
func TestLayoutPositions(t *testing.T) {
	a := newTestApp(t)
	fakeData(a)
	tt := ui.NewTester(a.view, 1180, 760)

	// 工具栏：视图切换按钮在顶栏里，要贴着窗口上边。
	toolbar, ok := tt.Find("网格")
	if !ok {
		t.Fatalf("没有找到视图切换，文字是 %q", tt.Texts())
	}
	if toolbar.Y > 56 {
		t.Errorf("视图切换在 y=%.0f，没有在顶栏里", toolbar.Y)
	}

	// 筛选条：在顶栏下面。
	chip, ok := tt.Find("最新")
	if !ok {
		t.Fatalf("没有找到排序按钮，文字是 %q", tt.Texts())
	}
	if chip.Y < toolbar.Y {
		t.Errorf("排序按钮在 y=%.0f，比顶栏还高", chip.Y)
	}
	if chip.Y > 120 {
		t.Errorf("排序按钮在 y=%.0f，离顶栏太远了", chip.Y)
	}

	// 内容：在筛选条下面，而且要在窗口里。
	// 网格里书名在封面下面，所以位置比筛选条低一些是正常的。
	card, ok := tt.Find("被讨厌的勇气")
	if !ok {
		t.Fatalf("没有找到列表里的书名，文字是 %q", tt.Texts())
	}
	if card.Y < chip.Y {
		t.Errorf("书名在 y=%.0f，比筛选条还高", card.Y)
	}
	if card.Y > 700 {
		t.Errorf("书名在 y=%.0f，列表被挤到下面去了", card.Y)
	}
}

// TestDetailPanelOnTheRight 详情面板要出现在右边。
func TestDetailPanelOnTheRight(t *testing.T) {
	a := newTestApp(t)
	fakeData(a)
	d := platformDetailStub()
	a.detail = &d
	a.detailID = "book:1"
	tt := ui.NewTester(a.view, 1180, 760)

	r, ok := tt.Find("全部下载")
	if !ok {
		t.Fatalf("详情里没有下载按钮，文字是 %q", tt.Texts())
	}
	if r.X < 700 {
		t.Errorf("详情面板的下载按钮在 x=%.0f，没有出现在右边", r.X)
	}
}

// TestEmptyListHasHint 列表空的时候要有提示，不是白屏。
func TestEmptyListHasHint(t *testing.T) {
	a := newTestApp(t)
	fakeData(a)
	// 分类有了，但这一页没有内容。
	a.state().items = nil
	tt := ui.NewTester(a.view, 1180, 760)
	if !tt.HasText("还没有内容") {
		t.Errorf("空列表没有提示，文字是 %q", tt.Texts())
	}
}

// TestDownloadModalSelectsFormat 下载弹窗要默认选一个格式。
func TestDownloadModalSelectsFormat(t *testing.T) {
	a := newTestApp(t)
	fakeData(a)
	a.downloadOpen = true
	a.downloadTarget = "book:1"
	a.downloadTitle = "被讨厌的勇气"
	// 不预设格式，弹窗自己要挑一个。
	tt := ui.NewTester(a.view, 1180, 760)
	if a.downloadFormat == "" {
		t.Error("下载弹窗没有默认选中的格式")
	}
	if !tt.HasText("MP3 音频") {
		t.Errorf("弹窗里没有格式选项，文字是 %q", tt.Texts())
	}
}

// platformDetailStub 造一份详情。
func platformDetailStub() platform.Detail {
	return platform.Detail{
		Item: platform.Item{ID: "book:1", Title: "被讨厌的勇气", Author: "岸见一郎"},
		Chapters: []platform.Chapter{
			{ID: "1", Title: "第一讲", Seq: "01"},
		},
		CanAudio: true,
	}
}
