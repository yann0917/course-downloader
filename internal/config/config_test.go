package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newTestConfig 把配置放到临时目录里。
func newTestConfig(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	SetDir(dir)
	if err := Load(); err != nil {
		t.Fatalf("读取配置失败: %v", err)
	}
	return dir
}

// TestLoadCreatesConfig 第一次运行要写出一份配置。
func TestLoadCreatesConfig(t *testing.T) {
	dir := newTestConfig(t)
	data, err := os.ReadFile(filepath.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatalf("配置文件没有写出来: %v", err)
	}
	if !strings.Contains(string(data), "aeskey") {
		t.Errorf("配置文件内容不对:\n%s", data)
	}
}

// TestResolveOutputDir 下载目录要支持 ~/ 和相对路径。
func TestResolveOutputDir(t *testing.T) {
	newTestConfig(t)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("拿不到家目录")
	}
	if got := ResolveOutputDir("~/Downloads"); got != filepath.Join(home, "Downloads") {
		t.Errorf("ResolveOutputDir(~/Downloads) = %q", got)
	}
	if got := ResolveOutputDir("/tmp/绝对路径"); got != "/tmp/绝对路径" {
		t.Errorf("ResolveOutputDir(/tmp/绝对路径) = %q", got)
	}
	if got := ResolveOutputDir("相对"); !filepath.IsAbs(got) {
		t.Errorf("相对路径应该变成绝对路径，实际 %q", got)
	}
}

// TestTokenSavedToFile 令牌保存在配置文件里，读回来还是它。
// 不走系统钥匙串：开发时每重编一次签名就变一次，每次都要授权，太烦。
func TestTokenSavedToFile(t *testing.T) {
	dir := newTestConfig(t)
	if err := SetToken(FS, "token-from-file"); err != nil {
		t.Fatalf("保存令牌失败: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatalf("读配置失败: %v", err)
	}
	if !strings.Contains(string(data), "token-from-file") {
		t.Errorf("令牌没有写进配置文件:\n%s", data)
	}
	if got := Token(FS); got != "token-from-file" {
		t.Errorf("Token(FS) = %q，不是 %q", got, "token-from-file")
	}
	// 退出登录：文件里的令牌也要清掉。
	if err := SetToken(FS, ""); err != nil {
		t.Fatalf("清除令牌失败: %v", err)
	}
	data, err = os.ReadFile(filepath.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatalf("读配置失败: %v", err)
	}
	if strings.Contains(string(data), "token-from-file") {
		t.Errorf("退出登录后令牌还在配置文件里:\n%s", data)
	}
	if got := Token(FS); got != "" {
		t.Errorf("退出登录后 Token(FS) = %q，不是空", got)
	}
}

// TestSetOutputDir 设置要真的写到文件里。
func TestSetOutputDir(t *testing.T) {
	dir := newTestConfig(t)
	if err := SetOutputDir("/tmp/某个目录"); err != nil {
		t.Fatalf("保存失败: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatalf("读配置失败: %v", err)
	}
	if !strings.Contains(string(data), "某个目录") {
		t.Errorf("配置里没有保存目录:\n%s", data)
	}
	if got := OutputPath(); got != "/tmp/某个目录" {
		t.Errorf("OutputPath() = %q", got)
	}
}

// TestDefaultOutputDir 默认目录在系统的「下载」文件夹下面，不在应用目录里。
func TestDefaultOutputDir(t *testing.T) {
	newTestConfig(t)
	got := DefaultOutputDir()
	if !strings.HasSuffix(got, filepath.Join("Downloads", "课程下载器")) {
		t.Errorf("DefaultOutputDir() = %q，不在下载文件夹里", got)
	}
	if strings.Contains(got, "Application Support") {
		t.Errorf("DefaultOutputDir() = %q，下载的东西不该放在应用配置目录里", got)
	}
	if p := OutputPath(); p != got {
		t.Errorf("OutputPath() = %q，不是 %q", p, got)
	}
}

// TestOutputDirOverride 用户自己指定了目录就用他的。
func TestOutputDirOverride(t *testing.T) {
	newTestConfig(t)
	if err := SetOutputDir("/tmp/课程下载器"); err != nil {
		t.Fatal(err)
	}
	if got := OutputPath(); got != "/tmp/课程下载器" {
		t.Errorf("OutputPath() = %q", got)
	}
}

// TestConfigNotInAppDir 配置文件不能在应用自己的目录里。
//
// 打包出来是 .app，装到 /Applications 之后那个目录是只读的，
// 而且 macOS 会重签名它。配置只能放在用户数据目录。
func TestConfigNotInAppDir(t *testing.T) {
	// 看默认的目录，不是测试里改过的那个。
	defaultFile := filepath.Join(DefaultDir(), "config.yaml")

	// 配置文件和配置目录都不在可执行文件所在的目录里。
	exe, err := os.Executable()
	if err != nil {
		t.Skip("拿不到可执行文件路径")
	}
	exeDir, err := filepath.EvalSymlinks(filepath.Dir(exe))
	if err != nil {
		exeDir = filepath.Dir(exe)
	}
	if strings.HasPrefix(defaultFile, exeDir) {
		t.Errorf("配置文件 %q 在应用目录 %q 里", defaultFile, exeDir)
	}
	if strings.HasPrefix(DefaultDir(), exeDir) {
		t.Errorf("配置目录 %q 在应用目录 %q 里", DefaultDir(), exeDir)
	}

	// 也不是当前工作目录。
	wd, err := os.Getwd()
	if err == nil && strings.HasPrefix(defaultFile, wd) {
		t.Errorf("配置文件 %q 在当前目录 %q 里", defaultFile, wd)
	}

	// 而是在系统的用户数据目录下面。
	base, err := os.UserConfigDir()
	if err != nil {
		t.Skip("拿不到用户配置目录")
	}
	if !strings.HasPrefix(defaultFile, base) {
		t.Errorf("配置文件 %q 不在用户配置目录 %q 里", defaultFile, base)
	}
	t.Logf("配置文件在 %s", defaultFile)
}

// TestDirNameMatchesSlug 配置目录的名字要跟 mygo.json 里的 slug 一致。
//
// mygo 只在打包的时候用 slug，程序运行时拿不到它，
// 所以这里用测试盯着两边别改岔了。
func TestDirNameMatchesSlug(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "mygo.json"))
	if err != nil {
		t.Skipf("读不到 mygo.json: %v", err)
	}
	var cfg struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("mygo.json 解析失败: %v", err)
	}
	if cfg.Slug == "" {
		t.Fatal("mygo.json 里没有 slug")
	}
	if appDirName != cfg.Slug {
		t.Errorf("配置目录名 %q 跟 mygo.json 的 slug %q 不一致", appDirName, cfg.Slug)
	}
	if got := filepath.Base(DefaultDir()); got != cfg.Slug {
		t.Errorf("默认配置目录 %q 跟 mygo.json 的 slug %q 不一致", got, cfg.Slug)
	}
}

