package media

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestFileName 文件名里的非法字符要换成安全的写法。
func TestFileName(t *testing.T) {
	cases := []struct {
		name string
		ext  string
		want string
	}{
		{"书名", "mp3", "书名.mp3"},
		{"a/b", "", "a b"},
		{"a|b", "", "a-b"},
		{"标题: 副标题", "", "标题：副标题"},
		{"换\n行", "", "换 行"},
		{"it's", "", "it’s"},
	}
	for _, c := range cases {
		if got := FileName(c.name, c.ext); got != c.want {
			t.Errorf("FileName(%q, %q) = %q，不是 %q", c.name, c.ext, got, c.want)
		}
	}
}

// TestLimitLength 太长的名字要截断。
func TestLimitLength(t *testing.T) {
	long := strings.Repeat("字", 100)
	got := LimitLength(long, 80)
	if len([]rune(got)) != 80 {
		t.Errorf("截断后长度 %d，不是 80", len([]rune(got)))
	}
	if !strings.HasSuffix(got, "...") {
		t.Errorf("截断后应该以省略号结尾: %q", got)
	}
	short := "短"
	if got := LimitLength(short, 80); got != short {
		t.Errorf("短名字不该被改: %q", got)
	}
}

// TestGetUrlExt 从地址里取扩展名。
func TestGetUrlExt(t *testing.T) {
	cases := map[string]string{
		"https://x.com/a/b.mp3":       ".mp3",
		"https://x.com/a/b.m3u8":     ".m3u8",
		"https://x.com/a/b.mp3?x=1":  ".mp3",
		"https://x.com/a/b":          "",
		"https://x.com/a/b.mp3#frag": ".mp3",
	}
	for url, want := range cases {
		if got := GetUrlExt(url); got != want {
			t.Errorf("GetUrlExt(%q) = %q，不是 %q", url, got, want)
		}
	}
}

// TestFormatSeconds 时长要写成中文。
func TestFormatSeconds(t *testing.T) {
	cases := map[int]string{
		0:    "",
		30:   "30秒",
		90:   "1分钟",
		3660: "1小时1分",
	}
	for sec, want := range cases {
		if got := FormatSeconds(sec); got != want {
			t.Errorf("FormatSeconds(%d) = %q，不是 %q", sec, got, want)
		}
	}
}

// TestMkdir 能建出多级目录。
func TestMkdir(t *testing.T) {
	base := t.TempDir()
	dir, err := Mkdir(base, "课程", "看理想")
	if err != nil {
		t.Fatalf("建目录失败: %v", err)
	}
	if filepath.Base(dir) != "看理想" {
		t.Errorf("目录建错了: %s", dir)
	}
	if !FileExists(dir) {
		t.Error("目录没有建出来")
	}
}

// TestMd5 密码要按 MD5 的十六进制来。
func TestMd5(t *testing.T) {
	if got := Md5("123456"); got != "e10adc3949ba59abbe56e057f20f883e" {
		t.Errorf("Md5(123456) = %q", got)
	}
}

// TestSaveFile 写文件要截断旧内容。
func TestSaveFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.md")
	if err := SaveFile(path, "很长的一段内容"); err != nil {
		t.Fatalf("写文件失败: %v", err)
	}
	if err := SaveFile(path, "短"); err != nil {
		t.Fatalf("写文件失败: %v", err)
	}
	got, err := readFile(path)
	if err != nil {
		t.Fatalf("读文件失败: %v", err)
	}
	if got != "短" {
		t.Errorf("文件内容是 %q，不是 %q", got, "短")
	}
}

// readFile 读一个文件的内容。
func readFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	return string(data), err
}
