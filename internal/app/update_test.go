package app

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// fakeRelease 是一个假的更新包：记下装了几次，装的时候报一次进度。
// 装成了就关掉 done，测试等着它。
type fakeRelease struct {
	err      error
	installs atomic.Int32
	done     chan struct{}
}

func newFakeRelease() *fakeRelease {
	return &fakeRelease{done: make(chan struct{})}
}

func (f *fakeRelease) Install(ctx context.Context, progress func(downloaded, total int64)) error {
	f.installs.Add(1)
	progress(5, 10)
	if f.err != nil {
		return f.err
	}
	progress(10, 10)
	close(f.done)
	return nil
}

// stubUpdates 把更新用到的外部调用换成假的：查到的永远是 info，
// 重启只是记个数。返回查了几次、重启了几次。
func stubUpdates(t *testing.T, info *updateInfo, checkErr error) (checks, relaunches *atomic.Int32) {
	t.Helper()
	checks, relaunches = &atomic.Int32{}, &atomic.Int32{}
	oldEnabled, oldCheck, oldRelaunch := updateEnabled, updateCheck, relaunchApp
	t.Cleanup(func() {
		updateEnabled, updateCheck, relaunchApp = oldEnabled, oldCheck, oldRelaunch
	})
	updateEnabled = func() bool { return true }
	updateCheck = func(context.Context) (*updateInfo, error) {
		checks.Add(1)
		return info, checkErr
	}
	relaunchApp = func() { relaunches.Add(1) }
	return checks, relaunches
}

