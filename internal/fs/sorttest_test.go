package fs

import (
	"os"
	"testing"

	"github.com/yann0917/course-downloader/internal/config"
)

// TestLiveSort 对比最新和最热的返回顺序。
func TestLiveSort(t *testing.T) {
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
	p := New()
	for _, sort := range []int{1, 2} {
		items, err := p.Items("1", nil, 0, sort, 1)
		if err != nil {
			t.Fatal(err)
		}
		names := ""
		for _, it := range items {
			names += it.Title + " | "
		}
		t.Logf("sort=%d  %d 条: %s", sort, len(items), names)
	}
}
