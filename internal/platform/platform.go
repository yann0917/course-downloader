// Package platform 定义两个内容平台共同的接口和数据模型。
//
// 樊登读书和看理想是两套完全不同的后端：接口地址、加密方式、数据结构
// 都不相同。这个包把它们的差异收敛到各自实现里，上层界面只面对同一套
// 类型，因此两个平台可以并排放在同一个窗口里切换。
package platform

import "context"

// Kind 标识一个内容平台。
type Kind string

const (
	// FS 是樊登读书。
	FS Kind = "fs"
	// Vistopia 是看理想。
	Vistopia Kind = "vistopia"
)

// PageSize 是列表一页取多少条。
// 平台的分页要跟它对齐，界面靠「一页满不满」判断还有没有下一页。
const PageSize = 15

// SubCategory 是一级分类下的子分类。
type SubCategory struct {
	// ID 是子分类的标识。
	ID string
	// Name 是子分类的名字。
	Name string
	// IDs 是这个子分类对应的分类 id 集合，请求列表时一起带上。
	IDs []int
}

// Year 是年份筛选项。
type Year struct {
	// ID 是年份，0 表示不限。
	ID int
	// Name 是显示的名字。
	Name string
}

// Category 是一级分类。樊登读书的「樊登讲书」「非凡精读」「李蕾讲经典」
// 「课程」和看理想的各个专栏都是这一层。
type Category struct {
	// ID 是分类标识：樊登读书是 businessType，看理想是 class_id。
	ID string
	// Name 是分类名字。
	Name string
	// Subs 是子分类。
	Subs []SubCategory
	// Years 是年份筛选项。
	Years []Year
}

// Item 是列表里的一条内容，一本书或一门课。
type Item struct {
	// ID 是内容标识。
	ID string
	// Title 是标题。
	Title string
	// Subtitle 是副标题。
	Subtitle string
	// Author 是作者或讲者。
	Author string
	// Cover 是封面图地址。
	Cover string
	// Summary 是简介。
	Summary string
	// Meta 是列表右下角的补充信息，比如「12节」「2024-03-01」。
	Meta string
	// Kind 是内容的种类，"book" 或 "course"。
	Kind string
}

// ChapterGroup 是一组章节。看理想按分辑分组，樊登读书的节目也归在一组。
type ChapterGroup struct {
	// ID 是分组标识。
	ID string
	// Title 是分组标题。
	Title string
}

// Chapter 是内容里的一节。
type Chapter struct {
	// ID 是章节标识。
	ID string
	// Title 是章节标题。
	Title string
	// Seq 是章节序号。
	Seq string
	// GroupID 是所属分组。
	GroupID string
	// Duration 是时长，秒。
	Duration int
	// Paid 表示这一节要会员或者要买才能拿到资源。
	Paid bool
	// PaidLabel 是 Paid 时显示的标签，比如「会员专享」。
	PaidLabel string
	// AudioURL 是这一节的音频地址，接口给什么就放什么，
	// 接口不给（比如要会员）就是空。
	AudioURL string
}

// Detail 是一条内容的详情。
type Detail struct {
	// Item 是列表里那条内容的摘要。
	Item
	// Chapters 是章节列表。
	Chapters []Chapter
	// Groups 是章节分组。
	Groups []ChapterGroup
	// RichText 是简介或解读文稿的 HTML。
	RichText string
	// RichTextTitle 是这段富文本的标题，比如「文字稿」。
	// 空的话就不单独显示这一段。
	RichTextTitle string
	// AudioURL 是整本内容直接播放的音频地址（书籍）。
	AudioURL string
	// CanAudio、CanVideo、CanDoc、CanMindmap 说明这个内容支持哪些下载。
	CanAudio   bool
	CanVideo   bool
	CanDoc     bool
	CanMindmap bool
	// AvailableFormats 是这条内容实际能下的格式标识。
	// 是详情接口给出来的，界面上按它显示可下的东西。
	AvailableFormats []string
	// NeedsVIP 表示这个内容要会员才能拿到全部资源，
	// 不是会员的话接口不会返回资源链接。
	NeedsVIP bool
}

// Format 是一种可下载的格式。
type Format struct {
	// ID 是格式标识，平台内部使用。
	ID string
	// Label 是显示的名字。
	Label string
	// OnlyChapter 表示这个格式只能按章节下载。
	OnlyChapter bool
}

// User 是登录用户。
type User struct {
	// Name 是昵称。
	Name string
	// Avatar 是头像地址。
	Avatar string
	// VIP 表示是不是会员。
	VIP bool
	// Phone 是手机号。
	Phone string
}

// 下载进度的阶段。
const (
	// StageStarted 表示任务开始。
	StageStarted = "started"
	// StageStep 表示正在处理第几个。
	StageStep = "progress"
	// StageFile 表示一个文件处理完了。
	StageFile = "file"
	// StageFinished 表示全部完成。
	StageFinished = "finished"
	// StageError 表示失败了。
	StageError = "error"
)

// Progress 是下载进度。
type Progress struct {
	// Stage 是进度阶段，取 Stage 开头的常量。
	Stage string
	// Title 是内容标题。
	Title string
	// Name 是当前章节的名字。
	Name string
	// Index 是当前第几个，从 1 开始。
	Index int
	// Total 一共多少个。
	Total int
	// Done 成功多少个。
	Done int
	// Failed 失败多少个。
	Failed int
	// Path 是刚写完的文件路径。
	Path string
	// Dir 是下载目录。
	Dir string
	// Message 是错误信息。
	Message string
	// Running 表示任务还在跑。
	Running bool
}

// ProgressFunc 上报下载进度。
type ProgressFunc func(Progress)

// Platform 是两个平台共同的接口。
type Platform interface {
	// ID 是平台标识。
	ID() Kind
	// Name 是平台显示的名字。
	Name() string
	// Accent 是平台的强调色，十六进制。
	Accent() string
	// LoggedIn 表示当前是否已登录。
	LoggedIn() bool
	// User 返回缓存的登录用户，没登录时返回零值。它不联网。
	User() User
	// FetchUser 去服务器取一次登录用户。慢，只能在后台线程里调。
	FetchUser() User
	// SendSMS 给手机号发验证码。
	SendSMS(phone string) error
	// Login 用手机号和验证码登录。
	Login(phone, code string) (User, error)
	// LoginByPassword 用手机号和密码登录。
	LoginByPassword(phone, password string) (User, error)
	// Logout 退出登录。
	Logout() error
	// Categories 返回一级分类。
	Categories() ([]Category, error)
	// Items 返回内容列表。categoryID 是分类标识，subs 是子分类 id，
	// year 是年份，0 表示不限；sort 是排序方式，1 最新 2 最热；page 从 1 开始。
	// hasMore 说还有没有下一页：樊登读书的接口是分页的，一页一页取；
	// 看理想的接口一次给全量，hasMore 永远是 false。
	// 要不要翻页由平台说了算，界面不猜。
	Items(categoryID string, subs []int, year int, sort int, page int) (items []Item, hasMore bool, err error)
	// Detail 返回一条内容的详情。
	Detail(id string) (*Detail, error)
	// Formats 返回这个内容可下载的格式。
	Formats(id string) []Format
	// Download 下载内容。format 是格式标识，chapterID 非空时只下载那一节。
	// p 用来上报进度，可以是 nil。
	Download(ctx context.Context, id string, format string, chapterID string, p ProgressFunc) error
}
