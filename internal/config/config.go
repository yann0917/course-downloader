// Package config 保存应用的配置：接口密钥、下载目录、外部工具路径，
// 以及两个平台各自的登录令牌。
//
// 配置文件放在系统的用户数据目录（macOS 的 ~/Library/Application Support/…）。
// 令牌也放配置文件里，不走系统钥匙串：这里存的只是平台的会话令牌，
// 而钥匙串的访问授权跟着二进制签名走，开发时每重编一次就要重新授权一次，太烦。
package config

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"gopkg.in/yaml.v3"
)

// seedYAML 是第一次运行时写出来的默认配置。
// 这里不放真实的密钥和令牌：这个文件会编译进程序、也跟着仓库公开。
//
//go:embed seed.yaml
var seedYAML []byte

// CopyLiveConfig 把本机真实的配置文件拷到 dir，给真连上游的测试用：
// 真的密钥和令牌只在本机的配置里。本机还没有配置时返回错误。
func CopyLiveConfig(dir string) error {
	data, err := os.ReadFile(filepath.Join(DefaultDir(), "config.yaml"))
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "config.yaml"), data, 0o600)
}

// Platform 标识一个内容平台。
type Platform string

const (
	// FS 是樊登读书。
	FS Platform = "fs"
	// Vistopia 是看理想。
	Vistopia Platform = "vistopia"
)

// Config 是配置文件里的内容。
type Config struct {
	// AESKey 是樊登读书接口的 AES 密钥，长度 24 或 32。
	AESKey string `yaml:"aeskey"`
	// Ffmpeg 是 ffmpeg 可执行文件的路径，留空则从 PATH 里找。
	Ffmpeg string `yaml:"ffmpeg"`
	// Wkhtmltopdf 是 wkhtmltopdf 可执行文件或其安装目录，留空则 PDF 用内置引擎。
	Wkhtmltopdf string `yaml:"wkhtmltopdf"`
	// OutputDir 是下载目录，留空则用用户数据目录下的 output。
	OutputDir string `yaml:"outputdir"`
	// Theme 是显示模式：ThemeSystem 跟随系统（默认）、ThemeLight 浅色、ThemeDark 深色。
	// 留空也是跟随系统，老配置文件里没有这个键。
	Theme string `yaml:"theme"`
	// Tokens 保存两个平台的登录令牌。
	Tokens Tokens `yaml:"tokens"`
}

// 显示模式的取值。
const (
	// ThemeSystem 跟着系统的浅色/深色走。
	ThemeSystem = "system"
	// ThemeLight 固定浅色。
	ThemeLight = "light"
	// ThemeDark 固定深色。
	ThemeDark = "dark"
)

// Tokens 是两个平台各自的登录令牌。
type Tokens struct {
	FS       string `yaml:"fs"`
	Vistopia string `yaml:"vistopia"`
}

// mu 保护这里的全部状态。下面的函数分成两种：带 Locked 后缀的已经拿着锁，
// 调用它们的时候不能再拿一次。
var (
	mu     sync.Mutex
	conf   Config
	dir    string
	loaded bool
)

// tokenMu 保护令牌的内存缓存。
var (
	tokenMu    sync.Mutex
	tokenCache = map[Platform]string{}
)

// Dir 返回配置目录。
func Dir() string {
	mu.Lock()
	defer mu.Unlock()
	return dirLocked()
}

// appDirName 是应用在系统用户数据目录里的名字。
//
// 必须跟 mygo.json 里的 slug 一致，这样开发和打包出来的版本用的是同一个目录，
// 不会因为可执行文件的名字变了就把配置弄丢。
// mygo 只在打包的时候用 slug，运行时拿不到，
// 所以有 TestDirNameMatchesSlug 这个测试盯着两边别改岔了。
//
// 注意：配置文件不能放在应用自己的目录里。
// 打包出来是 .app，装到 /Applications 之后那个目录是只读的，
// 而且 macOS 还会重签名它，往里面写东西迟早出问题。
// 用户数据目录才是给应用写数据的地方。
const appDirName = "course-downloader"

