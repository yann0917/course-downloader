package vistopia

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/yann0917/course-downloader/internal/config"
	"github.com/yann0917/course-downloader/internal/platform"
)

// TestLiveDownload 真下一节课下来。
func TestLiveDownload(t *testing.T) {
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
	if err := config.SetOutputDir(filepath.Join(dir, "out")); err != nil {
		t.Fatal(err)
	}

	p := New()
	cats, err := p.Categories()
	if err != nil {
		t.Fatalf("取专栏失败: %v", err)
	}
	t.Logf("有 %d 个专栏", len(cats))

	items, _, err := p.Items(cats[1].ID, nil, 0, 1, 1)
	if err != nil {
		t.Fatalf("取课程失败: %v", err)
	}
	t.Logf("《%s》里有 %d 门课", cats[1].Name, len(items))
	if len(items) == 0 {
		t.Skip("这个专栏没有课")
	}
	t.Logf("第一门《%s》 %s", items[0].Title, items[0].Author)

	// 详情和章节。
	d, err := p.Detail(items[0].ID)
	if err != nil {
		t.Fatalf("取详情失败: %v", err)
	}
	t.Logf("详情《%s》 %d 个章节，%d 个分组", d.Title, len(d.Chapters), len(d.Groups))
	if len(d.Chapters) == 0 {
		t.Skip("没有章节")
	}

	// 下第一节的音频。
	ch := d.Chapters[0]
	steps := 0
	err = p.Download(context.Background(), d.ID, formatAudio, ch.ID, func(pr platform.Progress) {
		if pr.Stage == platform.StageFile {
			steps++
			t.Logf("下载完成: %s -> %s", pr.Name, pr.Path)
		}
		if pr.Stage == platform.StageError {
			t.Logf("出错: %s", pr.Message)
		}
	})
	if err != nil {
		t.Fatalf("下载失败: %v", err)
	}
	if steps == 0 {
		t.Fatal("没有下载到文件")
	}
}
