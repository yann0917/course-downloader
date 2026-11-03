package fs

import (
	"os"
	"testing"

	"github.com/yann0917/course-downloader/internal/config"
)

func TestLiveNames(t *testing.T) {
	if os.Getenv("LIVE") == "" {
		t.Skip("设置 LIVE=1 才会真的联网")
	}
	dir := t.TempDir()
	config.SetDir(dir)
	os.WriteFile(dir+"/config.yaml", config.SeedYAML(), 0o600)
	config.Load()
	p := New()
	cats, err := p.Categories()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cats {
		t.Logf("【%s】", c.Name)
		for _, s := range c.Subs {
			t.Logf("   子分类: %s", s.Name)
		}
		for _, y := range c.Years {
			t.Logf("   年份: %s", y.Name)
		}
	}
}
