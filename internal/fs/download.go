package fs

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/yann0917/course-downloader/internal/config"
	"github.com/yann0917/course-downloader/internal/htmlx"
	"github.com/yann0917/course-downloader/internal/media"
	"github.com/yann0917/course-downloader/internal/platform"
)

const (
	// businessTypeCourse 是课程的业务类型，其余业务类型都是书籍。
	businessTypeCourse = 4
	// pageSize 是每页取多少条。
	pageSize = 15
)

// 下载格式，和上游约定的编号一致。
const (
	formatAudio   = "1"
	formatVideo   = "2"
	formatDoc     = "3"
	formatPDF     = "4"
	formatMindmap = "5"
)

// subDir 是书籍按业务类型分的目录。
func subDir(businessType int) string {
	switch businessType {
	case 1:
		return "樊登讲书"
	case 2:
		return "非凡精读"
	case 3:
		return "李蕾讲经典"
	case 4:
		return "课程"
	}
	return "樊登讲书"
}

// fileSuffix 是下载格式对应的扩展名。
func fileSuffix(format string) string {
	switch format {
	case formatAudio:
		return "mp3"
	case formatVideo:
		return "mp4"
	case formatDoc:
		return "md"
	case formatPDF:
		return "pdf"
	case formatMindmap:
		return "jpeg"
	}
	return ""
}

// Download 下载一本书或一门课。
func (p *Platform) Download(ctx context.Context, id string, format string, chapterID string, pf platform.ProgressFunc) error {
	kind, num, err := splitID(id)
	if err != nil {
		return err
	}
	if kind == "course" {
		return p.downloadCourse(ctx, num, format, chapterID, pf)
	}
	return p.downloadBook(ctx, num, format, pf)
}

// downloadBook 下载一本书。
func (p *Platform) downloadBook(ctx context.Context, bookId int, format string, pf platform.ProgressFunc) error {
	content, err := p.client.BookContent(bookId)
	if err != nil {
		return err
	}
	name := strings.TrimSpace(content.BookInfo.Title)
	if name == "" {
		name = "未命名"
	}
	dir, err := media.Mkdir(config.OutputPath(), media.FileName(subDir(content.BookInfo.BusinessType), ""))
	if err != nil {
		return err
	}
	base := media.FileName(strconv.Itoa(bookId)+"."+name, fileSuffix(format))
	filePath := filepath.Join(dir, base)

	report(pf, platform.Progress{Stage: platform.StageStarted, Title: name, Total: 1, Running: true})

	var downloadErr error
	switch format {
	case formatAudio:
		downloadErr = p.downloadBookAudio(ctx, content, name, filePath)
	case formatVideo:
		downloadErr = p.downloadBookVideo(ctx, content, filePath)
	case formatDoc:
		downloadErr = p.downloadBookDoc(ctx, content, bookId, filePath)
	case formatPDF:
		downloadErr = p.downloadBookPDF(ctx, content, bookId, filePath)
	case formatMindmap:
		downloadErr = p.downloadMindmap(ctx, content, bookId, name, dir)
	default:
		downloadErr = fmt.Errorf("不支持的下载格式: %s", format)
	}

	if downloadErr != nil {
		report(pf, platform.Progress{Stage: platform.StageError, Title: name, Dir: dir, Message: downloadErr.Error()})
		return downloadErr
	}
	report(pf, platform.Progress{Stage: platform.StageFinished, Title: name, Dir: dir, Done: 1, Total: 1})
	return nil
}

func (p *Platform) downloadBookAudio(ctx context.Context, content BookContent, name, filePath string) error {
	rawURL := content.AudioInfo.MediaUrl
	if rawURL == "" {
		return fmt.Errorf("这本书没有可下载的音频")
	}
	var cover []byte
	if content.AudioInfo.MediaCoverUrl != "" {
		if b, err := media.FetchBytes(content.AudioInfo.MediaCoverUrl); err == nil {
			cover = b
		}
	}
	switch media.GetUrlExt(rawURL) {
	case ".m3u8":
		return media.MergeAudioAndVideo(ctx, []string{rawURL}, filePath)
	case ".mp3":
		opt := media.ID3Options{
			Artist: content.BookInfo.SpeakerName,
			Title:  name,
			Album:  subDir(content.BookInfo.BusinessType),
			Cover:  cover,
		}
		_, err := media.DownloadAudio(ctx, filePath, rawURL, opt)
		return err
	default:
		// 后缀不认识时先存下来，交给 ffmpeg 处理。
		return media.MergeAudioAndVideo(ctx, []string{rawURL}, filePath)
	}
}

