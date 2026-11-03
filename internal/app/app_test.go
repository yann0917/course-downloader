package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/config"
	"github.com/yann0917/course-downloader/internal/platform"
)

// newTestApp 造一个把配置放在临时目录里的应用，两个平台都没登录。
func newTestApp(t *testing.T) *App {
	t.Helper()
	dir := t.TempDir()
	// 先放一份空的配置，免得用上内置默认配置里的令牌。
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("aeskey: \"\"\n"), 0o600); err != nil {
		t.Fatalf("写配置失败: %v", err)
	}
	config.SetDir(dir)
	if err := config.Load(); err != nil {
		t.Fatalf("读取配置失败: %v", err)
	}
	return New()
}

// TestViewShowsPlatforms 界面上能看到两个平台。
func TestViewShowsPlatforms(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1180, 760)
	texts := tt.Texts()
	for _, want := range []string{"樊登读书", "看理想", "下载任务", "设置"} {
		if !tt.HasText(want) {
			t.Errorf("界面上没有 %q，文字是 %q", want, texts)
		}
	}
}

// TestSwitchPlatform 点另一个平台，侧边栏的分类会跟着换。
func TestSwitchPlatform(t *testing.T) {
	a := newTestApp(t)
	st := a.state()
	st.cats = []platform.Category{{ID: "1", Name: "樊登讲书"}, {ID: "4", Name: "课程"}}

	tt := ui.NewTester(a.view, 1180, 760)
	if !tt.HasText("樊登讲书") {
		t.Errorf("分类没有显示: %q", tt.Texts())
	}
	if err := tt.Click("看理想"); err != nil {
		t.Fatalf("点不到看理想: %v", err)
	}
	if a.platform().ID() != platform.Vistopia {
		t.Errorf("平台没有切换，当前是 %s", a.platform().ID())
	}
	if a.states[platform.Vistopia] == nil {
		t.Fatal("看理想没有自己的浏览状态")
	}
}

// TestLoginModal 点登录会弹出登录框。
func TestLoginModal(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1180, 760)
	if err := tt.Click("登录"); err != nil {
		t.Fatalf("点不到登录: %v", err)
	}
	if !a.loginOpen {
		t.Fatal("登录框没有打开")
	}
	if !tt.HasText("验证码登录") || !tt.HasText("密码登录") {
		t.Errorf("登录框里没有两种登录方式: %q", tt.Texts())
	}
	if !tt.HasText("获取验证码") {
		t.Errorf("登录框里没有获取验证码: %q", tt.Texts())
	}
}

// TestDownloadsView 下载任务页能打开。
func TestDownloadsView(t *testing.T) {
	a := newTestApp(t)
	a.section = sectionDownloads
	a.sideSel = "nav:" + sectionDownloads
	tt := ui.NewTester(a.view, 1180, 760)
	if !tt.HasText("下载任务") {
		t.Errorf("下载任务页没有打开: %q", tt.Texts())
	}
	if !tt.HasText("还没有下载任务") {
		t.Errorf("空列表没有提示: %q", tt.Texts())
	}
}

// TestSettingsView 设置页能打开。
func TestSettingsView(t *testing.T) {
	a := newTestApp(t)
	a.section = sectionSettings
	a.sideSel = "nav:" + sectionSettings
	tt := ui.NewTester(a.view, 1180, 760)
	if !tt.HasText("下载目录") {
		t.Errorf("设置页没有打开: %q", tt.Texts())
	}
	if !tt.HasText("AES 密钥") {
		t.Errorf("设置页里没有 AES 密钥: %q", tt.Texts())
	}
}

// TestSearchFilters 搜索会过滤列表。
func TestSearchFilters(t *testing.T) {
	a := newTestApp(t)
	st := a.state()
	st.items = []platform.Item{
		{ID: "1", Title: "书名甲", Author: "作者甲"},
		{ID: "2", Title: "书名乙", Author: "作者乙"},
	}
	if got := len(a.filteredItems()); got != 2 {
		t.Fatalf("没有搜索时应该是 2 条，实际 %d 条", got)
	}
	st.query = "甲"
	if got := len(a.filteredItems()); got != 1 {
		t.Fatalf("搜索之后应该是 1 条，实际 %d 条", got)
	}
}

// TestChapterGroups 详情里的章节按分组排。
func TestChapterGroups(t *testing.T) {
	a := newTestApp(t)
	d := &platform.Detail{
		Item: platform.Item{ID: "x", Title: "课程"},
		Groups: []platform.ChapterGroup{
			{ID: "第一辑", Title: "第一辑"},
			{ID: "第二辑", Title: "第二辑"},
		},
		Chapters: []platform.Chapter{
			{ID: "1", Title: "第一节", GroupID: "第一辑"},
			{ID: "2", Title: "第二节", GroupID: "第二辑"},
		},
	}
	a.detail = d
	a.detailID = "x"
	tt := ui.NewTester(a.view, 1180, 760)
	for _, want := range []string{"课程", "第一辑", "第二节"} {
		if !tt.HasText(want) {
			t.Errorf("详情里没有 %q，文字是 %q", want, tt.Texts())
		}
	}
}
