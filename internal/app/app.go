// Package app 是原生界面：一个窗口里并排放着樊登读书和看理想，
// 左边是侧边栏切换平台和分类，右边是内容列表和详情。
package app

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/fs"
	"github.com/yann0917/course-downloader/internal/jobs"
	"github.com/yann0917/course-downloader/internal/platform"
	"github.com/yann0917/course-downloader/internal/vistopia"
)

// pageSize 是每页取多少条内容。
const pageSize = 15

// 主区域显示哪一块。
const (
	sectionLibrary   = "library"
	sectionDownloads = "downloads"
	sectionSettings  = "settings"
)

// App 是整个应用的状态。
type App struct {
	win *mygo.Window

	platforms []platform.Platform
	active    int
	jobs      *jobs.Manager
	images    *imageCache

	// sideSel 是侧边栏选中的项。
	sideSel string
	// section 是主区域显示的页面。
	section string

	// 当前的浏览状态，两个平台各用各的。
	states map[platform.Kind]*browseState

	// 列表与详情。
	listState     ui.ListState
	selectedRow   int
	detail        *platform.Detail
	detailID      string
	detailLoading bool

	// 登录弹窗。
	loginOpen     bool
	loginMode     int
	loginPhone    string
	loginCode     string
	loginPassword string
	loginErr      string
	loginBusy     bool
	smsUntil      time.Time

	// 设置弹窗。
	settingsOpen   bool
	settingsLoaded bool
	outDir         string
	wkPath         string
	aesKey         string
	ffmpegPath     string
	settingsMsg    string

	// 下载弹窗。
	downloadOpen    bool
	downloadTarget  string
	downloadTitle   string
	downloadFormat  string
	downloadChapter string
}

// browseState 是一个平台的浏览状态：分类、筛选、列表。
type browseState struct {
	cats    []platform.Category
	catID   string
	subID   string
	year    int
	sort    int
	items   []platform.Item
	page    int
	hasMore bool
	loading bool
	err     string
	query   string
}

// New 创建应用。两个平台的账号是分开的，各自保存自己的登录状态。
func New() *App {
	a := &App{
		platforms: []platform.Platform{fs.New(), vistopia.New()},
		jobs:      jobs.New(),
		images:    newImageCache(),
		section:   sectionLibrary,
		states:    map[platform.Kind]*browseState{},
	}
	for _, p := range a.platforms {
		a.states[p.ID()] = &browseState{page: 1}
	}
	a.sideSel = "platform:" + string(a.platform().ID())
	return a
}

// SetWindow 记住窗口，界面刷新和数据回传都要用它。
func (a *App) SetWindow(win *mygo.Window) {
	a.win = win
	a.jobs.SetNotify(func() {
		a.update(func() {})
	})
	a.images.SetNotify(func() {
		a.update(func() {})
	})
}

// View 返回窗口要显示的界面。
func (a *App) View() *ui.Content {
	return ui.View(a.view)
}

// ViewFunc 返回构建界面的函数，测试用它跑视图。
func (a *App) ViewFunc() func(c *ui.Context) {
	return a.view
}

// Start 取第一个平台的分类，界面从这里开始有东西。
func (a *App) Start() {
	a.loadCategories()
	for _, p := range a.platforms {
		a.refreshUser(p)
	}
}

// refreshUser 在后台取一次用户资料，取到了再刷新界面。
func (a *App) refreshUser(p platform.Platform) {
	if !p.LoggedIn() {
		return
	}
	go func() {
		p.FetchUser()
		a.update(func() {})
	}()
}

// platform 返回当前平台的实现。
func (a *App) platform() platform.Platform {
	if a.active < 0 || a.active >= len(a.platforms) {
		return a.platforms[0]
	}
	return a.platforms[a.active]
}

// state 返回当前平台的浏览状态。
func (a *App) state() *browseState {
	return a.states[a.platform().ID()]
}

// update 在主线程上跑一段代码并重画窗口。窗口已经关掉时什么也不做。
func (a *App) update(fn func()) {
	if a.win == nil {
		return
	}
	defer func() {
		_ = recover()
	}()
	a.win.Update(fn)
}