func (p *Platform) downloadBookVideo(ctx context.Context, content BookContent, filePath string) error {
	rawURL := content.VideoInfo.MediaUrl
	if rawURL == "" {
		return fmt.Errorf("这本书没有可下载的视频")
	}
	return media.MergeAudioAndVideo(ctx, []string{rawURL}, filePath)
}

func (p *Platform) downloadBookDoc(ctx context.Context, content BookContent, bookId int, filePath string) error {
	fragment := moduleFragment(content, "articles")
	if fragment <= 0 {
		return fmt.Errorf("这本书没有解读文稿")
	}
	module, err := p.client.BookModuleContent(bookId, fragment)
	if err != nil {
		return err
	}
	return media.SaveFile(filePath, htmlx.Html2Md(module.Content))
}

func (p *Platform) downloadBookPDF(ctx context.Context, content BookContent, bookId int, filePath string) error {
	fragment := moduleFragment(content, "articles")
	if fragment <= 0 {
		return fmt.Errorf("这本书没有解读文稿")
	}
	module, err := p.client.BookModuleContent(bookId, fragment)
	if err != nil {
		return err
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(module.Content))
	if err != nil {
		return err
	}
	blocks := doc.Find("div.rich_media_content").Map(func(i int, s *goquery.Selection) string {
		s.Find("section").Each(func(i int, item *goquery.Selection) { replaceLetterSpacing(item) })
		s.Find("p").Each(func(i int, item *goquery.Selection) { replaceLetterSpacing(item) })
		s.Find("span").Each(func(i int, item *goquery.Selection) { replaceLetterSpacing(item) })
		res, _ := s.Html()
		return res
	})
	if len(blocks) == 0 {
		return fmt.Errorf("解读文稿是空的")
	}
	return htmlx.Pdf2PDF(filePath, blocks[0])
}

func (p *Platform) downloadMindmap(ctx context.Context, content BookContent, bookId int, name, dir string) error {
	fragment := moduleFragment(content, "think")
	if fragment <= 0 {
		return fmt.Errorf("这本书没有思维导图")
	}
	module, err := p.client.BookModuleContent(bookId, fragment)
	if err != nil {
		return err
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(module.Content))
	if err != nil {
		return err
	}
	base := media.FileName(strconv.Itoa(bookId)+"."+name, fileSuffix(formatMindmap))
	count := 0
	doc.Find("img").Each(func(i int, sel *goquery.Selection) {
		src, ok := sel.Attr("src")
		if !ok || src == "" {
			return
		}
		target := filepath.Join(dir, base)
		if i > 0 {
			target = filepath.Join(dir, media.FileName(strconv.Itoa(bookId)+"."+name+"_"+strconv.Itoa(i), fileSuffix(formatMindmap)))
		}
		if _, err := media.Download(ctx, target, src); err != nil {
			count++
		}
	})
	if count > 0 {
		return fmt.Errorf("思维导图有 %d 张图片没下载下来", count)
	}
	return nil
}

