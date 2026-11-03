package fs

import "testing"

// TestSplitID 内容的标识要能拆出种类和数字。
func TestSplitID(t *testing.T) {
	kind, num, err := splitID("book:400128567")
	if err != nil {
		t.Fatalf("拆分失败: %v", err)
	}
	if kind != "book" || num != 400128567 {
		t.Errorf("拆出来是 %s:%d", kind, num)
	}
	if _, _, err := splitID("book"); err == nil {
		t.Error("没有冒号的标识应该报错")
	}
	if _, _, err := splitID("book:abc"); err == nil {
		t.Error("不是数字的标识应该报错")
	}
}

// TestSubDir 业务类型对应下载目录。
func TestSubDir(t *testing.T) {
	cases := map[int]string{
		1: "樊登讲书",
		2: "非凡精读",
		3: "李蕾讲经典",
		4: "课程",
		9: "樊登讲书",
	}
	for bt, want := range cases {
		if got := subDir(bt); got != want {
			t.Errorf("subDir(%d) = %q，不是 %q", bt, got, want)
		}
	}
}

// TestFileSuffix 下载格式对应扩展名。
func TestFileSuffix(t *testing.T) {
	cases := map[string]string{
		formatAudio:   "mp3",
		formatVideo:   "mp4",
		formatDoc:     "md",
		formatPDF:     "pdf",
		formatMindmap: "jpeg",
		"9":           "",
	}
	for format, want := range cases {
		if got := fileSuffix(format); got != want {
			t.Errorf("fileSuffix(%q) = %q，不是 %q", format, got, want)
		}
	}
}

// TestModuleFragment 要能从模块列表里找出解读文稿和思维导图。
func TestModuleFragment(t *testing.T) {
	content := BookContent{
		Articles: []Article{
			{FragmentId: 11, ModuleCode: "articles", ModuleName: "解读文稿"},
			{FragmentId: 22, ModuleCode: "think", ModuleName: "思维导图"},
		},
	}
	if got := moduleFragment(content, "articles"); got != 11 {
		t.Errorf("解读文稿的 fragmentId 是 %d，不是 11", got)
	}
	if got := moduleFragment(content, "think"); got != 22 {
		t.Errorf("思维导图的 fragmentId 是 %d，不是 22", got)
	}
	if got := moduleFragment(content, "none"); got != 0 {
		t.Errorf("没有的模块应该返回 0，实际 %d", got)
	}
	if !hasModule(content, "think") {
		t.Error("应该看得到思维导图模块")
	}
}

// TestFormatCount 播放次数要写成「万」。
func TestFormatCount(t *testing.T) {
	cases := map[int]string{
		0:       "0",
		999:     "999",
		10000:   "1.0万",
		1234567: "123.5万",
	}
	for n, want := range cases {
		if got := formatCount(n); got != want {
			t.Errorf("formatCount(%d) = %q，不是 %q", n, got, want)
		}
	}
}
