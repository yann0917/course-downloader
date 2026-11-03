package htmlx

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	wkhtmltopdf "github.com/SebastiaanKlippert/go-wkhtmltopdf"
	"github.com/carlos7ags/folio/document"
	"github.com/carlos7ags/folio/html"

	"github.com/yann0917/course-downloader/internal/config"
)

// pdfTimeout 单篇文章渲染上限，防止个别 HTML 结构卡住转换。
const pdfTimeout = 2 * time.Minute

// Pdf2PDF 把文章 HTML 转成 PDF。默认用内置 folio 引擎（进程内，免安装）；
// 用户在设置里指定了 wkhtmltopdf 路径时改用外部引擎（folio 渲染异常时的后备）。
func Pdf2PDF(fileName, content string) error {
	if strings.TrimSpace(config.Get().Wkhtmltopdf) != "" {
		return genPdfWkhtmltopdf(fileName, content)
	}
	return genPdfFolio(fileName, content)
}

// genPdfWkhtmltopdf 外部引擎路径：把文章 HTML 交给 wkhtmltopdf 渲染。
func genPdfWkhtmltopdf(fileName, content string) error {
	buf := new(bytes.Buffer)
	buf.WriteString(buildArticleHTML(content))
	pdf := PdfOption{
		FileName: fileName,
		PageSize: "A4",
	}
	return pdf.GenPdf(buf)
}

// genPdfFolio 内置引擎路径：folio 进程内渲染，失败时落同名 HTML 兜底。
func genPdfFolio(fileName, content string) error {
	article := buildArticleHTML(content)

	doc := document.NewDocument(document.PageSizeA4)
	ctx, cancel := context.WithTimeout(context.Background(), pdfTimeout)
	defer cancel()
	opts := &html.Options{AllowRemoteFetch: true, AllowAbsolutePaths: true}
	if err := doc.AddHTMLWithContext(ctx, article, opts); err != nil {
		return htmlFallback(fileName, article, err)
	}
	if err := doc.Save(fileName); err != nil {
		return htmlFallback(fileName, article, err)
	}
	return nil
}

// buildArticleHTML 拼完整文档；页边距与页码页脚由 genHeadHtml 里的 @page 规则负责。
func buildArticleHTML(content string) string {
	return genHeadHtml() + content + "\n</div></div>\n</body>\n</html>"
}

// htmlFallback 渲染失败时把 HTML 原样落盘，用户还能用浏览器手动打印。
func htmlFallback(fileName, article string, cause error) error {
	htmlPath := strings.TrimSuffix(fileName, filepath.Ext(fileName)) + ".html"
	if werr := os.WriteFile(htmlPath, []byte(article), 0o644); werr == nil {
		return fmt.Errorf("PDF 渲染失败(%v),已保存同名 HTML(%s),可用浏览器打开手动打印", cause, filepath.Base(htmlPath))
	}
	return fmt.Errorf("PDF 渲染失败:%w", cause)
}

// PdfOption 是 wkhtmltopdf 的一次生成参数。
type PdfOption struct {
	// FileName 是输出的 PDF 路径。
	FileName string
	// CoverPath 是封面图，留空表示没有封面。
	CoverPath string
	// PageSize 是纸张尺寸，默认 A4。
	PageSize string
	// Toc 是否生成目录。
	Toc bool
}

// GenPdf 调用 wkhtmltopdf 生成 PDF。
func (p *PdfOption) GenPdf(buf *bytes.Buffer) error {
	// 每次生成都按当前配置设置路径：设置改过之后不需要重启。
	wkhtmltopdf.SetPath(config.ResolveWkhtmltopdf(config.Get().Wkhtmltopdf))

	pdfg, err := wkhtmltopdf.NewPDFGenerator()
	if err != nil {
		return fmt.Errorf("未找到 wkhtmltopdf，请在「设置」里指定它的路径，或先安装：%w", err)
	}
	page := wkhtmltopdf.NewPageReader(buf)
	page.FooterFontSize.Set(10)
	page.FooterRight.Set("[page]")
	page.DisableSmartShrinking.Set(true)

	page.EnableLocalFileAccess.Set(true)
	pdfg.AddPage(page)

	if p.CoverPath != "" {
		pdfg.Cover.EnableLocalFileAccess.Set(true)
		if runtime.GOOS == "windows" {
			pdfg.Cover.Input = p.CoverPath
		} else {
			pdfg.Cover.Input = "file://" + p.CoverPath
		}
	}

	pdfg.Dpi.Set(300)
	if p.Toc {
		pdfg.TOC.Include = true
		pdfg.TOC.TocHeaderText.Set("目 录")
		pdfg.TOC.HeaderFontSize.Set(18)
		pdfg.TOC.TocLevelIndentation.Set(15)
		pdfg.TOC.TocTextSizeShrink.Set(0.9)
		pdfg.TOC.DisableDottedLines.Set(false)
		pdfg.TOC.EnableTocBackLinks.Set(true)
	}

	size := wkhtmltopdf.PageSizeA4
	if p.PageSize != "" {
		size = p.PageSize
	}
	pdfg.PageSize.Set(size)

	pdfg.MarginTop.Set(15)
	pdfg.MarginBottom.Set(15)
	pdfg.MarginLeft.Set(15)
	pdfg.MarginRight.Set(15)

	if err := pdfg.Create(); err != nil {
		return err
	}
	if err := pdfg.WriteFile(p.FileName); err != nil {
		return err
	}
	if p.CoverPath != "" {
		_ = os.Remove(p.CoverPath)
	}
	return nil
}

