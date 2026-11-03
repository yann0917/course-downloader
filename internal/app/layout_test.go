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

	// 顶栏：平台名要贴着窗口上边。
	r, ok := tt.Find("樊登读书")
	if !ok {
		t.Fatalf("没有找到平台名，文字是 %q", tt.Texts())
	}
	if r.Y > 60 {
		t.Errorf("平台名在 y=%.0f，没有贴在顶栏上", r.Y)
	}

	// 筛选条：在顶栏下面。
	chip, ok := tt.Find("最新")
	if !ok {
		t.Fatalf("没有找到排序按钮，文字是 %q", tt.Texts())
	}
	if chip.Y < r.Y {
		t.Errorf("排序按钮在 y=%.0f，比顶栏还高", chip.Y)
	}
	if chip.Y > 140 {
		t.Errorf("排序按钮在 y=%.0f，离顶栏太远了", chip.Y)
	}

	// 内容列表：在筛选条下面，而且要有高度。
	row, ok := tt.Find("被讨厌的勇气")
	if !ok {
		t.Fatalf("没有找到列表里的书名，文字是 %q", tt.Texts())
	}
	if row.Y < chip.Y {
		t.Errorf("书名在 y=%.0f，比筛选条还高", row.Y)
	}
	if row.Y > 260 {
		t.Errorf("书名在 y=%.0f，列表被挤到下面去了", row.Y)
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

	r, ok := tt.Find("下载")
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