// dirLocked 返回配置目录，调用时已经拿着锁。
func dirLocked() string {
	if dir != "" {
		return dir
	}
	dir = defaultDir()
	return dir
}

// defaultDir 算出默认的配置目录：系统的用户数据目录下面。
func defaultDir() string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return "."
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, appDirName)
}

// DefaultDir 返回默认的配置目录，不受 SetDir 的影响。
func DefaultDir() string {
	return defaultDir()
}

// File 返回配置文件路径。
func File() string {
	return filepath.Join(Dir(), "config.yaml")
}

// SetDir 设置配置目录。测试时用它把配置放到临时目录里。
func SetDir(d string) {
	mu.Lock()
	dir = d
	loaded = false
	mu.Unlock()
}

// Load 读取配置文件。文件不存在时创建一份空的。
func Load() error {
	mu.Lock()
	defer mu.Unlock()
	return loadLocked()
}

// loadLocked 读取配置文件，调用时已经拿着锁。
func loadLocked() error {
	loaded = true
	path := filepath.Join(dirLocked(), "config.yaml")
	// 目录里有密钥和令牌，只给本人读写。
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// 目录可能是之前就建好的，权限不对的话这里再收一次。
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		// 第一次运行：把内置的默认配置写出来。
		conf = Config{}
		if err := yaml.Unmarshal(seedYAML, &conf); err != nil {
			return fmt.Errorf("默认配置解析失败: %w", err)
		}
		return writeLocked()
	}
	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return fmt.Errorf("配置文件解析失败 %s: %w", path, err)
	}
	conf = c
	return nil
}

// Get 返回当前配置。
func Get() Config {
	mu.Lock()
	defer mu.Unlock()
	if !loaded {
		_ = loadLocked()
	}
	return conf
}

// Save 把当前配置写回磁盘。
func Save() error {
	mu.Lock()
	defer mu.Unlock()
	return writeLocked()
}

// writeLocked 把配置写回磁盘，调用时已经拿着锁。
func writeLocked() error {
	path := filepath.Join(dirLocked(), "config.yaml")
	// 目录里有密钥和令牌，只给本人读写。
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// 目录可能是之前就建好的，权限不对的话这里再收一次。
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}
	data, err := yaml.Marshal(conf)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// Token 返回某个平台保存的登录令牌。
// 结果记在内存里：界面上每一帧都会问一次，不该每次都去读文件。
func Token(p Platform) string {
	tokenMu.Lock()
	if v, ok := tokenCache[p]; ok {
		tokenMu.Unlock()
		return v
	}
	tokenMu.Unlock()

	v := readToken(p)
	tokenMu.Lock()
	tokenCache[p] = v
	tokenMu.Unlock()
	return v
}

// readToken 真的去读一次令牌。
func readToken(p Platform) string {
	c := Get()
	if p == FS {
		return c.Tokens.FS
	}
	return c.Tokens.Vistopia
}

// SetToken 保存某个平台的登录令牌。空字符串表示退出登录。
func SetToken(p Platform, token string) error {
	tokenMu.Lock()
	tokenCache[p] = token
	tokenMu.Unlock()

	mu.Lock()
	if p == FS {
		conf.Tokens.FS = token
	} else {
		conf.Tokens.Vistopia = token
	}
	mu.Unlock()
	return Save()
}

// SetOutputDir 保存下载目录。
func SetOutputDir(dir string) error {
	mu.Lock()
	conf.OutputDir = dir
	mu.Unlock()
	return Save()
}

// SetTheme 保存显示模式。只认 ThemeSystem、ThemeLight、ThemeDark。
func SetTheme(mode string) error {
	switch mode {
	case ThemeSystem, ThemeLight, ThemeDark:
	default:
		return fmt.Errorf("未知的显示模式 %q", mode)
	}
	mu.Lock()
	conf.Theme = mode
	mu.Unlock()
	return Save()
}

// ThemeOrSystem 返回生效的显示模式：空的和没见过的都按跟随系统算。
// 启动时拿它的值调 mygo.Theme.SetSource。
func ThemeOrSystem() string {
	c := Get()
	switch c.Theme {
	case ThemeLight, ThemeDark:
		return c.Theme
	}
	return ThemeSystem
}