// CJKFace 本地系统中文字体的 CSS 字体族别名：
// 由 systemCJKFontFaceCSS 按运行平台挑一个真实存在的字体文件以 @font-face 直载，
// 放在 body 字体栈最前面。folio 按字体名匹配系统字体的机制在新版 macOS 上会失灵
// （PingFang.ttc 已不在老路径，回退清单里 Arial Unicode 又排最前，正文会掉进
// Arial Unicode MS 的劣质黑体），按路径直载可以绕开整套名字匹配。
const CJKFace = "CourseCJK"

// systemCJKFontFaceCSS 返回以绝对路径直载本机 CJK 字体的 @font-face 规则。
// 候选按观感排序，取第一个真实存在的文件；都没有则返回空串（字体栈原样生效）。
func systemCJKFontFaceCSS() string {
	var candidates []string
	switch runtime.GOOS {
	case "darwin":
		candidates = []string{
			"/System/Library/Fonts/PingFang.ttc", // 旧版 macOS
			"/System/Library/Fonts/Hiragino Sans GB.ttc",
			"/System/Library/Fonts/STHeiti Light.ttc",
		}
	case "windows":
		candidates = []string{
			"C:/Windows/Fonts/msyh.ttc", // 微软雅黑
			"C:/Windows/Fonts/msyh.ttf",
			"C:/Windows/Fonts/simsun.ttc", // 宋体兜底
		}
	default: // linux 及其他
		candidates = []string{
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
		}
	}
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return fmt.Sprintf(`@font-face { font-family: "%s"; src: url("%s"); }`, CJKFace, p)
		}
	}
	return ""
}

// genHeadHtml 拼完整文档头；页边距与页码页脚由里面的 @page 规则负责。
func genHeadHtml() string {
	return `<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
	<meta http-equiv="Content-Type" content="text/html; charset=utf-8" />
	<style>
` + systemCJKFontFaceCSS() + `
		@font-face { font-family: "FZFangSong-Z02"; src:local("FZFangSong-Z02"), url("https://imgcdn.umiwi.com/ttf/fangzhengfangsong_gbk.ttf"); }
		@font-face { font-family: "FZKai-Z03"; src:local("FZFangSong-Z02S"), url("https://imgcdn.umiwi.com/ttf/0315911813008928624065681028886857980055.ttf"); }
		@font-face { font-family: "FZKai-Z03"; src:local("FZKai-Z03"), url("https://imgcdn.umiwi.com/ttf/fangzhengkaiti_gbk.ttf"); }
		@font-face { font-family: "PingFang SC"; src:local("PingFang SC"); }
		@font-face { font-family: "DeDaoJinKai"; src:local("DeDaoJinKai"), url("https://imgcdn.umiwi.com/ttf/dedaojinkaiw03.ttf");}
		@font-face { font-family: "Source Code Pro"; src:local("Source Code Pro"), url("https://imgcdn.umiwi.com/ttf/0315911806889993935644188722660020367983.ttf"); }
		table, tr, td, th, tbody, thead, tfoot {page-break-inside: avoid !important;}
		img { page-break-inside: avoid; border-style: none;max-width: 100% !important;}
		img.epub-footnote { padding-right:5px;}
		img-info {page-break-inside: avoid; border-style: none;display: block;margin-top: -6px;margin-bottom: 18px;color: #A1A8AD;font-size: 12pt;text-align: center;line-height: 1.85;padding: 0 7px;}
		body {font-family: "` + CJKFace + `", "Microsoft YaHei", "Source Han Serif SC", "Spectral", "Pingfang SC", "SFUI Text", "Source Han Serif SC", "Noto Sans CJK SC", "Roboto", "lucida grande", "lucida sans unicode", lucida, helvetica, "Hiragino Sans GB", "WenQuanYi Micro Hei";color:#333;text-align: left;line-height: 180%;}
		em {font-style: normal;}
		h2>code { background-color: rgb(255, 96, 2);padding: 0.5%;border-radius: 10%;color: white;}
		p>em {color: rgb(255, 96, 2);}
		.timestamp {
            font-weight: 500;
            color: #2E4E6F;
            text-decoration: underline;
        }
		@page { size: A4; margin: 18mm 16mm; @bottom-center { content: "第 " counter(page) " 页"; font-family: "FZKai-Z03"; font-size: 9pt; color: #999; } }
	</style>
</head>
<body>
<div class="course">
<div class="course-content">
`
}
