package app

import (
	"context"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/platform"
)

// fakePlatform 是个假的平台，用来测界面上的点���。
// 它会记下界面传过来的排序方式，好检查是不是真的重新取了数据。
type fakePlatform struct {
	kind     platform.Kind
	items    []platform.Item
	details  map[string]*platform.Detail
	sortSeen int
	calls    int
}

func (f *fakePlatform) ID() platform.Kind { return f.kind }
func (f *fakePlatform) Name() string {
	if f.kind == platform.Vistopia {
		return "看理想"
	}
	return "樊登读书"
}
func (f *fakePlatform) Accent() string           { return "#c0392b" }
func (f *fakePlatform) LoggedIn() bool           { return true }
func (f *fakePlatform) User() platform.User      { return platform.User{Name: "测试用户"} }
func (f *fakePlatform) FetchUser() platform.User { return platform.User{Name: "测试用户"} }
func (f *fakePlatform) SendSMS(string) error     { return nil }
func (f *fakePlatform) Logout() error            { return nil }
func (f *fakePlatform) Categories() ([]platform.Category, error) {
	return []platform.Category{{ID: "1", Name: "樊登讲书"}}, nil
}
func (f *fakePlatform) Login(string, string) (platform.User, error) {
	return platform.User{}, nil
}
func (f *fakePlatform) LoginByPassword(string, string) (platform.User, error) {
	return platform.User{}, nil
}
func (f *fakePlatform) Items(categoryID string, subs []int, year int, sort int, page int) ([]platform.Item, error) {
	f.sortSeen = sort
	f.calls++
	return f.items, nil
}
func (f *fakePlatform) Detail(id string) (*platform.Detail, error) {
	if d, ok := f.details[id]; ok {
		return d, nil
	}
	return &platform.Detail{Item: platform.Item{ID: id, Title: "详情 " + id}}, nil
}
func (f *fakePlatform) Formats(id string) []platform.Format {
	return []platform.Format{
		{ID: "1", Label: "MP3 音频"},
		{ID: "2", Label: "MP4 视频"},
		{ID: "3", Label: "Markdown 文稿"},
	}
}
func (f *fakePlatform) Download(ctx context.Context, id string, format string, chapterID string, p platform.ProgressFunc) error {
	return nil
}

// newFakeApp 装一个假平台的应用。
func newFakeApp(t *testing.T) (*App, *fakePlatform) {
	t.Helper()
	a := newTestApp(t)
	f := &fakePlatform{
		kind: platform.FS,
		items: []platform.Item{
			{ID: "book:1", Title: "被讨厌的勇气", Author: "岸见一郎", Meta: "2024-03-01", Kind: "book"},
			{ID: "course:2", Title: "高效阅读必修课", Author: "樊登", Meta: "4节", Kind: "course"},
		},
		details: map[string]*platform.Detail{
			"book:1": {
				Item:     platform.Item{ID: "book:1", Title: "被讨厌的勇气", Author: "岸见一郎", Kind: "book"},
				Chapters: []platform.Chapter{{ID: "1", Title: "第一讲", Seq: "01"}},
				CanAudio: true,
			},
			"course:2": {
				Item:     platform.Item{ID: "course:2", Title: "高效阅读必修课", Author: "樊登", Kind: "course"},
				Chapters: []platform.Chapter{{ID: "1", Title: "第一节目", Seq: "01"}},
				CanAudio: true,
			},
		},
	}
	a.platforms = []platform.Platform{f}
	a.active = 0
	st := a.state()
	st.cats = []platform.Category{{ID: "1", Name: "樊登讲书"}}
	st.catID = "1"
	st.items = f.items
	return a, f
}

// TestClickCardOpensDetail 点卡片要能打开详情。
func TestClickCardOpensDetail(t *testing.T) {
	a, _ := newFakeApp(t)
	tt := ui.NewTester(a.view, 1180, 760)

	if err := tt.Click("被讨厌的勇气"); err != nil {
		t.Fatalf("点不到书名: %v", err)
	}
	// 详情是异步取的，给它一点时间。
	for i := 0; i < 50 && a.detail == nil; i++ {
		tt.Frame()
	}
	if a.detail == nil {
		t.Fatalf("点了卡片没打开详情，错误是 %q", a.detailErr)
	}
	tt.Frame() // 详情取回来之后再走一帧，面板才画出来
	if a.detail.Title != "被讨厌的勇气" {
		t.Errorf("打开的详情不对: %q", a.detail.Title)
	}
	if !tt.HasText("第一讲") {
		t.Errorf("详情面板里没有章节: %q", tt.Texts())
	}
}

// TestClickCourseCardOpensDetail 课程也要能打开详情。
func TestClickCourseCardOpensDetail(t *testing.T) {
	a, _ := newFakeApp(t)
	tt := ui.NewTester(a.view, 1180, 760)

	if err := tt.Click("高效阅读必修课"); err != nil {
		t.Fatalf("点不到课程名: %v", err)
	}
	for i := 0; i < 50 && a.detail == nil; i++ {
		tt.Frame()
	}
	if a.detail == nil {
		t.Fatalf("点了课程没打开详情，错误是 %q", a.detailErr)
	}
	tt.Frame() // 详情取回来之后再走一帧，面板才画出来
	if a.detail.Title != "高效阅读必修课" {
		t.Errorf("打开的详情不对: %q", a.detail.Title)
	}
	if !tt.HasText("第一节目") {
		t.Errorf("课程详情里没有节目: %q", tt.Texts())
	}
}

