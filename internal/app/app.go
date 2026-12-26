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
	"github.com/egoist/mygo/ui/markdown"

	"github.com/yann0917/course-downloader/internal/config"
	"github.com/yann0917/course-downloader/internal/fs"
	"github.com/yann0917/course-downloader/internal/jobs"
	"github.com/yann0917/course-downloader/internal/platform"
	"github.com/yann0917/course-downloader/internal/player"
	"github.com/yann0917/course-downloader/internal/vistopia"
)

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
	player    *player.Manager

	// 底部播放条的进度滑块，0 到 1。
	scrub float64
	// scrubHeld 是用户正拖着进度滑块，期间不拿播放位置盖掉它。
	scrubHeld bool

	// 连播列表：从详情页点播放时，能放的节按顺序排成一队，
	// 上一条/下一条在队里切，一条放完自动接下一条。
	queue    []player.Track
	queuePos int

	// 底部播放条的音量滑块，0 到 1；静音前的音量记着，取消静音时换回来。
	volume           float64
	volumeBeforeMute float64

	// sideSel 是侧边栏选中的项。
	sideSel string
	// section 是主区域显示的页面。
	section string

	// 当前的浏览状态，两个平台各用各的。
	states map[platform.Kind]*browseState

	// listSeq 和 detailSeq 是请求的序号。
	// 取数据是异步的，先发出去的不一定先回来，
	// 只有序号最新的那个结果才算数，不然旧的结果会把新的盖掉。
	listSeq   int
	detailSeq int

	// 视图模式：0 是网格，1 是列表。
	viewMode int

	// 列表、网格与详情。
	listState     ui.ListState
	gridState     ui.GridState
	selectedRow   int
	selectedItem  int
	detail        *platform.Detail
	detailID      string
	detailErr     string
	detailLoading bool
	// detailMD 是当前详情的文字稿，转成 Markdown 之后的样子。
	detailMD string
	// mdOpts 是文字稿的渲染选项，解析过的内容缓存在里面。
	mdOpts markdown.Options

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
	// themeMode 是生效的显示模式，themeIdx 是设置页分段控件绑的下标。
	themeMode   string
	themeIdx    int
	outDir      string
	wkPath      string
	aesKey      string
	ffmpegPath  string
	settingsMsg string

	// 下载弹窗。
	downloadOpen    bool
	downloadTarget  string
	downloadTitle   string
	downloadFormat  string
	downloadChapter string

	// 更新提示。
	upd updateState
}

// browseState 是一个平台的浏览状态：分类、筛选、列表。
type browseState struct {
	cats  []platform.Category
	catID string
	subID string
	year  int
	// yearLabel 是年份下拉框绑定的值，跟 year 对应。
	yearLabel string
	sortIdx   int
	items     []platform.Item
	page      int
	hasMore   bool
	loading   bool
	err       string
	query     string
}

// sortValue 把界面上的排序下标转成接口用的值：1 最新，2 最热。
func (st *browseState) sortValue() int {
	return st.sortIdx + 1
}

