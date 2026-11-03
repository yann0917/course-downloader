package vistopia

import (
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/yann0917/course-downloader/internal/config"
	"github.com/yann0917/course-downloader/internal/platform"
)

// Platform 是看理想的实现。
type Platform struct {
	client *Client

	// listCache 是课程列表的缓存。
	// 看理想的接口一次返回整个专栏（per_page=9999），翻页参数不认：
	// 传 page=2 返回的还是同一份。所以只取一次，翻页在这里自己切，
	// 不然界面每次翻页都会把同一份再拼一遍，列表里全是重复的。
	listCacheMu sync.Mutex
	listCache   listCache

	// user 是缓存的登录用户，界面上每一帧都会问一次，不该每次都联网。
	mu   sync.Mutex
	user platform.User
}

// listCache 记住一次拿到的全量课程，按分类和排序区分。
type listCache struct {
	classID string
	sort    string
	items   []platform.Item
}

// New 创建一个看理想平台。
func New() *Platform {
	return &Platform{client: NewClient()}
}

// Client 返回底层接口客户端。
func (p *Platform) Client() *Client { return p.client }

// ID 是平台标识。
func (p *Platform) ID() platform.Kind { return platform.Vistopia }

// Name 是平台显示的名字。
func (p *Platform) Name() string { return "看理想" }

