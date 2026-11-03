package config

import (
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

// TestTokenFallsBackToFile 钥匙串里没有令牌时用配置文件里的。
func TestTokenFallsBackToFile(t *testing.T) {
	newTestConfig(t)
	if err := SetToken(FS, "token-from-file"); err != nil {
		t.Fatalf("保存令牌失败: %v", err)
	}
	mu.Lock()
	conf.Tokens.FS = "token-from-file"
	mu.Unlock()
	if got := Token(FS); got != "token-from-file" {
		t.Errorf("Token(FS) = %q，不是 %q", got, "token-from-file")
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
