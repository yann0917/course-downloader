package vistopia

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yann0917/course-downloader/internal/config"
)

// TestLivePaging 看翻页是不是真的翻到下一页。
func TestLivePaging(t *testing.T) {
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
	cid := cats[0].ID
	t.Logf("专栏 %q id=%s", cats[0].Name, cid)
	c := p.client
	p1, err := c.GetContentList(cid, "1", 1)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := c.GetContentList("100", "1", 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("第一页 total=%s per_page=%s current=%s last=%s 条数=%d", p1.Total, p1.PerPage, p1.CurrentPage, p1.LastPage, len(p1.Data))
	t.Logf("第二页 total=%s per_page=%s current=%s last=%s 条数=%d", p2.Total, p2.PerPage, p2.CurrentPage, p2.LastPage, len(p2.Data))
	if len(p1.Data) > 0 && len(p2.Data) > 0 {
		t.Logf("第一页第一条 %q  id=%s", p1.Data[0].Title, p1.Data[0].ContentId)
		t.Logf("第二页第一条 %q  id=%s", p2.Data[0].Title, p2.Data[0].ContentId)
		if p1.Data[0].ContentId == p2.Data[0].ContentId {
			t.Errorf("翻页没翻：第一页和第二页的第一条都是 %s", p1.Data[0].ContentId)
		}
	}
}