// SetWkhtmltopdf 保存 wkhtmltopdf 路径。
func SetWkhtmltopdf(path string) error {
	mu.Lock()
	conf.Wkhtmltopdf = path
	mu.Unlock()
	return Save()
}

// SetAESKey 保存樊登读书的 AES 密钥。
func SetAESKey(key string) error {
	mu.Lock()
	conf.AESKey = key
	mu.Unlock()
	return Save()
}

// SetFfmpeg 保存 ffmpeg 可执行文件的路径。
func SetFfmpeg(path string) error {
	mu.Lock()
	conf.Ffmpeg = path
	mu.Unlock()
	return Save()
}

// DefaultOutputDir 返回默认下载目录。
//
// 下载的东西是用户自己的内容，要放在用户看得见的地方，
// 所以默认是系统的「下载」文件夹下面建一个应用自己的子目录。
// 不能放在应用自己的目录里：那在 macOS 上是隐藏的，
// 而且把应用装到 /Applications 之后它也不该往那儿写东西。
func DefaultOutputDir() string {
	base, err := mygo.App.Path(mygo.PathDownloads)
	if err != nil || base == "" {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return filepath.Join(Dir(), "output")
		}
		base = filepath.Join(home, "Downloads")
	}
	return filepath.Join(base, "课程下载器")
}

// OutputPath 返回实际生效的下载目录。
func OutputPath() string {
	c := Get()
	if strings.TrimSpace(c.OutputDir) == "" {
		return DefaultOutputDir()
	}
	return ResolveOutputDir(c.OutputDir)
}

// ResolveOutputDir 把用户填写的目录变成绝对路径，支持 ~/ 开头和相对路径。
func ResolveOutputDir(dir string) string {
	p := strings.TrimSpace(dir)
	switch {
	case p == "~":
		if home, err := os.UserHomeDir(); err == nil {
			p = home
		}
	case strings.HasPrefix(p, "~/"), strings.HasPrefix(p, `~\`):
		if home, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(home, p[2:])
		}
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(Dir(), p)
	}
	return filepath.Clean(p)
}

// WkhtmltopdfExe 是 wkhtmltopdf 在当前系统上的可执行文件名。
func WkhtmltopdfExe() string {
	if runtime.GOOS == "windows" {
		return "wkhtmltopdf.exe"
	}
	return "wkhtmltopdf"
}

// ResolveWkhtmltopdf 把用户填写的 wkhtmltopdf 路径变成可执行文件路径。
// 填的是目录时，在目录本身和它的 bin/ 下各找一次。
func ResolveWkhtmltopdf(configured string) string {
	if strings.TrimSpace(configured) == "" {
		return ""
	}
	p := ResolveOutputDir(configured)
	if info, err := os.Stat(p); err == nil && info.IsDir() {
		for _, sub := range []string{"", "bin"} {
			candidate := filepath.Join(p, sub, WkhtmltopdfExe())
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				return candidate
			}
		}
	}
	return filepath.Clean(p)
}

// DetectWkhtmltopdf 在常见位置找 wkhtmltopdf，只用于在设置里提示，不自动启用。
func DetectWkhtmltopdf() string {
	exe := WkhtmltopdfExe()
	if path, err := lookPath(exe); err == nil && path != "" {
		return path
	}
	candidates := []string{
		filepath.Join(Dir(), exe),
		"/usr/local/bin/" + exe,
		"/opt/homebrew/bin/" + exe,
		"/usr/bin/" + exe,
	}
	if runtime.GOOS == "windows" {
		candidates = append(candidates,
			filepath.Join(`C:\Program Files\wkhtmltopdf\bin`, exe),
			filepath.Join(`C:\Program Files (x86)\wkhtmltopdf\bin`, exe),
		)
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	return ""
}

// FfmpegPath 返回 ffmpeg 可执行文件路径。
func FfmpegPath() string {
	c := Get()
	if p := strings.TrimSpace(c.Ffmpeg); p != "" {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	if path, err := lookPath("ffmpeg"); err == nil {
		return path
	}
	return "ffmpeg"
}
