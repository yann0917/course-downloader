package app

import (
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/platform"
)

// TestSoakPlayerBarSurvivesClicks 播放中把界面上能点的地方乱点一遍，
// 播放条只要还有当前这条就不能消失。这是浸泡测试：跑很多步，
// 每步之后都检查播放条还在窗口内。
func TestSoakPlayerBarSurvivesClicks(t *testing.T) {
	srv := httptest.NewServer(http.FileServer(http.Dir("testdata")))
	defer srv.Close()
	a, f := newFakeApp(t)
	f.details["course:2"].Chapters = []platform.Chapter{
		{ID: "1", Title: "第一节", Seq: "01", AudioURL: srv.URL + "/player-short1.mp3"},
		{ID: "2", Title: "第二节", Seq: "02", AudioURL: srv.URL + "/player-long1.mp3"},
	}
	f.details["book:1"].AudioURL = srv.URL + "/player-long2.mp3"
	a.setVolume(0)
	tt := ui.NewTester(a.view, 1180, 760)

	// 点开详情，开始放。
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

	// 能点的目标：侧边栏、条目、播放条控件混在一起乱点。
	targets := []string{
		"樊登讲书",       // 侧边栏分类
		"樊登读书",       // 侧边栏平台
		"高效阅读必修课",    // 条目卡片
		"被讨厌的勇气",     // 另一张卡片
		"播放/暂停 第一节",  // 播放条
		"上一条", "下一条", // 播放条
		"-15秒", "+15秒", // 播放条
		"静音",       // 播放条
		"1x",       // 倍速菜单（点开）
		"网格", "列表", // 视图切换
		"最新", // 排序
	}

	rng := rand.New(rand.NewSource(42))
	for step := 0; step < 400; step++ {
		tgt := targets[rng.Intn(len(targets))]
		// 点不到就算了，有的目标在当前页面不存在。
		_ = tt.Click(tgt)
		settleMotion(tt)
		// 偶尔多泵几帧，让异步回调都跑一遍。
		if step%7 == 0 {
			for i := 0; i < 3; i++ {
				tt.Frame()
			}
		}
		// 只要有当前这条，播放条就必须在窗口里。
		if a.player.Current().Key == "" {
			t.Fatalf("第 %d 步点了 %q，播放器被清空了", step, tgt)
		}
		rect, ok := findBarRect(tt)
		if !ok {
			t.Fatalf("第 %d 步点了 %q，播放条不见了: %q", step, tgt, tt.Texts())
		}
		if rect.Y+rect.H > 760 || rect.X+rect.W > 1180 {
			t.Fatalf("第 %d 步点了 %q，播放条跑出窗口: %+v", step, tgt, rect)
		}
	}
}

// findBarRect 找播放/暂停按钮的位置。
func findBarRect(tt *ui.Tester) (ui.Rect, bool) {
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "播放/暂停") {
			return tt.Find(s)
		}
	}
	return ui.Rect{}, false
}
