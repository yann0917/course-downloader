package vistopia

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yann0917/course-downloader/internal/config"
)

// TestLiveDup 看列表里有没有重复的条目。
func TestLiveDup(t *testing.T) {
	if os.Getenv("LIVE") == "" {
		t.Skip("设置 LIVE=1 才会真的联网")
	}
	dir := t.TempDir()
	config.SetDir(dir)
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), config.SeedYAML(), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := config.Load(); err != nil {
		t.Fatal(err)
	}
	p := New()
	cats, err := p.Categories()
	if err != nil {
		t.Fatal(err)
	}
	list, err := p.client.GetContentList(cats[0].ID, "1", 1)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	names := map[string]int{}
	for _, c := range list.Data {
		seen[c.ContentId]++
		names[c.Title]++
	}
	dupID, dupName := 0, 0
	for _, n := range seen {
		if n > 1 {
			dupID++
		}
	}
	for _, n := range names {
		if n > 1 {
			dupName++
		}
	}
	t.Logf("共 %d 条，重复的 id %d 个，重复的标题 %d 个", len(list.Data), dupID, dupName)
	shown := 0
	for id, n := range seen {
		if n > 1 && shown < 3 {
			t.Logf("  id=%s 出现 %d 次", id, n)
			shown++
		}
	}
}