// TestSetTheme 显示模式只认三个值，存进配置文件；老配置里没有就是跟随系统。
func TestSetTheme(t *testing.T) {
	dir := newTestConfig(t)
	// 换成一份没有 theme 键的老配置文件，读进来是空，按跟随系统算。
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("aeskey: \"\"\n"), 0o600); err != nil {
		t.Fatalf("写老配置失败: %v", err)
	}
	if err := Load(); err != nil {
		t.Fatalf("读取老配置失败: %v", err)
	}
	if got := Get().Theme; got != "" {
		t.Errorf(`老配置的显示模式应该是空，实际 %q`, got)
	}
	for _, mode := range []string{ThemeDark, ThemeLight, ThemeSystem} {
		if err := SetTheme(mode); err != nil {
			t.Fatalf("保存显示模式 %s 失败: %v", mode, err)
		}
		if got := Get().Theme; got != mode {
			t.Errorf("SetTheme(%s) 之后 Get().Theme = %q", mode, got)
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatalf("读配置失败: %v", err)
	}
	if !strings.Contains(string(data), "theme: system") {
		t.Errorf("显示模式没有写进配置文件:\n%s", data)
	}
	// 没见过的值不保存，原来的也不动。
	if err := SetTheme("蓝色"); err == nil {
		t.Error("未知的显示模式不该保存成功")
	}
	if got := Get().Theme; got != ThemeSystem {
		t.Errorf("保存失败之后显示模式不该变，实际 %q", got)
	}
}
