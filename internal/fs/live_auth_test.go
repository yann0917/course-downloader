package fs

import (
	"os"
	"testing"

	"github.com/yann0917/course-downloader/internal/config"
)

// TestLiveBookList 带着登录令牌取一页书，验证令牌那套对不对。
func TestLiveBookList(t *testing.T) {
	if os.Getenv("LIVE") == "" {
		t.Skip("设置 LIVE=1 才会真的联网")
	}
	dir := t.TempDir()
	config.SetDir(dir)
	if err := os.WriteFile(dir+"/config.yaml", config.SeedYAML(), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := config.Load(); err != nil {
		t.Fatal(err)
	}
	token := config.Token(config.FS)
	if token == "" {
		t.Fatal("没有登录令牌")
	}
	t.Logf("令牌长度 %d", len(token))

	c := NewClient()
	books, err := c.ClassifyBookList(ClassifyBookParam{
		SortType:     1,
		BusinessType: 1,
		PageNo:       1,
		PageSize:     3,
	})
	if err != nil {
		t.Fatalf("取书列表失败: %v", err)
	}
	t.Logf("取到 %d 本", len(books))
	for _, b := range books {
		t.Logf("《%s》 %s", b.Title, b.SpeakerName)
	}
	if len(books) > 0 {
		// 再取一次详情，里面有音频地址。
		detail, err := c.BookContent(books[0].BookId)
		if err != nil {
			t.Fatalf("取书详情失败: %v", err)
		}
		t.Logf("详情《%s》，音频地址 %q，模块 %d 个", detail.BookInfo.Title, detail.AudioInfo.MediaUrl, len(detail.Articles))
	}
}
