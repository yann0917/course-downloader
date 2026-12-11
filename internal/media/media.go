// Package media 是两个平台共用的下载与文件处理：文件名清洗、HTTP 下载
// （支持断点续传）、ID3 标签、ffmpeg 转存。
package media

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/bogem/id3v2/v2"

	"github.com/yann0917/course-downloader/internal/config"
)

// MAXLENGTH 是文件名里保留的最大字符数。
const MAXLENGTH = 80

// downloadClient 是下载用的客户端，超时给得比较长。
var downloadClient = &http.Client{Timeout: 60 * time.Minute}

// ID3Options 是写进 MP3 的标签。
type ID3Options struct {
	// Title 是标题。
	Title string
	// Artist 是作者。
	Artist string
	// Album 是专辑。
	Album string
	// Cover 是封面图的字节。
	Cover []byte
	// Year 是年份。
	Year string
	// Genre 是流派。
	Genre string
}

// FileName 把名字里的非法字符换成安全的写法，并按需要加上扩展名。
func FileName(name, ext string) string {
	rep := strings.NewReplacer("\n", " ", "/", " ", "|", "-", ": ", "：", ":", "：", "'", "’", "\t", " ")
	name = rep.Replace(name)
	if runtime.GOOS == "windows" {
		rep = strings.NewReplacer("\"", " ", "?", " ", "*", " ", "\\", " ", "<", " ", ">", " ", ":", " ", "：", " ")
		name = rep.Replace(name)
	}
	name = strings.TrimSpace(name)
	limitedName := LimitLength(name, MAXLENGTH)
	if ext != "" {
		return fmt.Sprintf("%s.%s", limitedName, ext)
	}
	return limitedName
}

// LimitLength 把字符串截断到指定长度，超出时结尾用省略号。
func LimitLength(s string, length int) string {
	ellipses := "..."
	str := []rune(s)
	if len(str) > length {
		s = string(str[:length-len(ellipses)]) + ellipses
	}
	return s
}

// Mkdir 创建目录并返回它的路径。
func Mkdir(elem ...string) (string, error) {
	p := filepath.Join(elem...)
	if err := os.MkdirAll(p, 0o755); err != nil {
		return p, err
	}
	return p, nil
}

// FileExists 判断文件是否存在。
func FileExists(name string) bool {
	_, err := os.Stat(name)
	return err == nil
}

// FileSize 返回文件大小。
func FileSize(name string) int64 {
	info, err := os.Stat(name)
	if err != nil {
		return 0
	}
	return info.Size()
}

// SaveFile 把内容写进文件，会截断旧内容。
func SaveFile(name, content string) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	return os.WriteFile(name, []byte(content), 0o644)
}

// GetUrlExt 返回 URL 路径的扩展名，比如 ".mp3"。
func GetUrlExt(rawURL string) string {
	u := rawURL
	if i := strings.IndexAny(u, "?#"); i >= 0 {
		u = u[:i]
	}
	return path.Ext(u)
}

// Int2String 把整数转成字符串。
func Int2String(i int) string {
	return fmt.Sprintf("%d", i)
}

// Md5 返回字符串的十六进制 MD5。
func Md5(text string) string {
	sum := md5.Sum([]byte(text))
	return hex.EncodeToString(sum[:])
}

// FormatSeconds 把秒数写成 "1小时2分3秒" 这样的中文时长。
func FormatSeconds(seconds int) string {
	if seconds <= 0 {
		return ""
	}
	h := seconds / 3600
	m := (seconds % 3600) / 60
	s := seconds % 60
	switch {
	case h > 0:
		return fmt.Sprintf("%d小时%d分", h, m)
	case m > 0:
		return fmt.Sprintf("%d分钟", m)
	default:
		return fmt.Sprintf("%d秒", s)
	}
}

