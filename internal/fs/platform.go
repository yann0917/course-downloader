package fs

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/yann0917/course-downloader/internal/config"
	"github.com/yann0917/course-downloader/internal/platform"
)

// Platform 是樊登读书的实现。
type Platform struct {
	client *Client

	// user 是缓存的登录用户，界面上每一帧都会问一次，不该每次都联网。
	mu   sync.Mutex
	user platform.User
}

// New 创建一个樊登读书平台。
func New() *Platform {
	return &Platform{client: NewClient()}
}

// Client 返回底层接口客户端。
func (p *Platform) Client() *Client { return p.client }

// ID 是平台标识。
func (p *Platform) ID() platform.Kind { return platform.FS }

// Name 是平台显示的名字。
func (p *Platform) Name() string { return "樊登读书" }

// Accent 是平台的强调色。
func (p *Platform) Accent() string { return "#c0392b" }

// LoggedIn 表示当前是否已登录。
func (p *Platform) LoggedIn() bool { return p.client.Token() != "" }

// User 返回缓存的登录用户。
func (p *Platform) User() platform.User {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.user
}

// FetchUser 去服务器取一次登录用户。慢，只能在后台线程里调。
func (p *Platform) FetchUser() platform.User {
	if !p.LoggedIn() {
		p.setUser(platform.User{})
		return platform.User{}
	}
	info, err := p.client.GetUserInfo()
	if err != nil {
		return p.User()
	}
	u := platform.User{
		Name:   info.Username,
		Avatar: info.AvatarUrl,
		VIP:    info.IsVip,
		Phone:  info.Mobile,
	}
	p.setUser(u)
	return u
}

// setUser 记下登录用户。
func (p *Platform) setUser(u platform.User) {
	p.mu.Lock()
	p.user = u
	p.mu.Unlock()
}

// SendSMS 给手机号发验证码。
func (p *Platform) SendSMS(phone string) error {
	return p.client.SmsCode(phone)
}

// Login 用手机号和验证码登录。
func (p *Platform) Login(phone, code string) (platform.User, error) {
	resp, err := p.client.LoginByPhone(phone, code)
	if err != nil {
		return platform.User{}, err
	}
	if err := config.SetToken(config.FS, resp.Token); err != nil {
		return platform.User{}, err
	}
	u := platform.User{
		Name:   resp.Username,
		Avatar: resp.AvatarUrl,
	}
	p.setUser(u)
	return u, nil
}

// LoginByPassword 用手机号和密码登录。
func (p *Platform) LoginByPassword(phone, password string) (platform.User, error) {
	resp, err := p.client.LoginByPassword(phone, password)
	if err != nil {
		return platform.User{}, err
	}
	if err := config.SetToken(config.FS, resp.Token); err != nil {
		return platform.User{}, err
	}
	u := platform.User{
		Name:   resp.Username,
		Avatar: resp.AvatarUrl,
	}
	p.setUser(u)
	return u, nil
}

// Logout 退出登录。
func (p *Platform) Logout() error {
	p.setUser(platform.User{})
	return config.SetToken(config.FS, "")
}

// Categories 返回全部分类。
func (p *Platform) Categories() ([]platform.Category, error) {
	list, err := p.client.BookClassify()
	if err != nil {
		return nil, err
	}
	out := make([]platform.Category, 0, len(list))
	for _, c := range list {
		cat := platform.Category{
			ID:   strconv.Itoa(c.BusinessType),
			Name: c.BusinessName,
		}
		for _, sub := range c.Cates {
			cat.Subs = append(cat.Subs, platform.SubCategory{
				ID:   strconv.Itoa(sub.Id),
				Name: sub.Name,
				IDs:  sub.CateIds,
			})
		}
		for _, y := range c.Years {
			cat.Years = append(cat.Years, platform.Year{ID: y.Year, Name: y.YearName})
		}
		out = append(out, cat)
	}
	return out, nil
}