// TestSortReload 换排序要重新取数据，不然点了跟没点一样。
func TestSortReload(t *testing.T) {
	a, f := newFakeApp(t)
	tt := ui.NewTester(a.view, 1180, 760)

	before := f.calls
	if err := tt.Click("最热"); err != nil {
		t.Fatalf("点不到最热: %v", err)
	}
	for i := 0; i < 50 && f.calls == before; i++ {
		tt.Frame()
	}
	if f.calls == before {
		t.Fatal("点了最热没有重新取数据")
	}
	if f.sortSeen != 2 {
		t.Errorf("传给接口的排序是 %d，应该是 2（最热）", f.sortSeen)
	}
	if a.state().sortIdx != 1 {
		t.Errorf("状态里的排序下标是 %d，应该是 1", a.state().sortIdx)
	}
}

// TestSortLatest 切回最新也要重新取。
func TestSortLatest(t *testing.T) {
	a, f := newFakeApp(t)
	a.state().sortIdx = 1
	tt := ui.NewTester(a.view, 1180, 760)

	before := f.calls
	if err := tt.Click("最新"); err != nil {
		t.Fatalf("点不到最新: %v", err)
	}
	for i := 0; i < 50 && f.calls == before; i++ {
		tt.Frame()
	}
	if f.calls == before {
		t.Fatal("点了最新没有重新取数据")
	}
	if f.sortSeen != 1 {
		t.Errorf("传给接口的排序是 %d，应该是 1（最新）", f.sortSeen)
	}
}

// TestListRowOpensDetail 列表视图点一行也要打开详情。
func TestListRowOpensDetail(t *testing.T) {
	a, _ := newFakeApp(t)
	a.viewMode = 1
	tt := ui.NewTester(a.view, 1180, 760)

	if err := tt.Click("被讨厌的勇气"); err != nil {
		t.Fatalf("点不到书名: %v", err)
	}
	for i := 0; i < 50 && a.detail == nil; i++ {
		tt.Frame()
	}
	if a.detail == nil {
		t.Fatalf("点了列表没打开详情，错误是 %q", a.detailErr)
	}
}

// TestDetailShowsRealContent 详情面板要显示详情接口才有的东西，
// 不然跟列表里的内容一模一样，等于没调接口。
func TestDetailShowsRealContent(t *testing.T) {
	a, f := newFakeApp(t)
	// 给这本书加上只有详情接口才有的东西。
	f.details["book:1"].RichText = "<p>这是解读文稿的第一段。</p><p>第二段。</p>"
	f.details["book:1"].RichTextTitle = "文字稿"
	f.details["book:1"].AvailableFormats = []string{"1", "3"}
	tt := ui.NewTester(a.view, 1180, 760)

	if err := tt.Click("被讨厌的勇气"); err != nil {
		t.Fatalf("点不到书名: %v", err)
	}
	for i := 0; i < 50 && a.detail == nil; i++ {
		tt.Frame()
	}
	if a.detail == nil {
		t.Fatalf("没打开详情，错误是 %q", a.detailErr)
	}
	tt.Frame()

	// 详情接口说能下音频和文稿，那面板上就只能有这两个。
	if !tt.HasText("MP3 音频") {
		t.Errorf("面板上没有音频格式: %q", tt.Texts())
	}
	if !tt.HasText("Markdown 文稿") {
		t.Errorf("面板上没有文稿格式: %q", tt.Texts())
	}
	if tt.HasText("MP4 视频") {
		t.Errorf("接口说没有视频，面板上却有: %q", tt.Texts())
	}
	// 文字稿要显示出来。
	if !tt.HasText("解读文稿的第一段") {
		t.Errorf("面板上没有文字稿: %q", tt.Texts())
	}
}

// TestVIPWarningBeforeDownload 不是会员的时候，下载前要提醒。
func TestVIPWarningBeforeDownload(t *testing.T) {
	a, f := newFakeApp(t)
	f.details["book:1"].NeedsVIP = true
	f.details["book:1"].VIPHint = "这个内容要会员才能拿到全部资源，不是会员的话接口不会返回资源链接。"
	tt := ui.NewTester(a.view, 1180, 760)

	// 打开详情，再打开下载弹窗。
	if err := tt.Click("被讨厌的勇气"); err != nil {
		t.Fatalf("点不到书名: %v", err)
	}
	for i := 0; i < 50 && a.detail == nil; i++ {
		tt.Frame()
	}
	if a.detail == nil {
		t.Fatalf("没打开详情，错误是 %q", a.detailErr)
	}
	a.downloadOpen = true
	a.downloadTarget = "book:1"
	a.downloadTitle = "被讨厌的勇气"
	tt.Frame()

	if !tt.HasText("不是会员") {
		t.Errorf("下载弹窗里没有会员提醒: %q", tt.Texts())
	}

	// 会员就不该提醒。
	a.detail = &platform.Detail{Item: platform.Item{ID: "book:1", Title: "被讨厌的勇气"}}
	a.platforms[0] = vipPlatform{fakePlatform: f}
	tt.Frame()
	if tt.HasText("不是会员") {
		t.Errorf("会员还在提醒: %q", tt.Texts())
	}
}

// vipPlatform 是会员版的假平台。
type vipPlatform struct {
	*fakePlatform
}

func (v vipPlatform) User() platform.User { return platform.User{Name: "会员", VIP: true} }
