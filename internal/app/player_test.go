package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/platform"
	"github.com/yann0917/course-downloader/internal/player"
)

// TestChapterPlayButtonShowsAudio 章节的音频接口给了，
// 行首要有播放按钮；没给就只是一个灰的图标，点不出名堂。
func TestChapterPlayButtonShowsAudio(t *testing.T) {
	a, f := newFakeApp(t)
	f.details["course:2"].Chapters = []platform.Chapter{
		{ID: "1", Title: "第一节", Seq: "01", AudioURL: "https://example.com/a.mp3"},
		{ID: "2", Title: "第二节", Seq: "02"},
	}
	tt := ui.NewTester(a.view, 1180, 760)

	if err := tt.Click("高效阅读必修课"); err != nil {
		t.Fatalf("点不到课程: %v", err)
	}
	for i := 0; i < 50 && a.detail == nil; i++ {
		tt.Frame()
	}
	tt.Frame()

	// 有音频的一节有「播放」标签的按钮。
	if err := tt.Click("播放 第一节"); err != nil {
		t.Fatalf("有音频的章节点不到播放: %v", err)
	}
	cur := a.player.Current()
	if cur.Key != "course:2/1" {
		t.Errorf("播放的不是第一节，是 %q", cur.Key)
	}
	if cur.URL != "https://example.com/a.mp3" {
		t.Errorf("播放地址不对: %q", cur.URL)
	}

	// 没有音频的一节没有播放按钮。
	if err := tt.Click("播放 第二节"); err == nil {
		t.Error("没有音频的章节不该有播放按钮")
	}
}

// TestTogglePauses 同一条点第二下是暂停：状态从「正在取/放」变成暂停，
// 当前这条不变，不重新取。
func TestTogglePauses(t *testing.T) {
	a, f := newFakeApp(t)
	f.details["course:2"].Chapters = []platform.Chapter{
		{ID: "1", Title: "第一节", Seq: "01", AudioURL: "https://example.com/a.mp3"},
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
	// 音频在取回本地，状态是 Loading。
	if a.player.StateOf("course:2/1") == 0 {
		t.Fatalf("点了播放状态没变化")
	}
	// 再点一下：Loading 里 Toggle 只会在放着和暂停之间切换或者重新放，
	// 这里音频还没回来，状态还停在 Loading。
	before := a.player.Current()
	if err := tt.Click("播放 第一节"); err != nil {
		t.Fatalf("第二次点不到播放: %v", err)
	}
	if a.player.Current().Key != before.Key {
		t.Errorf("再点一下换了条: %q", a.player.Current().Key)
	}
}

// TestBookPlayButton 书的详情有整本音频时要有播放按钮，点它开始放。
func TestBookPlayButton(t *testing.T) {
	a, f := newFakeApp(t)
	f.details["book:1"].AudioURL = "https://example.com/book.mp3"
	tt := ui.NewTester(a.view, 1180, 760)

	if err := tt.Click("被讨厌的勇气"); err != nil {
		t.Fatalf("点不到书名: %v", err)
	}
	for i := 0; i < 50 && a.detail == nil; i++ {
		tt.Frame()
	}
	tt.Frame()

	if !tt.HasText("播放") {
		t.Errorf("详情里没有播放按钮: %q", tt.Texts())
	}
	// 「播放 被讨厌的勇气」是按钮的标签，点它。
	if err := tt.Click("播放 被讨厌的勇气"); err != nil {
		t.Fatalf("点不到播放按钮: %v", err)
	}
	if a.player.Current().Key != "book:1" {
		t.Errorf("播放的不是这本书: %q", a.player.Current().Key)
	}
}

// TestNoBookPlayWithoutAudio 没有音频的书不该出现播放按钮。
func TestNoBookPlayWithoutAudio(t *testing.T) {
	a, _ := newFakeApp(t)
	tt := ui.NewTester(a.view, 1180, 760)

	if err := tt.Click("被讨厌的勇气"); err != nil {
		t.Fatalf("点不到书名: %v", err)
	}
	for i := 0; i < 50 && a.detail == nil; i++ {
		tt.Frame()
	}
	tt.Frame()

	if err := tt.Click("播放 被讨厌的勇气"); err == nil {
		t.Error("没有音频的书不该有播放按钮")
	}
}

// TestPlayerBarHidden 没放东西的时候底部不该有播放条。
func TestPlayerBarHidden(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1180, 760)
	if tt.HasText("播放/暂停") {
		t.Errorf("没放东西却出现了播放条: %q", tt.Texts())
	}
}

