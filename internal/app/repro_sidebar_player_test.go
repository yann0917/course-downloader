package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/platform"
	"github.com/yann0917/course-downloader/internal/player"
)

// pumpFrame 泵 n 帧，帧间歇一下，让异步回调和 ticker 都有机会跑。
func pumpFrame(tt *ui.Tester, n int) {
	for i := 0; i < n; i++ {
		tt.Frame()
		time.Sleep(10 * time.Millisecond)
	}
}

// checkBar 播放条既要在树里，也要在窗口范围内。
// 先把进场的动效快进走完，播放条落在窗口里才好查。
func checkBar(t *testing.T, tt *ui.Tester, where string) {
	t.Helper()
	settleMotion(tt)
	if !tt.HasText("播放/暂停") {
		t.Fatalf("%s: 播放条没了: %q", where, tt.Texts())
	}
	// Find 按完整文本找，播放/暂停按钮的标签带着歌名，先找出来。
	var rect ui.Rect
	ok := false
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "播放/暂停 ") {
			rect, ok = tt.Find(s)
			break
		}
	}
	if !ok {
		t.Fatalf("%s: 播放条定位不到: %q", where, tt.Texts())
	}
	if rect.Y+rect.H > 760 || rect.X+rect.W > 1180 {
		t.Fatalf("%s: 播放条跑到窗口外了: %+v", where, rect)
	}
}

// TestReproSidebarClickKeepsPlayer 播放中点侧边栏的分类，播放条不该消失。
func TestReproSidebarClickKeepsPlayer(t *testing.T) {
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
	tt.Frame()
	checkBar(t, tt, "还没点分类")

	// 点侧边栏的分类。
	if err := tt.Click("樊登讲书"); err != nil {
		t.Fatalf("点不到分类: %v", err)
	}
	pumpFrame(tt, 50)
	if a.player.Current().Key != "course:2/1" {
		t.Fatalf("点分类把播放器清了: %q", a.player.Current().Key)
	}
	checkBar(t, tt, "点分类之后")

	// 暂停之后再点平台，播放条也该在。
	a.player.Toggle(a.player.Current())
	pumpFrame(tt, 5)
	if a.player.StateOf("course:2/1") != player.Paused {
		t.Fatalf("没暂停住: %d", a.player.StateOf("course:2/1"))
	}
	if err := tt.Click("樊登读书"); err != nil {
		t.Fatalf("点不到平台: %v", err)
	}
	pumpFrame(tt, 50)
	checkBar(t, tt, "暂停中点平台")
}

// TestReproLoadingThenCategory 取音频的路上（Loading）点分类，播放条也该在。
func TestReproLoadingThenCategory(t *testing.T) {
	// 一个永不响应的服务器，让音频一直停在 Loading。
	hang := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(30 * time.Second):
		}
	}))
	// 先掐断连接，Close 才不会被还挂着的下载堵住（defer 后注册的先跑）。
	defer hang.Close()
	defer hang.CloseClientConnections()
	a, f := newFakeApp(t)
	f.details["course:2"].Chapters = []platform.Chapter{
		{ID: "1", Title: "第一节", Seq: "01", AudioURL: hang.URL + "/slow.mp3"},
	}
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
	pumpFrame(tt, 10)
	if a.player.StateOf("course:2/1") != player.Loading {
		t.Fatalf("没进 Loading: %d", a.player.StateOf("course:2/1"))
	}
	checkBar(t, tt, "Loading 中")

	if err := tt.Click("樊登讲书"); err != nil {
		t.Fatalf("点不到分类: %v", err)
	}
	pumpFrame(tt, 50)
	checkBar(t, tt, "Loading 中点分类")
}
