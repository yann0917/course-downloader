package fs

import (
	"context"
	"os"
	"testing"

	"github.com/yann0917/course-downloader/internal/config"
)

// TestLiveCourseDetail 看看课程详情能不能取到。
func TestLiveCourseDetail(t *testing.T) {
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
	cats, err := p.Categories()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cats {
		t.Logf("分类 %s id=%s 子分类 %d 年份 %d", c.Name, c.ID, len(c.Subs), len(c.Years))
	}
	// 找课程那个分类
	var courseCat string
	for _, c := range cats {
		if c.ID == "3" || c.Name == "课程" {
			courseCat = c.ID
		}
	}
	if courseCat == "" {
		t.Fatal("没有课程分类")
	}
	items, err := p.Items(courseCat, nil, 0, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("课程 %d 门", len(items))
	for _, it := range items {
		t.Logf("  %s  id=%s kind=%s", it.Title, it.ID, it.Kind)
	}
	if len(items) == 0 {
		t.Skip("没有课程")
	}
	d, err := p.Detail(items[0].ID)
	if err != nil {
		t.Fatalf("课程详情失败: %v", err)
	}
	t.Logf("详情《%s》 章节 %d 分组 %d canAudio=%v", d.Title, len(d.Chapters), len(d.Groups), d.CanAudio)
	for i, ch := range d.Chapters {
		if i > 4 {
			break
		}
		t.Logf("  章节 %s %s 组=%s 付费=%v", ch.Seq, ch.Title, ch.GroupID, ch.Paid)
	}
	_ = context.Background()
}
