package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestSearchFieldValue 搜索框里打了字之后，值不能自己变。
func TestSearchFieldValue(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1180, 760)
	st := a.state()

	// 搜索框在工具栏中间偏右，直接按坐标点。
	tt.ClickAt(800, 28)
	tt.Type("被讨厌")
	for i := 0; i < 10; i++ {
		tt.Frame()
	}
	t.Logf("打完字 query=%q", st.query)

	for i := 0; i < 30; i++ {
		tt.Frame()
	}
	t.Logf("过了 30 帧 query=%q", st.query)

	if st.query != "被讨厌" {
		t.Errorf("搜索框的值变成了 %q", st.query)
	}
}

// TestSearchFieldCompose 输入法组字的时候，界面重画不能把字弄乱。
func TestSearchFieldCompose(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1180, 760)
	st := a.state()

	tt.ClickAt(800, 28)
	// 输入法组字中。
	tt.Compose("beitaoyan", 9)
	for i := 0; i < 5; i++ {
		tt.Frame()
	}
	t.Logf("组字中 query=%q", st.query)

	// 组字的时候界面重画（封面加载完、下载进度更新都会触发）。
	for i := 0; i < 20; i++ {
		tt.Frame()
	}
	t.Logf("重画之后 query=%q", st.query)

	// 提交组字。
	tt.Type("被讨厌")
	for i := 0; i < 10; i++ {
		tt.Frame()
	}
	t.Logf("提交之后 query=%q", st.query)

	if st.query != "被讨厌" {
		t.Errorf("搜索框的值变成 %q 了", st.query)
	}
}
