package vistopia

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/yann0917/course-downloader/internal/config"
	"github.com/yann0917/course-downloader/internal/htmlx"
	"github.com/yann0917/course-downloader/internal/media"
	"github.com/yann0917/course-downloader/internal/platform"
)

// 下载格式，和上游约定的编号一致。
const (
	formatAudio = "1"
	formatDoc   = "2"
	formatPDF   = "3"
)

// formatDir 是每种格式在课程目录下的子目录名。
func formatDir(format string) string {
	switch format {
	case formatAudio:
		return "MP3"
	case formatDoc:
		return "MD"
	case formatPDF:
		return "PDF"
	}
	return "下载"
}

// formatExt 是每种格式的文件扩展名。
func formatExt(format string) string {
	switch format {
	case formatAudio:
		return "mp3"
	case formatDoc:
		return "md"
	case formatPDF:
		return "pdf"
	}
	return ""
}

// Download 下载一门课。chapterID 非空时只下载那一节。
func (p *Platform) Download(ctx context.Context, id string, format string, chapterID string, pf platform.ProgressFunc) error {
	detail, err := p.client.GetContentDetail(id)
	if err != nil {
		return err
	}
	list, err := p.client.GetArticleList(id)
	if err != nil {
		return err
	}
	title := strings.TrimSpace(detail.Title)
	if title == "" {
		title = "未命名课程"
	}
	outDir := config.OutputPath()
	dir, err := media.Mkdir(outDir, media.FileName(title, ""), formatDir(format))
	if err != nil {
		return err
	}

	total := len(list.ArticleList)
	if chapterID != "" {
		total = 1
	}
	report(pf, platform.Progress{Stage: platform.StageStarted, Title: title, Total: total, Running: true})

	var cover []byte
	if detail.BackgroundImg != "" {
		if b, err := media.FetchBytes(detail.BackgroundImg); err == nil {
			cover = b
		}
	}

	done, failed := 0, 0
	for i, article := range list.ArticleList {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if chapterID != "" && article.ArticleId != chapterID {
			continue
		}
		name := strings.TrimSpace(article.Title)
		seq := fmt.Sprintf("%02d", i)
		filePath := filepath.Join(dir, media.FileName(seq+"."+name, formatExt(format)))

		report(pf, platform.Progress{
			Stage: platform.StageStep, Title: title, Name: name,
			Index: done + failed + 1, Total: total, Done: done, Failed: failed,
			Dir: dir, Running: true,
		})

		err := p.downloadArticle(ctx, detail, article, format, filePath, cover)
		if err != nil {
			failed++
			report(pf, platform.Progress{
				Stage: platform.StageFile, Title: title, Name: name,
				Index: done + failed, Total: total, Done: done, Failed: failed,
				Path: filePath, Dir: dir, Message: err.Error(), Running: true,
			})
			continue
		}
		done++
		report(pf, platform.Progress{
			Stage: platform.StageFile, Title: title, Name: name,
			Index: done + failed, Total: total, Done: done, Failed: failed,
			Path: filePath, Dir: dir, Running: true,
		})
	}

	message := ""
	if failed > 0 {
		message = fmt.Sprintf("有 %d 节没下载下来", failed)
	}
	report(pf, platform.Progress{
		Stage: platform.StageFinished, Title: title, Total: total, Done: done, Failed: failed,
		Dir: dir, Message: message,
	})
	return nil
}

// downloadArticle 下载一节课。
func (p *Platform) downloadArticle(ctx context.Context, detail Content, article Article, format, filePath string, cover []byte) error {
	switch format {
	case formatAudio:
		rawURL := article.MediaKeyFullUrl
		if rawURL == "" {
			rawURL = article.OptionalMediaKeyFullUrl
		}
		if rawURL == "" {
			return fmt.Errorf("没有可用的音频地址")
		}
		switch media.GetUrlExt(rawURL) {
		case ".m3u8":
			return media.MergeAudioAndVideo(ctx, []string{rawURL}, filePath)
		default:
			opt := media.ID3Options{
				Artist: detail.Author,
				Title:  article.Title,
				Album:  detail.Title,
				Cover:  cover,
			}
			_, err := media.DownloadAudio(ctx, filePath, rawURL, opt)
			return err
		}
	case formatDoc, formatPDF:
		section, err := p.client.GetArticleDetail(article.ArticleId)
		if err != nil {
			return err
		}
		content := ""
		if len(section.Part) > 0 {
			content = section.Part[0].Content
		}
		if format == formatDoc {
			return media.SaveFile(filePath, htmlx.Html2Md(content))
		}
		return htmlx.Pdf2PDF(filePath, content)
	default:
		return fmt.Errorf("不支持的下载格式: %s", format)
	}
}

// report 上报进度，pf 为空时什么都不做。
func report(pf platform.ProgressFunc, p platform.Progress) {
	if pf != nil {
		pf(p)
	}
}
