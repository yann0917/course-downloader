package app

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/platform"
)

var clockRe = regexp.MustCompile(`^\d{1,2}:\d\d(:\d\d)? / \d{1,2}:\d\d(:\d\d)?$`)

// TestScrubDrag 放起来之后进度滑块要能拖着走：按住的那几帧值不被
// 播放位置盖掉，松手后真的跳到拖到的位置。
func TestScrubDrag(t *testing.T) {
	srv := mp3Server(t)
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

	// 进度滑块在时钟文字左边。
	var clock ui.Rect
	found := false
	for _, s := range tt.Texts() {
		if clockRe.MatchString(strings.TrimSpace(s)) {
			clock, found = tt.Find(s)
			break
		}
	}
	if !found {
		t.Fatalf("找不到时钟文字: %q", tt.Texts())
	}
	x0 := clock.X - 60
	y := clock.Y + clock.H/2

	// 按住不动：按上的那一帧就要算「在拖」，不然播放位置会把值盖掉。
	tt.Press(x0, y)
	tt.Frame()
	if !a.scrubHeld {
		t.Errorf("按住滑块的这一帧 scrubHeld 是假的，播放位置会把值抢回去")
	}
	atPress := a.scrub
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if a.scrub != atPress {
		t.Errorf("按住不动，值自己动了: %v -> %v", atPress, a.scrub)
	}

	// 往左拖：值跟着手走。
	tt.Move(x0-120, y)
	tt.Advance(30 * time.Millisecond)
	tt.Frame()
	after := a.scrub
	if after == atPress {
		t.Errorf("拖了滑块，值没动: %v", after)
	}
	tt.Release(x0-120, y)
	tt.Frame()

	// 松手后播放位置要真的落在拖到的地方（±3 秒，放音还在走）。
	want := time.Duration(float64(a.player.Duration()) * after)
	got := a.player.Position()
	if d := (want - got); d < -3*time.Second || d > 3*time.Second {
		t.Errorf("拖到 %.0f%%，播放位置在 %v，应该在 %v 附近", after*100, got, want)
	}
}