// waitUntil 等到条件成立，最多等两秒。中间不画界面：
// 后台线程这会儿可能正在改状态。
func waitUntil(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("等得太久了")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestUpdatePromptAndInstall 查到新版本就弹出来问，点「立即更新」
// 下载安装完应用自己重启。
func TestUpdatePromptAndInstall(t *testing.T) {
	rel := newFakeRelease()
	_, relaunches := stubUpdates(t, &updateInfo{
		version: "1.2.0",
		notes:   "- 加了更新提示\n- 修了进度滑块",
		release: rel,
	}, nil)
	a := newTestApp(t)
	a.checkForUpdates()

	tt := ui.NewTester(a.view, 1180, 760)
	if !tt.HasText("发现新版本 1.2.0") {
		t.Fatalf("没有弹更新提示，文字是 %q", tt.Texts())
	}
	if !tt.HasText("修了进度滑块") {
		t.Errorf("没有显示更新说明: %q", tt.Texts())
	}
	if err := tt.Click("立即更新"); err != nil {
		t.Fatalf("点不到立即更新: %v", err)
	}
	// 装的过程里弹窗还在，而且关不掉。
	if tt.HasText("稍后再说") {
		t.Errorf("下载安装的时候还能选稍后再说: %q", tt.Texts())
	}
	if !tt.HasText("正在") {
		t.Errorf("没有显示进度: %q", tt.Texts())
	}
	waitUntil(t, func() bool { return relaunches.Load() == 1 })
	if got := rel.installs.Load(); got != 1 {
		t.Errorf("装了 %d 次，应该是 1 次", got)
	}
}

// TestUpdateLater 点「稍后再说」就关掉，这次运行里不再弹。
func TestUpdateLater(t *testing.T) {
	rel := newFakeRelease()
	_, relaunches := stubUpdates(t, &updateInfo{version: "1.2.0", release: rel}, nil)
	a := newTestApp(t)
	a.checkForUpdates()

	tt := ui.NewTester(a.view, 1180, 760)
	// 没有更新说明的时候说清楚更新会怎么做。
	if !tt.HasText("装好后应用自己重启") {
		t.Errorf("没有更新说明时没有说明会自动重启: %q", tt.Texts())
	}
	if err := tt.Click("稍后再说"); err != nil {
		t.Fatalf("点不到稍后再说: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if tt.HasText("发现新版本") {
		t.Errorf("选了稍后再说还弹着: %q", tt.Texts())
	}
	if rel.installs.Load() != 0 || relaunches.Load() != 0 {
		t.Errorf("没让更新却装了 %d 次、重启了 %d 次", rel.installs.Load(), relaunches.Load())
	}
}

// TestUpdateFailure 安装出错时留在弹窗里说原因，重试成功了才重启。
func TestUpdateFailure(t *testing.T) {
	rel := newFakeRelease()
	rel.err = errors.New("应用所在的目录没有写入权限")
	_, relaunches := stubUpdates(t, &updateInfo{version: "1.2.0", release: rel}, nil)
	a := newTestApp(t)
	a.checkForUpdates()

	tt := ui.NewTester(a.view, 1180, 760)
	if err := tt.Click("立即更新"); err != nil {
		t.Fatalf("点不到立即更新: %v", err)
	}
	waitUntil(t, func() bool {
		tt.Frame()
		return tt.HasText("更新失败：应用所在的目录没有写入权限")
	})
	if got := relaunches.Load(); got != 0 {
		t.Fatalf("安装失败了还重启了 %d 次", got)
	}
	// 出错之后又能关了，也能重试。
	if !tt.HasText("稍后再说") {
		t.Errorf("出错之后没有稍后再说: %q", tt.Texts())
	}
	rel.err = nil
	if err := tt.Click("重试"); err != nil {
		t.Fatalf("点不到重试: %v", err)
	}
	waitUntil(t, func() bool { return relaunches.Load() == 1 })
	if got := rel.installs.Load(); got != 2 {
		t.Errorf("装了 %d 次，重试后应该是 2 次", got)
	}
}

// TestUpdateWaitsForOtherModals 登录弹窗开着的时候先不弹，等它关了再弹。
func TestUpdateWaitsForOtherModals(t *testing.T) {
	stubUpdates(t, &updateInfo{version: "1.2.0", release: newFakeRelease()}, nil)
	a := newTestApp(t)
	a.loginOpen = true
	a.checkForUpdates()

	tt := ui.NewTester(a.view, 1180, 760)
	if tt.HasText("发现新版本") {
		t.Fatalf("登录弹窗开着就弹了更新提示: %q", tt.Texts())
	}
	a.loginOpen = false
	tt.Frame()
	if !tt.HasText("发现新版本 1.2.0") {
		t.Errorf("登录弹窗关了也没弹更新提示: %q", tt.Texts())
	}
}

// TestNoUpdate 已经是最新、或者查失败了，都不弹。
func TestNoUpdate(t *testing.T) {
	cases := map[string]struct {
		info *updateInfo
		err  error
	}{
		"已经是最新": {info: nil, err: nil},
		"没连上网":  {info: nil, err: errors.New("timeout")},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			stubUpdates(t, tc.info, tc.err)
			a := newTestApp(t)
			a.checkForUpdates()
			tt := ui.NewTester(a.view, 1180, 760)
			if tt.HasText("发现新版本") {
				t.Errorf("不该弹更新提示: %q", tt.Texts())
			}
		})
	}
}

// TestUpdateSchedule 启动后过一会儿去查，自己更新不了的程序不查。
func TestUpdateSchedule(t *testing.T) {
	old := updateCheckDelay
	updateCheckDelay = 0
	t.Cleanup(func() { updateCheckDelay = old })

	checks, _ := stubUpdates(t, nil, nil)
	a := newTestApp(t)
	a.scheduleUpdateCheck()
	waitUntil(t, func() bool { return checks.Load() == 1 })

	// 开发时跑的和包管理器装的不查。
	updateEnabled = func() bool { return false }
	a2 := newTestApp(t)
	a2.scheduleUpdateCheck()
	time.Sleep(20 * time.Millisecond)
	if got := checks.Load(); got != 1 {
		t.Errorf("自己更新不了的程序也去查了，一共查了 %d 次", got)
	}
}