// downloadCourse 下载一门课的节目。
func (p *Platform) downloadCourse(ctx context.Context, courseId int, format string, chapterID string, pf platform.ProgressFunc) error {
	info, err := p.client.CourseInfo(courseId)
	if err != nil {
		return err
	}
	album := strings.TrimSpace(info.Title)
	if album == "" {
		album = "未命名课程"
	}
	programs, err := p.client.ProgramList(programListParam{
		Page:     ProgramPage{PageNo: 1, PageSize: 1000},
		CourseId: courseId,
	})
	if err != nil {
		return err
	}
	dir, err := media.Mkdir(config.OutputPath(), media.FileName(subDir(businessTypeCourse), ""), media.FileName(album, ""))
	if err != nil {
		return err
	}

	report(pf, platform.Progress{Stage: platform.StageStarted, Title: album, Total: len(programs), Running: true})

	done, failed := 0, 0
	for i, program := range programs {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if chapterID != "" && strconv.Itoa(program.Id) != chapterID {
			continue
		}
		title := strings.TrimSpace(program.Title)
		seq := program.Seq
		if program.ChapterInfo != nil {
			seq = fmt.Sprintf("%d-%s", program.ChapterInfo.ChapterSeq, program.Seq)
		}
		filePath := filepath.Join(dir, media.FileName(seq+"."+title, fileSuffix(format)))

		report(pf, platform.Progress{
			Stage:   platform.StageStep,
			Title:   album,
			Name:    title,
			Index:   done + failed + 1,
			Total:   len(programs),
			Done:    done,
			Failed:  failed,
			Dir:     dir,
			Running: true,
		})

		err := p.downloadProgram(ctx, info, program, format, filePath)
		if err != nil {
			failed++
			report(pf, platform.Progress{
				Stage: platform.StageFile, Title: album, Name: title,
				Index: done + failed, Total: len(programs), Done: done, Failed: failed,
				Path: filePath, Dir: dir, Message: err.Error(), Running: true,
			})
			continue
		}
		done++
		report(pf, platform.Progress{
			Stage: platform.StageFile, Title: album, Name: title,
			Index: done + failed, Total: len(programs), Done: done, Failed: failed,
			Path: filePath, Dir: dir, Running: true,
		})
		_ = i
	}

	stage := platform.StageFinished
	message := ""
	if failed > 0 {
		message = fmt.Sprintf("有 %d 节没下载下来", failed)
	}
	report(pf, platform.Progress{
		Stage: stage, Title: album, Total: len(programs), Done: done, Failed: failed,
		Dir: dir, Message: message,
	})
	return nil
}

// downloadProgram 下载一个节目。
func (p *Platform) downloadProgram(ctx context.Context, info CourseInfo, program Program, format, filePath string) error {
	switch format {
	case formatAudio:
		rawURL := program.AudioUrl
		if rawURL == "" {
			return fmt.Errorf("没有可用的音频地址")
		}
		switch media.GetUrlExt(rawURL) {
		case ".m3u8":
			return media.MergeAudioAndVideo(ctx, []string{rawURL}, filePath)
		case ".mp3":
			var cover []byte
			if info.AlbumCoverUrl != "" {
				if b, err := media.FetchBytes(info.AlbumCoverUrl); err == nil {
					cover = b
				}
			}
			opt := media.ID3Options{
				Artist: info.Author,
				Title:  program.Title,
				Album:  info.Title,
				Cover:  cover,
			}
			_, err := media.DownloadAudio(ctx, filePath, rawURL, opt)
			return err
		default:
			return media.MergeAudioAndVideo(ctx, []string{rawURL}, filePath)
		}
	case formatVideo:
		detail, err := p.client.ProgramDetail(programDetailParam{
			AlbumId:    program.AlbumId,
			ProgramId:  program.Id,
			FragmentId: program.FragmentId,
		})
		if err != nil {
			return err
		}
		rawURL := detail.VideoInfo.MediaUrl
		if rawURL == "" {
			return fmt.Errorf("没有可用的视频地址")
		}
		return media.MergeAudioAndVideo(ctx, []string{rawURL}, filePath)
	default:
		return fmt.Errorf("课程不支持这种下载格式")
	}
}

// replaceLetterSpacing 把 letter-spacing 改小一点，不然渲染 PDF 时文字会被截断。
func replaceLetterSpacing(s *goquery.Selection) {
	style, exists := s.Attr("style")
	if !exists {
		return
	}
	styles := strings.Split(style, ";")
	for i, part := range styles {
		keyValue := strings.Split(part, ":")
		if len(keyValue) == 2 {
			key := strings.TrimSpace(keyValue[0])
			if key == "letter-spacing" {
				styles[i] = fmt.Sprintf("%s: %s", key, "0.3px")
				break
			}
		}
	}
	newStyle := strings.Join(styles, ";")
	if !strings.HasSuffix(newStyle, ";") {
		newStyle += ";"
	}
	s.SetAttr("style", newStyle)
}

// report 上报进度，pf 为空时什么都不做。
func report(pf platform.ProgressFunc, p platform.Progress) {
	if pf != nil {
		pf(p)
	}
}