// Items 返回一页内容。businessType 是 4 时返回课程，其余返回书籍。
// 接口是分页的，一页满不满就是还有没有下一页。
func (p *Platform) Items(categoryID string, subs []int, year int, sort int, page int) ([]platform.Item, bool, error) {
	bt, err := strconv.Atoi(categoryID)
	if err != nil {
		return nil, false, fmt.Errorf("分类标识无效: %s", categoryID)
	}
	if bt == businessTypeCourse {
		return p.courseItems(subs, sort, page)
	}
	return p.bookItems(bt, subs, year, sort, page)
}

func (p *Platform) bookItems(bt int, subs []int, year int, sort int, page int) ([]platform.Item, bool, error) {
	if sort == 0 {
		sort = 1
	}
	list, err := p.client.ClassifyBookList(ClassifyBookParam{
		SortType:     sort,
		BusinessType: bt,
		PageNo:       page,
		PageSize:     platform.PageSize,
		ClassifyIds:  subs,
		PublishYear:  year,
	})
	if err != nil {
		return nil, false, err
	}
	out := make([]platform.Item, 0, len(list))
	for _, b := range list {
		out = append(out, platform.Item{
			ID:      bookID(b.BookId),
			Title:   b.Title,
			Author:  b.SpeakerName,
			Cover:   b.CoverImg,
			Summary: b.Summary,
			Meta:    formatTime(b.PublishTime),
			Kind:    "book",
		})
	}
	return out, len(out) >= platform.PageSize, nil
}

func (p *Platform) courseItems(subs []int, sort int, page int) ([]platform.Item, bool, error) {
	if sort == 0 {
		sort = 1
	}
	list, err := p.client.CourseList(CourseListParam{
		SortType:     sort,
		Platform:     3,
		BusinessZone: 2,
		ClassifyIds:  subs,
		Page:         CoursePage{PageNo: page, PageSize: platform.PageSize},
	})
	if err != nil {
		return nil, false, err
	}
	out := make([]platform.Item, 0, len(list))
	for _, c := range list {
		meta := fmt.Sprintf("%d节", c.TotalPublishNo)
		if c.PlayCount > 0 {
			meta += " · " + formatCount(c.PlayCount) + "次播放"
		}
		out = append(out, platform.Item{
			ID:      courseID(c.CourseId),
			Title:   c.Title,
			Author:  c.SpeakerName,
			Cover:   c.PicUrl,
			Summary: c.Introduct,
			Meta:    meta,
			Kind:    "course",
		})
	}
	return out, len(out) >= platform.PageSize, nil
}

// Detail 返回一条内容的详情。
func (p *Platform) Detail(id string) (*platform.Detail, error) {
	kind, raw, err := splitID(id)
	if err != nil {
		return nil, err
	}
	if kind == "course" {
		return p.courseDetail(raw)
	}
	return p.bookDetail(raw)
}

func (p *Platform) bookDetail(bookId int) (*platform.Detail, error) {
	content, err := p.client.BookContent(bookId)
	if err != nil {
		return nil, err
	}
	d := &platform.Detail{
		Item: platform.Item{
			ID:      bookID(bookId),
			Title:   content.BookInfo.Title,
			Author:  content.BookInfo.SpeakerName,
			Cover:   content.BookInfo.CoverImg,
			Summary: content.BookInfo.Summary,
			Meta:    formatTime(content.BookInfo.PublishTime),
			Kind:    "book",
		},
		AudioURL:   content.AudioInfo.MediaUrl,
		CanAudio:   content.AudioInfo.MediaUrl != "",
		CanVideo:   content.VideoInfo.MediaUrl != "",
		CanDoc:     hasModule(content, "articles"),
		CanMindmap: hasModule(content, "think"),
	}
	// 解读文稿是富文本，详情页要显示。
	if fragment := moduleFragment(content, "articles"); fragment > 0 {
		if module, err := p.client.BookModuleContent(bookId, fragment); err == nil {
			d.RichText = module.Content
			d.RichTextTitle = "文字稿"
		}
	}
	// 能下什么格式，是详情接口给的。
	if d.CanAudio {
		d.AvailableFormats = append(d.AvailableFormats, formatAudio)
	}
	if d.CanVideo {
		d.AvailableFormats = append(d.AvailableFormats, formatVideo)
	}
	if d.CanDoc {
		d.AvailableFormats = append(d.AvailableFormats, formatDoc)
	}
	if d.CanMindmap {
		d.AvailableFormats = append(d.AvailableFormats, formatMindmap)
	}
	return d, nil
}

