package fs

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/yann0917/course-downloader/internal/config"
	"github.com/yann0917/course-downloader/internal/platform"
)

// TestLiveCourseAndDownload 真的下一个音频文件下来。
func TestLiveCourseAndDownload(t *testing.T) {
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
	// 下载到临时目录里。
	if err := config.SetOutputDir(filepath.Join(dir, "out")); err != nil {
		t.Fatal(err)
	}

	c := NewClient()

	// 课程列表。
	courses, err := c.CourseList(CourseListParam{SortType: 1, Platform: 3, BusinessZone: 2, Page: CoursePage{PageNo: 1, PageSize: 2}})
	if err != nil {
		t.Fatalf("取课程失败: %v", err)
	}
	t.Logf("取到 %d 门课", len(courses))
	for _, co := range courses {
		t.Logf("课程《%s》 %s 节目数 %d", co.Title, co.SpeakerName, co.TotalPublishNo)
	}
	if len(courses) == 0 {
		t.Fatal("没有课程")
	}

	// 节目列表。有的课程上游就是没有节目，换一门试试。
	var courseID int
	var programs []Program
	for _, co := range courses {
		list, err := c.ProgramList(programListParam{Page: ProgramPage{PageNo: 1, PageSize: 1000}, CourseId: co.CourseId})
		if err != nil {
			t.Fatalf("取节目失败: %v", err)
		}
		t.Logf("《%s》取到 %d 个节目", co.Title, len(list))
		if len(list) > 0 {
			courseID = co.CourseId
			programs = list
			break
		}
	}
	if len(programs) == 0 {
		t.Fatal("这些课程都没有节目")
	}
	for i, p := range programs {
		if i > 2 {
			break
		}
		t.Logf("节目 %s %s 音频 %q", p.Seq, p.Title, p.AudioUrl)
	}

	// 真下一个音频。
	p := New()
	if err := os.MkdirAll(filepath.Join(dir, "out"), 0o755); err != nil {
		t.Fatal(err)
	}
	steps := 0
	err = p.Download(context.Background(), courseID2(courseID), formatAudio, "", func(pr platform.Progress) {
		if pr.Stage == platform.StageFile {
			steps++
			t.Logf("下载完成: %s（%s）", pr.Name, pr.Path)
		}
		if pr.Stage == platform.StageError {
			t.Logf("下载出错: %s", pr.Message)
		}
	})
	if err != nil {
		t.Fatalf("下载失败: %v", err)
	}
	if steps == 0 {
		t.Fatal("没有下载到文件")
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "out"))
	for _, e := range entries {
		t.Logf("产出: %s", e.Name())
	}
}

// courseID2 把数字课程 id 拼成内容标识。
func courseID2(id int) string { return "course:" + itoa(id) }

func itoa(n int) string { return strconv.Itoa(n) }