// view 是窗口的界面，每一帧都重新构建。
//
// 注意 Fill 和 FillWidth 的区别：Fill 把元素撑到父容器的整个内容框，
// 顶栏和筛选条只能用 FillWidth（占满宽度，高度按内容来），
// 否则它们会把整列的高度吃光，下面的列表就被挤成 0。
func (a *App) view(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		a.sidebar(c)
		ui.Column(c).Grow(1).MinWidth(0).FillHeight().Children(func() {
			a.topBar(c)
			ui.Divider(c).Background(t.Border)
			switch a.section {
			case sectionDownloads:
				a.downloadsView(c)
			case sectionSettings:
				a.settingsView(c)
			default:
				a.libraryView(c)
			}
		})
	})
	a.loginModal(c)
	a.downloadModal(c)
}

// sidebar 是左边的导航：平台、分类，还有下载任务和设置。
func (a *App) sidebar(c *ui.Context) {
	sb := ui.Sidebar(c, &a.sideSel, func() {
		ui.SidebarSection(c, "平台", nil, func() {
			for _, p := range a.platforms {
				ui.SidebarItem(c, "platform:"+string(p.ID()), platformIcon(string(p.ID())), p.Name())
			}
		})
		ui.SidebarSection(c, "分类", nil, func() {
			st := a.state()
			for _, cat := range st.cats {
				ui.SidebarItem(c, "cat:"+cat.ID, nil, cat.Name)
			}
		})
		ui.SidebarSection(c, "其他", nil, func() {
			ui.SidebarItem(c, "nav:"+sectionDownloads, iconDownload, "下载任务")
			ui.SidebarItem(c, "nav:"+sectionSettings, iconSettings, "设置")
		})
	}).Width(210).FillHeight()

	if sb.Changed() {
		a.onSidebarChanged()
	}
}

// onSidebarChanged 处理侧边栏的选择变化。
func (a *App) onSidebarChanged() {
	switch {
	case strings.HasPrefix(a.sideSel, "platform:"):
		kind := platform.Kind(strings.TrimPrefix(a.sideSel, "platform:"))
		for i, p := range a.platforms {
			if p.ID() == kind {
				a.active = i
			}
		}
		a.section = sectionLibrary
		a.detail = nil
		a.detailID = ""
		st := a.state()
		if st.catID == "" && len(st.cats) > 0 {
			st.catID = st.cats[0].ID
		}
		a.sideSel = "cat:" + st.catID
		a.loadCategories()
		a.refreshUser(a.platform())
	case strings.HasPrefix(a.sideSel, "cat:"):
		catID := strings.TrimPrefix(a.sideSel, "cat:")
		a.section = sectionLibrary
		a.detail = nil
		a.detailID = ""
		st := a.state()
		if st.catID != catID {
			st.catID = catID
			st.subID = ""
			st.year = 0
			st.items = nil
			st.page = 1
			st.hasMore = true
		}
		a.loadItems(true)
	case strings.HasPrefix(a.sideSel, "nav:"):
		a.section = strings.TrimPrefix(a.sideSel, "nav:")
	}
}

// topBar 是顶栏：平台名、搜索、账号。
func (a *App) topBar(c *ui.Context) {
	p := a.platform()
	st := a.state()
	// FillWidth 而不是 Fill：顶栏只占满宽度，高度按内容来，
	// 用 Fill 会把整列的高度吃光，下面的内容就没地方了。
	ui.Row(c).FillWidth().Padding(10, 16).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Icon(c, platformIcon(string(p.ID()))).TextColor(ui.Hex(p.Accent())).FontSize(20)
		ui.Text(c, p.Name()).FontSize(17).Bold().TextColor(ui.Hex(p.Accent()))
		ui.Spacer(c)
		if a.section == sectionLibrary {
			if ui.SearchField(c, &st.query).Width(260).Changed() {
				a.listState.Selected = nil
				a.detail = nil
				a.detailID = ""
			}
		}
		if p.LoggedIn() {
			user := p.User()
			name := user.Name
			if name == "" {
				name = "已登录"
			}
			ui.MenuButton(c, name, func(m *ui.Menu) {
				if m.Item("退出登录").Chosen() {
					_ = p.Logout()
					a.update(func() { a.detail = nil; a.detailID = "" })
				}
			})
		} else if ui.PrimaryButton(c, "登录").Clicked() {
			a.loginOpen = true
			a.loginErr = ""
		}
	})
}