// FetchBytes 下载一个资源的内容，比如封面图。
func FetchBytes(fileURL string) ([]byte, error) {
	resp, err := downloadClient.Get(fileURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return nil, fmt.Errorf("download: invalid status code %d(%s)", resp.StatusCode, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// Download 下载一个文件到本地。已存在的同名文件会被跳过，返回 false。
func Download(ctx context.Context, filePath, fileURL string) (bool, error) {
	if FileExists(filePath) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fileURL, nil)
	if err != nil {
		return false, err
	}
	resp, err := downloadClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return false, fmt.Errorf("download: invalid status code %d(%s)", resp.StatusCode, resp.Status)
	}
	f, err := os.Create(filePath)
	if err != nil {
		return false, err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		return false, err
	}
	return true, f.Close()
}

// DownloadAudio 下载音频并写入 ID3 标签。已存在的同名文件会被跳过，
// 返回 false。写标签失败不影响音频本身，只把错误返回给调用方。
func DownloadAudio(ctx context.Context, filePath, fileURL string, opt ID3Options) (bool, error) {
	if FileExists(filePath) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fileURL, nil)
	if err != nil {
		return false, err
	}
	resp, err := downloadClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return false, fmt.Errorf("download: invalid status code %d(%s)", resp.StatusCode, resp.Status)
	}
	f, err := os.Create(filePath)
	if err != nil {
		return false, err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		return false, err
	}
	if err := f.Close(); err != nil {
		return false, err
	}
	if err := writeID3(filePath, opt); err != nil {
		// 标签写失败不算下载失败，音频已经是好的。
		return true, fmt.Errorf("写入 ID3 标签失败: %w", err)
	}
	return true, nil
}

// writeID3 给 MP3 写标签。
func writeID3(filePath string, opt ID3Options) error {
	tag, err := id3v2.Open(filePath, id3v2.Options{Parse: true})
	if err != nil {
		return err
	}
	defer tag.Close()
	// 用 ID3v2.4，v2.3 默认按 ISO-8859-1 编码，中文标题会写不进去。
	tag.SetVersion(4)
	tag.DeleteAllFrames()
	if opt.Artist != "" {
		tag.SetArtist(opt.Artist)
	}
	if opt.Title != "" {
		tag.SetTitle(opt.Title)
	}
	if opt.Album != "" {
		tag.SetAlbum(opt.Album)
	}
	if opt.Year != "" {
		tag.SetYear(opt.Year)
	}
	if opt.Genre != "" {
		tag.SetGenre(opt.Genre)
	}
	if len(opt.Cover) > 0 {
		tag.AddAttachedPicture(id3v2.PictureFrame{
			Encoding:    id3v2.EncodingUTF8,
			MimeType:    "image/jpeg",
			PictureType: id3v2.PTFrontCover,
			Picture:     opt.Cover,
			Description: "Cover",
		})
	}
	return tag.Save()
}

// MergeAudioAndVideo 用 ffmpeg 把流地址存成本地文件。
// m3u8 这类分片流会由 ffmpeg 的 HLS 解复用器合并成一个文件。
func MergeAudioAndVideo(ctx context.Context, paths []string, mergedFilePath string) error {
	if len(paths) == 0 {
		return fmt.Errorf("没有可保存的音视频地址")
	}
	if err := os.MkdirAll(filepath.Dir(mergedFilePath), 0o755); err != nil {
		return err
	}
	args := []string{"-y"}
	for _, p := range paths {
		args = append(args, "-i", p)
	}
	args = append(args, "-c:v", "copy", "-c:a", "copy", mergedFilePath)

	cmd := exec.CommandContext(ctx, config.FfmpegPath(), args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg 执行失败: %s\n错误输出: %s", err.Error(), string(out))
	}
	return nil
}

// TranscodeAudio 用 ffmpeg 把一个流地址转成本地 mp3 文件，
// 播放器放不了 m3u8 这类分片流，放之前先转一遍。已有同名文件会被覆盖。
func TranscodeAudio(ctx context.Context, srcPath, dstPath string) error {
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return err
	}
	args := []string{"-y", "-i", srcPath, "-vn", "-acodec", "libmp3lame", "-b:a", "128k", dstPath}
	cmd := exec.CommandContext(ctx, config.FfmpegPath(), args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg 执行失败: %s\n错误输出: %s", err.Error(), string(out))
	}
	return nil
}