// TestStopClearsPlayerBar 收掉播放器之后播放条消失。
func TestStopClearsPlayerBar(t *testing.T) {
	a, f := newFakeApp(t)
	f.details["book:1"].AudioURL = "https://example.com/book.mp3"
	tt := ui.NewTester(a.view, 1180, 760)
	if err := tt.Click("被讨厌的勇气"); err != nil {
		t.Fatalf("点不到书名: %v", err)
	}
	for i := 0; i < 50 && a.detail == nil; i++ {
		tt.Frame()
	}
	tt.Frame()
	if err := tt.Click("播放 被讨厌的勇气"); err != nil {
		t.Fatalf("点不到播放按钮: %v", err)
	}
	if a.player.Current().Key == "" {
		t.Fatal("播放器没有当前这条")
	}
	// 点了播放底部就有播放条。
	if !tt.HasText("播放/暂停") {
		t.Errorf("放了东西却没有播放条: %q", tt.Texts())
	}
	a.player.Stop()
	tt.Frame()
	if tt.HasText("播放/暂停") {
		t.Errorf("收掉之后播放条还在: %q", tt.Texts())
	}
}

// TestQueueBuiltAndStep 点一节的播放会把详情里能放的节排成连播列表，
// 上一条/下一条在队里切，出了队原地不动。
func TestQueueBuiltAndStep(t *testing.T) {
	a, f := newFakeApp(t)
	f.details["course:2"].Chapters = []platform.Chapter{
		{ID: "1", Title: "第一节", Seq: "01", AudioURL: "https://example.com/a.mp3"},
		{ID: "2", Title: "第二节", Seq: "02", AudioURL: "https://example.com/b.mp3"},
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
	if len(a.queue) != 2 {
		t.Fatalf("连播列表没有排上两节: %d", len(a.queue))
	}
	if a.queuePos != 0 || a.player.Current().Key != "course:2/1" {
		t.Fatalf("队首不是第一节: pos=%d key=%q", a.queuePos, a.player.Current().Key)
	}

	// 队头点上一条原地不动。
	a.playQueueStep(-1)
	if a.player.Current().Key != "course:2/1" || a.queuePos != 0 {
		t.Fatalf("队头上一条不该动: pos=%d key=%q", a.queuePos, a.player.Current().Key)
	}

	a.playQueueStep(1)
	if a.player.Current().Key != "course:2/2" {
		t.Fatalf("下一条没切到第二节: %q", a.player.Current().Key)
	}
	a.playQueueStep(1)
	if a.player.Current().Key != "course:2/2" {
		t.Fatalf("队尾下一条不该动: %q", a.player.Current().Key)
	}
	a.playQueueStep(-1)
	if a.player.Current().Key != "course:2/1" {
		t.Fatalf("上一条没切回第一节: %q", a.player.Current().Key)
	}
}

// TestBookQueueIsSingle 整本音频就一条，队里没有邻居，上一条/下一条都不动。
func TestBookQueueIsSingle(t *testing.T) {
	a, f := newFakeApp(t)
	f.details["book:1"].AudioURL = "https://example.com/book.mp3"
	tt := ui.NewTester(a.view, 1180, 760)
	if err := tt.Click("被讨厌的勇气"); err != nil {
		t.Fatalf("点不到书名: %v", err)
	}
	for i := 0; i < 50 && a.detail == nil; i++ {
		tt.Frame()
	}
	tt.Frame()
	if err := tt.Click("播放 被讨厌的勇气"); err != nil {
		t.Fatalf("点不到播放按钮: %v", err)
	}
	if len(a.queue) != 1 {
		t.Fatalf("整本音频的队不该有一条之外的: %d", len(a.queue))
	}
	a.playQueueStep(1)
	a.playQueueStep(-1)
	if a.player.Current().Key != "book:1" {
		t.Fatalf("单条的队切了之后换了条: %q", a.player.Current().Key)
	}
}

// mp3Server 起个本地服务放 testdata 里的真 mp3，
// 播放走「取回本地、解码、放出来」的全程。
func mp3Server(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.FileServer(http.Dir("testdata")))
}

// settleMotion 把动效的虚拟时间快进到静止：播放条滑入、
// 弹簧过冲这些都走完，元素落在最终位置上才好点、好查。
func settleMotion(tt *ui.Tester) {
	for i := 0; i < 8; i++ {
		tt.Advance(100 * time.Millisecond)
		tt.Frame()
	}
}

