package vistopia

import (
	"os"
	"testing"

	"github.com/yann0917/course-downloader/internal/config"
)

// TestLiveClassList 真的去上游取一次专栏列表。
func TestLiveClassList(t *testing.T) {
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

	c := NewClient()
	classes, err := c.GetClassList()
	if err != nil {
		t.Fatalf("取专栏失败: %v", err)
	}
	if len(classes) == 0 {
		t.Fatal("专栏是空的")
	}
	for i, cl := range classes {
		if i > 5 {
			break
		}
		t.Logf("专栏 %s %s", cl.ClassId, cl.Name)
	}

	// 取一页课程。
	list, err := c.GetContentList(classes[0].ClassId, "1", 1)
	if err != nil {
		t.Fatalf("取课程失败: %v", err)
	}
	t.Logf("共 %s 条", list.Total)
	for i, item := range list.Data {
		if i > 4 {
			break
		}
		t.Logf("课程 %s %s（作者 %s）", item.ContentId, item.Title, item.Author)
	}
}