func (p *Platform) courseDetail(courseId int) (*platform.Detail, error) {
	info, err := p.client.CourseInfo(courseId)
	if err != nil {
		return nil, err
	}
	d := &platform.Detail{
		Item: platform.Item{
			ID:       courseID(courseId),
			Title:    info.Title,
			Subtitle: info.SubTitle,
			Author:   info.Author,
			Cover:    info.AlbumCoverUrl,
			Summary:  info.AuthorIntro,
			Meta:     fmt.Sprintf("%d节", info.TotalPublishNo),
			Kind:     "course",
		},
		RichText: info.ImageText,
		CanAudio: true,
		CanVideo: true,
	}
	d.AvailableFormats = append(d.AvailableFormats, formatAudio, formatVideo)
	programs, err := p.client.ProgramList(programListParam{
		Page:     ProgramPage{PageNo: 1, PageSize: 1000},
		CourseId: courseId,
	})
	if err != nil {
		return nil, err
	}
	groups := map[string]bool{}
	for _, p := range programs {
		ch := platform.Chapter{
			ID:        strconv.Itoa(p.Id),
			Title:     p.Title,
			Seq:       p.Seq,
			Duration:  p.Duration,
			AudioURL:  p.AudioUrl,
			Paid:      !p.Free && !p.Unlock,
			PaidLabel: "需解锁",
		}
		if p.ChapterInfo != nil && p.ChapterInfo.ChapterName != "" {
			ch.GroupID = p.ChapterInfo.ChapterName
			ch.Seq = fmt.Sprintf("%d-%s", p.ChapterInfo.ChapterSeq, p.Seq)
			if !groups[ch.GroupID] {
				groups[ch.GroupID] = true
				d.Groups = append(d.Groups, platform.ChapterGroup{ID: ch.GroupID, Title: ch.GroupID})
			}
		}
		d.Chapters = append(d.Chapters, ch)
	}
	return d, nil
}

// Formats 返回这个内容可下载的格式。
func (p *Platform) Formats(id string) []platform.Format {
	kind, _, err := splitID(id)
	if err != nil {
		return nil
	}
	if kind == "course" {
		return []platform.Format{
			{ID: formatAudio, Label: "MP3 音频"},
			{ID: formatVideo, Label: "MP4 视频"},
		}
	}
	return []platform.Format{
		{ID: formatAudio, Label: "MP3 音频"},
		{ID: formatVideo, Label: "MP4 视频"},
		{ID: formatDoc, Label: "Markdown 文稿"},
		{ID: formatPDF, Label: "PDF 文稿"},
		{ID: formatMindmap, Label: "思维导图"},
	}
}

// 内容的标识带上前缀，书籍和课程的取数方式不同。
func bookID(id int) string   { return "book:" + strconv.Itoa(id) }
func courseID(id int) string { return "course:" + strconv.Itoa(id) }

// splitID 把 "book:123" 拆成种类和数字。
func splitID(id string) (kind string, num int, err error) {
	k, raw, found := strings.Cut(id, ":")
	if !found {
		return "", 0, fmt.Errorf("内容标识无效: %s", id)
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return "", 0, fmt.Errorf("内容标识无效: %s", id)
	}
	return k, n, nil
}

// hasModule 判断书里有没有某个模块。
func hasModule(content BookContent, code string) bool {
	return moduleFragment(content, code) > 0
}

// moduleFragment 找出某个模块的 fragmentId。
func moduleFragment(content BookContent, code string) int {
	for _, a := range content.Articles {
		if a.ModuleCode == code {
			return a.FragmentId
		}
	}
	return 0
}

// formatTime 把毫秒时间戳写成日期。
func formatTime(ms int64) string {
	if ms <= 0 {
		return ""
	}
	return time.UnixMilli(ms).Format("2006-01-02")
}

// formatCount 把播放次数写成「1.2万」。
func formatCount(n int) string {
	if n >= 10000 {
		return fmt.Sprintf("%.1f万", float64(n)/10000)
	}
	return strconv.Itoa(n)
}
