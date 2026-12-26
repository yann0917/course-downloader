package fs

import (
	"os"
	"testing"

	"github.com/yann0917/course-downloader/internal/config"
)

// TestLiveBookClassify 真的去上游取一次分类，验证 AES 请求那套对不对。
// 默认跳过，用 LIVE=1 打开。
func TestLiveBookClassify(t *testing.T) {
	if os.Getenv("LIVE") == "" {
		t.Skip("设置 LIVE=1 才会真的联网")
	}
	dir := t.TempDir()
	config.SetDir(dir)
	if err := config.CopyLiveConfig(dir); err != nil {
		t.Skipf("本机没有可用的配置: %v", err)
	}
	if err := config.Load(); err != nil {
		t.Fatal(err)
	}
	if config.Get().AESKey == "" {
		t.Fatal("没有 AES 密钥")
	}

	c := NewClient()
	cats, err := c.BookClassify()
	if err != nil {
		t.Fatalf("取分类失败: %v", err)
	}
	if len(cats) == 0 {
		t.Fatal("分类是空的")
	}
	for _, cat := range cats {
		t.Logf("分类 %d %s，子分类 %d 个，年份 %d 个", cat.BusinessType, cat.BusinessName, len(cat.Cates), len(cat.Years))
	}
}