// loadCategories 取当前平台的分类。
func (a *App) loadCategories() {
	p := a.platform()
	st := a.state()
	st.loading = true
	st.err = ""
	go func() {
		cats, err := p.Categories()
		a.update(func() {
			st.loading = false
			if err != nil {
				st.err = err.Error()
				return
			}
			st.cats = cats
			if st.catID == "" && len(cats) > 0 {
				st.catID = cats[0].ID
				a.sideSel = "cat:" + st.catID
			}
			a.loadItems(true)
		})
	}()
}

// loadItems 取一页内容。reset 为真时替换列表，否则接着往后加。
func (a *App) loadItems(reset bool) {
	p := a.platform()
	st := a.state()
	if st.catID == "" {
		return
	}
	if st.loading {
		return
	}
	st.loading = true
	st.err = ""
	catID := st.catID
	subs := a.currentSubs()
	year := st.year
	sort := st.sort
	page := 1
	if !reset {
		page = st.page
	}
	go func() {
		items, err := p.Items(catID, subs, year, sort, page)
		a.update(func() {
			st.loading = false
			if err != nil {
				st.err = err.Error()
				return
			}
			if reset {
				st.items = items
				st.page = 2
				a.listState.Selected = nil
				a.detail = nil
				a.detailID = ""
			} else {
				st.items = append(st.items, items...)
				st.page++
			}
			st.hasMore = len(items) >= pageSize
		})
	}()
}

// currentSubs 返回当前选中的子分类的 id 集合。
func (a *App) currentSubs() []int {
	st := a.state()
	if st.subID == "" {
		return nil
	}
	for _, cat := range st.cats {
		if cat.ID != st.catID {
			continue
		}
		for _, sub := range cat.Subs {
			if sub.ID == st.subID {
				return sub.IDs
			}
		}
	}
	return nil
}

// currentCat 返回当前分类。
func (a *App) currentCat() (platform.Category, bool) {
	st := a.state()
	for _, cat := range st.cats {
		if cat.ID == st.catID {
			return cat, true
		}
	}
	return platform.Category{}, false
}

// filteredItems 返回按搜索词过滤后的内容。
func (a *App) filteredItems() []platform.Item {
	st := a.state()
	q := strings.TrimSpace(strings.ToLower(st.query))
	if q == "" {
		return st.items
	}
	out := make([]platform.Item, 0, len(st.items))
	for _, it := range st.items {
		hay := strings.ToLower(it.Title + " " + it.Author + " " + it.Summary + " " + it.Subtitle)
		if strings.Contains(hay, q) {
			out = append(out, it)
		}
	}
	return out
}

// setSort 切换排序方式。
func (a *App) setSort(sort int) {
	st := a.state()
	if st.sort == sort {
		return
	}
	st.sort = sort
	a.loadItems(true)
}

// openDownload 打开下载弹窗。
func (a *App) openDownload(id, title string) {
	p := a.platform()
	if !p.LoggedIn() {
		a.loginOpen = true
		a.loginErr = "下载前请先登录"
		return
	}
	formats := p.Formats(id)
	if len(formats) == 0 {
		return
	}
	a.downloadTarget = id
	a.downloadTitle = title
	a.downloadFormat = formats[0].ID
	a.downloadChapter = ""
	a.downloadOpen = true
}

// startDownload 按选中的格式开始下载。
func (a *App) startDownload() {
	p := a.platform()
	title := a.downloadTitle
	if a.downloadChapter != "" {
		title = a.downloadTitle + " · 单节"
	}
	if _, err := a.jobs.Start(p, a.downloadTarget, a.downloadFormat, a.downloadChapter, title); err != nil {
		return
	}
	a.downloadOpen = false
	a.downloadChapter = ""
	a.section = sectionDownloads
	a.sideSel = "nav:" + sectionDownloads
}

// openPath 用系统默认程序打开一个文件或目录。
func (a *App) openPath(path string) {
	if path == "" {
		return
	}
	go func() {
		if err := mygo.Shell.OpenPath(path); err != nil {
			a.update(func() {})
		}
	}()
}

// fmtCount 把播放次数写成「1.2万」。
func fmtCount(n int) string {
	if n >= 10000 {
		return fmt.Sprintf("%.1f万", float64(n)/10000)
	}
	return strconv.Itoa(n)
}