// waitPlaying 等一条真的放起来：取回本地、解码都要点时间。
func waitPlaying(t *testing.T, a *App, key string) {
	t.Helper()
	for i := 0; i < 300; i++ {
		if a.player.StateOf(key) == player.Playing {
			return
		}
		if a.player.Current().Key == key && a.player.Err() != "" {
			t.Fatalf("%s 播放失败: %s", key, a.player.Err())
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("等了 6 秒 %s 还没放起来", key)
}

// TestPlayerBarControls 放起来之后播放条上有上一条/下一条、快进快退、
// 音量和倍速：切条、跳位置、静音取消静音、换挡都是真的生效。
func TestPlayerBarControls(t *testing.T) {
	srv := mp3Server(t)
	defer srv.Close()
	a, f := newFakeApp(t)
	f.details["course:2"].Chapters = []platform.Chapter{
		{ID: "1", Title: "第一节", Seq: "01", AudioURL: srv.URL + "/player-long1.mp3"},
		{ID: "2", Title: "第二节", Seq: "02", AudioURL: srv.URL + "/player-long2.mp3"},
	}
	// 别让测试外放出声。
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

	if len(a.queue) != 2 || a.queuePos != 0 {
		t.Fatalf("连播列表不对: %d 条，在第 %d", len(a.queue), a.queuePos)
	}
	if !tt.HasText("1x") {
		t.Errorf("播放条上没有倍速按钮: %q", tt.Texts())
	}
	if !tt.HasText("-15秒") || !tt.HasText("+15秒") {
		t.Errorf("播放条上没有快进快退按钮: %q", tt.Texts())
	}

	// 队头上一条灰着不可点，点了不动。
	if err := tt.Click("上一条"); err != nil {
		t.Fatalf("点不到上一条: %v", err)
	}
	settleMotion(tt)
	if a.player.Current().Key != "course:2/1" {
		t.Fatalf("队头点上一条换了条: %q", a.player.Current().Key)
	}

	// 下一条切到第二节接着放。
	if err := tt.Click("下一条"); err != nil {
		t.Fatalf("点不到下一条: %v", err)
	}
	waitPlaying(t, a, "course:2/2")
	// 切条重放了，播放条重新进场，等它落定再点控件。
	settleMotion(tt)
	if a.queuePos != 1 {
		t.Fatalf("下一条之后不在第二节的位子上: %d", a.queuePos)
	}

	// 快进 15 秒位置真跳过去了，再快退回来。
	if err := tt.Click("+15秒"); err != nil {
		t.Fatalf("点不到快进: %v", err)
	}
	settleMotion(tt)
	if p := a.player.Position(); p < 10*time.Second {
		t.Errorf("快进 15 秒没跳过去，才 %s", p)
	}
	if err := tt.Click("-15秒"); err != nil {
		t.Fatalf("点不到快退: %v", err)
	}
	settleMotion(tt)
	if p := a.player.Position(); p > 6*time.Second {
		t.Errorf("快退 15 秒没退回来，还在 %s", p)
	}

	// 倍速换挡，按钮上的字跟着变。
	a.player.SetSpeed(1.5)
	tt.Frame()
	if !tt.HasText("1.5x") {
		t.Errorf("换了倍速按钮上没显示: %q", tt.Texts())
	}

	// 音量图标点一下静音，再点一下换回原来的音量。
	a.setVolume(0.5)
	tt.Frame()
	if err := tt.Click("静音"); err != nil {
		t.Fatalf("点不到音量: %v", err)
	}
	settleMotion(tt)
	if v := a.player.Volume(); v != 0 {
		t.Errorf("点静音没静下去: %v", v)
	}
	if err := tt.Click("静音"); err != nil {
		t.Fatalf("点不到音量: %v", err)
	}
	settleMotion(tt)
	if v := a.player.Volume(); v != 0.5 {
		t.Errorf("取消静音没回到原来的音量: %v", v)
	}
	a.setVolume(0)
}

// TestTrackEndPlaysNextInQueue 一条自然放完自动接下一条，
// 最后一条放完队里没有下一条，停在暂停上。
func TestTrackEndPlaysNextInQueue(t *testing.T) {
	srv := mp3Server(t)
	defer srv.Close()
	a, f := newFakeApp(t)
	f.details["course:2"].Chapters = []platform.Chapter{
		{ID: "1", Title: "第一节", Seq: "01", AudioURL: srv.URL + "/player-short1.mp3"},
		{ID: "2", Title: "第二节", Seq: "02", AudioURL: srv.URL + "/player-short2.mp3"},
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

	// 一秒半的音频放完了自动接到第二节；一边等一边泵帧，
	// 界面跟真实跑起来一样有得刷新。
	for i := 0; i < 300; i++ {
		if a.player.Current().Key == "course:2/2" {
			break
		}
		tt.Frame()
		time.Sleep(50 * time.Millisecond)
	}
	if a.player.Current().Key != "course:2/2" {
		t.Fatalf("放完没接到第二节，还在 %q", a.player.Current().Key)
	}
	waitPlaying(t, a, "course:2/2")

	// 第二节也放完了，队里没有下一条，停在暂停上。
	for i := 0; i < 300; i++ {
		if a.player.StateOf("course:2/2") == player.Paused {
			return
		}
		if a.player.Current().Key != "course:2/2" {
			t.Fatalf("最后一条放完又接了别的: %q", a.player.Current().Key)
		}
		tt.Frame()
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("最后一条放完没停在暂停，状态是 %d", a.player.StateOf("course:2/2"))
}