// Accent 是平台的强调色。
func (p *Platform) Accent() string { return "#a9754a" }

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
	info, err := p.client.GetUserProfile()
	if err != nil {
		return p.User()
	}
	u := platform.User{
		Name:   info.UserFile.Nickname,
		Avatar: info.UserFile.AvatarUrl,
		VIP:    isVip(info.VipType),
		Phone:  info.Phone,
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

// needsVip 判断这个内容是不是要会员才能拿到。
// 会员专享（is_vip_only）是只有会员能看；
// 会员免费（type=charge 且 is_vip_free）是会员不要钱，非会员得买。
func needsVip(typ, vipOnly, vipFree string) bool {
	return vipOnly == "1" || (typ == "charge" && vipFree == "1")
}

// paidLabel 是会员标志的显示文字。
func paidLabel(typ, vipOnly, vipFree string) string {
	if vipOnly == "1" {
		return "会员专享"
	}
	if typ == "charge" && vipFree == "1" {
		return "会员免费"
	}
	return "需会员"
}

// isVip 判断会员类型。
func isVip(vipType string) bool {
	return vipType != "" && vipType != "0" && vipType != "normal"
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
	if err := config.SetToken(config.Vistopia, resp.ApiToken); err != nil {
		return platform.User{}, err
	}
	u := platform.User{
		Name:   resp.UserFile.Nickname,
		Avatar: resp.UserFile.AvatarUrl,
		VIP:    isVip(resp.VipType),
		Phone:  resp.Phone,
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
	if err := config.SetToken(config.Vistopia, resp.ApiToken); err != nil {
		return platform.User{}, err
	}
	u := platform.User{
		Name:   resp.UserFile.Nickname,
		Avatar: resp.UserFile.AvatarUrl,
		VIP:    isVip(resp.VipType),
		Phone:  resp.Phone,
	}
	p.setUser(u)
	return u, nil
}

// Logout 退出登录。
func (p *Platform) Logout() error {
	p.setUser(platform.User{})
	return config.SetToken(config.Vistopia, "")
}

// Categories 返回所有专栏。
func (p *Platform) Categories() ([]platform.Category, error) {
	list, err := p.client.GetClassList()
	if err != nil {
		return nil, err
	}
	out := make([]platform.Category, 0, len(list))
	for _, c := range list {
		out = append(out, platform.Category{ID: c.ClassId, Name: c.Name})
	}
	return out, nil
}

// Items 返回一页课程。sort 是 1-上新，2-热门。
//
// 接口一次给全量（见 listCache 的注释），这里自己按页切。
func (p *Platform) Items(classID string, subs []int, year int, sort int, page int) ([]platform.Item, error) {
	sortStr := "1"
	if sort == 2 {
		sortStr = "2"
	}
	all, err := p.fullList(classID, sortStr)
	if err != nil {
		return nil, err
	}
	from := (page - 1) * platform.PageSize
	if from >= len(all) {
		// 翻完了，一页都切不出来。
		return nil, nil
	}
	to := from + platform.PageSize
	if to > len(all) {
		to = len(all)
	}
	// 拷一份出去，别让外面拿着缓存内部的切片改。
	out := make([]platform.Item, to-from)
	copy(out, all[from:to])
	return out, nil
}

// fullList 返回某个专栏的全量课程，拿过一次就用缓存。
func (p *Platform) fullList(classID, sortStr string) ([]platform.Item, error) {
	p.listCacheMu.Lock()
	defer p.listCacheMu.Unlock()
	if p.listCache.classID == classID && p.listCache.sort == sortStr && p.listCache.items != nil {
		return p.listCache.items, nil
	}
	list, err := p.client.GetContentList(classID, sortStr, 1)
	if err != nil {
		return nil, err
	}
	out := make([]platform.Item, 0, len(list.Data))
	for _, c := range list.Data {
		cover := c.SmallBackgroundImg
		if cover == "" {
			cover = c.BackgroundImg
		}
		out = append(out, platform.Item{
			ID:       c.ContentId,
			Title:    c.Title,
			Subtitle: c.Subtitle,
			Author:   c.Author,
			Cover:    cover,
			Summary:  c.Subtitle,
			Meta:     itemMeta(c),
			Kind:     "course",
		})
	}
	p.listCache = listCache{classID: classID, sort: sortStr, items: out}
	return out, nil
}

// itemMeta 把类型和价格写成一串显示信息。
func itemMeta(c Content) string {
	parts := make([]string, 0, 2)
	if c.MediaType == "1" {
		parts = append(parts, "音频")
	} else if c.MediaType == "2" {
		parts = append(parts, "视频")
	}
	switch c.SalePrice {
	case "0", "":
		parts = append(parts, "免费")
	default:
		parts = append(parts, "¥"+c.SalePrice)
	}
	return strings.Join(parts, " · ")
}

// Detail 返回一门课的详情。
func (p *Platform) Detail(id string) (*platform.Detail, error) {
	detail, err := p.client.GetContentDetail(id)
	if err != nil {
		return nil, err
	}
	cover := detail.SmallBackgroundImg
	if cover == "" {
		cover = detail.BackgroundImg
	}
	d := &platform.Detail{
		Item: platform.Item{
			ID:       id,
			Title:    detail.Title,
			Subtitle: detail.Subtitle,
			Author:   detail.Author,
			Cover:    cover,
			Summary:  detail.Subtitle,
			Meta:     itemMeta(detail),
			Kind:     "course",
		},
		RichText: detail.Subtitle,
		CanAudio: true,
		CanDoc:   true,
		// 看理想能下音频、Markdown 和 PDF。
		AvailableFormats: []string{formatAudio, formatDoc, formatPDF},
	}
	// 要会员的部分：会员专享，或者会员免费（会员不要钱，非会员得买）。
	// 没买过的话，不是会员接口不会返回资源链接。
	if needsVip(detail.Type, detail.IsVipOnly, detail.IsVipFree) && detail.IsPurchased != "1" {
		d.NeedsVIP = true
	}
	// 分辑标题来自课程详情里的 catalog，章节按 catalog_id 归组。
	titles := map[string]string{}
	for _, cat := range detail.Catalog {
		titles[cat.CatalogId] = cat.CatalogTitle
	}
	list, err := p.client.GetArticleList(id)
	if err != nil {
		return d, nil
	}
	groups := map[string]bool{}
	for _, a := range list.ArticleList {
		ch := platform.Chapter{
			ID:        a.ArticleId,
			Title:     a.Title,
			Seq:       a.SortNumber,
			Duration:  parseSeconds(a.Duration),
			Paid:      needsVip(a.Type, a.IsVipOnly, a.IsVipFree) && a.IsPurchased != "1",
			PaidLabel: paidLabel(a.Type, a.IsVipOnly, a.IsVipFree),
		}
		if a.CatalogId != "" {
			ch.GroupID = a.CatalogId
			if title, ok := titles[a.CatalogId]; ok {
				ch.GroupID = title
			}
		} else {
			ch.GroupID = "全部章节"
		}
		if !groups[ch.GroupID] {
			groups[ch.GroupID] = true
			d.Groups = append(d.Groups, platform.ChapterGroup{ID: ch.GroupID, Title: ch.GroupID})
		}
		d.Chapters = append(d.Chapters, ch)
	}
	return d, nil
}

// Formats 返回可下载的格式。
func (p *Platform) Formats(id string) []platform.Format {
	return []platform.Format{
		{ID: formatAudio, Label: "MP3 音频"},
		{ID: formatDoc, Label: "Markdown 文档"},
		{ID: formatPDF, Label: "PDF 文档"},
	}
}

// parseSeconds 把上游的秒数字符串转成整数。
func parseSeconds(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return n
}

// parseInt 把字符串转成整数，出错时返回 0。
func parseInt(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return n
}

// fmtCount 把数字写成带单位的字符串。
func fmtCount(n int) string {
	if n >= 10000 {
		return fmt.Sprintf("%.1f万", float64(n)/10000)
	}
	return strconv.Itoa(n)
}
