package vistopia

import "testing"

// TestFormatDir 每种格式在课程目录下的子目录。
func TestFormatDir(t *testing.T) {
	cases := map[string]string{
		formatAudio: "MP3",
		formatDoc:   "MD",
		formatPDF:   "PDF",
		"9":         "下载",
	}
	for format, want := range cases {
		if got := formatDir(format); got != want {
			t.Errorf("formatDir(%q) = %q，不是 %q", format, got, want)
		}
	}
}

// TestFormatExt 每种格式的文件扩展名。
func TestFormatExt(t *testing.T) {
	cases := map[string]string{
		formatAudio: "mp3",
		formatDoc:   "md",
		formatPDF:   "pdf",
		"9":         "",
	}
	for format, want := range cases {
		if got := formatExt(format); got != want {
			t.Errorf("formatExt(%q) = %q，不是 %q", format, got, want)
		}
	}
}

// TestParseSeconds 上游的时长是字符串，要能转成秒数。
func TestParseSeconds(t *testing.T) {
	cases := map[string]int{
		"120":   120,
		" 120 ": 120,
		"":      0,
		"abc":   0,
	}
	for s, want := range cases {
		if got := parseSeconds(s); got != want {
			t.Errorf("parseSeconds(%q) = %d，不是 %d", s, got, want)
		}
	}
}

// TestItemMeta 类型和价格要写成一串显示信息。
func TestItemMeta(t *testing.T) {
	c := Content{MediaType: "1", SalePrice: "0"}
	if got := itemMeta(c); got != "音频 · 免费" {
		t.Errorf("itemMeta = %q", got)
	}
	c = Content{MediaType: "2", SalePrice: "39"}
	if got := itemMeta(c); got != "视频 · ¥39" {
		t.Errorf("itemMeta = %q", got)
	}
}