// New 创建应用。两个平台的账号是分开的，各自保存自己的登录状态。
func New() *App {
	a := &App{
		platforms: []platform.Platform{fs.New(), vistopia.New()},
		jobs:      jobs.New(),
		images:    newImageCache(),
		player:    player.New(),
		section:   sectionLibrary,
		states:    map[platform.Kind]*browseState{},
	}
	for _, p := range a.platforms {
		a.states[p.ID()] = &browseState{page: 1}
	}
	a.selectedItem = -1
	a.selectedRow = -1
	// 列表和网格的选中项一直指着这两个值。mygo 里 Selected 为 nil 的意思是
	// 「这个列表不响应选择」，不是「没选中」；没选中写 -1，指针别置空。
	a.listState.Selected = &a.selectedRow
	a.gridState.Selected = &a.selectedItem
	a.sideSel = "platform:" + string(a.platform().ID())
	a.volume = 1
	a.volumeBeforeMute = 1
	// 显示模式在配置里，配置在 main 里已经读过；
	// 没配就是空，appTheme 按跟随系统处理。
	a.themeMode = config.Get().Theme
	// 一条自然放完就接队里的下一条；没有下一条就停在暂停上。
	a.player.SetOnTrackEnd(func() {
		a.update(func() { a.playQueueStep(1) })
	})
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
	a.player.SetNotify(func() {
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

// Start 取第一个平台的分类，界面从这里开始有东西；
// 再过一小会儿在后台看看有没有新版本。
func (a *App) Start() {
	a.loadCategories()
	for _, p := range a.platforms {
		a.refreshUser(p)
	}
	a.scheduleUpdateCheck()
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
		// 还没有窗口（测试里就是���样），直接把回调跑了，
		// 不然异步取回来的数据就丢了。
		fn()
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
// 工具栏和筛选条只能用 FillWidth（占满宽度，高度按内容来），
// 否则它们会把整列的高度吃光，下面的内容就被挤成 0。
func (a *App) view(c *ui.Context) {
	// 主题按设置的显示模式来：浅色、深色，或者跟着桌面走。
	c.SetTheme(a.appTheme(c))
	t := c.Theme()

	// Grow(1) 而不是 Fill：Fill 把父容器的整个内容框都占住，内容一高
	// （课程网格铺满），底下播放条的 56 就被顶出窗口裁掉了；
	// Grow 只吃完播放条之后剩下的高度，条永远在窗口里。
	ui.Row(c).FillWidth().Grow(1).AlignItems(ui.Stretch).Children(func() {
		a.sidebar(c)
		ui.Divider(c).Background(t.Border)
		ui.Column(c).Grow(1).MinWidth(0).FillHeight().Children(func() {
			a.toolbar(c)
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
	a.updateModal(c)
	a.playerBar(c)
}

// sidebar 是左边的导航：平台、分类，还有下载任务和设置。
func (a *App) sidebar(c *ui.Context) {
	sb := ui.Sidebar(c, &a.sideSel, func() {
		// 顶上放应用的名字，跟右边的主区域分开。
		ui.Text(c, "课程下载器").FontSize(fontBody).FontWeight(weightSemibold).
			Padding(spaceMD, spaceLG, spaceXS, spaceLG)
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
	}).Width(200).FillHeight()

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
		if st.catID != "" {
			a.sideSel = "cat:" + st.catID
		}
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

// toolbar 是顶栏：左边是平台和当前在哪，右边是搜索、视图切换和账号。
func (a *App) toolbar(c *ui.Context) {
	t := c.Theme()
	p := a.platform()
	st := a.state()
	accent := accentOf(p)

	// FillWidth 而不是 Fill：顶栏只占满宽度，高度按内容来，
	// 用 Fill 会把整列的高度吃光，下面的内容就没地方了。
	ui.Row(c).FillWidth().Height(52).PaddingX(spaceXL).Gap(spaceMD).AlignItems(ui.Center).Children(func() {
		// 平台用小字标色，当前在哪用大字，二者不抢。
		ui.Row(c).Gap(spaceSM).AlignItems(ui.Baseline).Children(func() {
			ui.Text(c, p.Name()).FontSize(fontCaption).FontWeight(weightMedium).
				TextColor(accent).SingleLine()
			ui.Text(c, a.sectionTitle()).FontSize(fontHeading).FontWeight(weightSemibold).
				TextColor(t.Text).SingleLine()
		})
		ui.Spacer(c)
		if a.section == sectionLibrary {
			// 搜索框最多 280 宽，窗口窄的时候先让它缩。
			if ui.SearchField(c, &st.query).Basis(120).Grow(1).MaxWidth(280).Changed() {
				a.clearSelection()
			}
			ui.Segmented(c, &a.viewMode, "网格", "列表").Label("视图")
		}
		if p.LoggedIn() {
			user := p.User()
			name := user.Name
			if name == "" {
				name = "已登录"
			}
			ui.MenuButton(c, name, func(m *ui.Menu) {
				if user.VIP {
					m.Item("会员").Disabled(true)
				} else {
					m.Item("非会员").Disabled(true)
				}
				m.Separator()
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

// sectionTitle 是顶栏里说明当前在哪的一行小字。
func (a *App) sectionTitle() string {
	switch a.section {
	case sectionDownloads:
		return "下载任务"
	case sectionSettings:
		return "设置"
	}
	if cat, ok := a.currentCat(); ok {
		return cat.Name
	}
	return "全部内容"
}

// clearSelection 清掉当前的选中，避免搜索之后还留着旧的选择。
func (a *App) clearSelection() {
	a.selectedRow = -1
	a.selectedItem = -1
	a.detail = nil
	a.detailID = ""
}

// loadCategories 取当前平台的分类。
func (a *App) loadCategories() {
	p := a.platform()
	st := a.state()
	kind := p.ID()
	st.loading = true
	st.err = ""
	go func() {
		cats, err := p.Categories()
		a.update(func() {
			// 期间换了平台的话，这个结果作废。
			// 不然旧平台的分类会跑回来把侧边栏改掉。
			if a.platform().ID() != kind {
				return
			}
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
	// 序号加一，就算这次请求作废了。
	// 之前发出去的请求回来了也会被丢掉，不会把新数据盖掉。
	a.listSeq++
	seq := a.listSeq

	st.loading = true
	st.err = ""
	catID := st.catID
	subs := a.currentSubs()
	year := st.year
	sort := st.sortValue()
	page := 1
	if !reset {
		page = st.page
	}
	go func() {
		items, hasMore, err := p.Items(catID, subs, year, sort, page)
		a.update(func() {
			if seq != a.listSeq {
				// 已经有更新的请求了，这个结果丢掉。
				return
			}
			st.loading = false
			if err != nil {
				st.err = err.Error()
				return
			}
			if reset {
				st.items = items
				st.page = 2
				a.selectedRow = -1
				a.detail = nil
				a.detailID = ""
				a.detailErr = ""
			} else {
				st.items = append(st.items, items...)
				st.page++
			}
			// 还有没有下一页，平台说了算，界面不猜。
			st.hasMore = hasMore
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

// setSort 切换排序方式，0 是最新，1 是最热。
func (a *App) setSort(idx int) {
	st := a.state()
	if st.sortIdx == idx {
		return
	}
	st.sortIdx = idx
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
	formats := a.formatsFor(id)
	if len(formats) == 0 {
		return
	}
	a.downloadTarget = id
	a.downloadTitle = title
	a.downloadFormat = formats[0].ID
	a.downloadChapter = ""
	a.downloadOpen = true
}

// openDownloadFormat 直接打开下载弹窗，并选好格式。
func (a *App) openDownloadFormat(id, title, format string) {
	p := a.platform()
	if !p.LoggedIn() {
		a.loginOpen = true
		a.loginErr = "下载前请先登录"
		return
	}
	a.downloadTarget = id
	a.downloadTitle = title
	a.downloadFormat = format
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
