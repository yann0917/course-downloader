package vistopia

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yann0917/course-downloader/internal/config"
)

// TestLiveVIP 看会员标志对不对。
func TestLiveVIP(t *testing.T) {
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
	items, err := p.Items(cats[0].ID, nil, 0, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	d, err := p.Detail(items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("《%s》 NeedsVIP=%v", d.Title, d.NeedsVIP)
	t.Logf("  提示：%s", d.VIPHint)
	paid := 0
	for _, ch := range d.Chapters {
		if ch.Paid {
			paid++
			if paid <= 3 {
				t.Logf("  会员章节 %q 标签=%q", ch.Title, ch.PaidLabel)
			}
		}
	}
	t.Logf("  %d/%d 节要会员", paid, len(d.Chapters))
	if d.NeedsVIP && d.VIPHint == "" {
		t.Error("要会员但没有提示文案")
	}
}
