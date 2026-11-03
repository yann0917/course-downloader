package app

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/media"
	"github.com/yann0917/course-downloader/internal/platform"
)

// libraryView 是主区域的内容页面：筛选栏、列表、详情。
func (a *App) libraryView(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillHeight().Children(func() {
		a.filterBar(c)
		ui.Divider(c).Background(t.Border)
		ui.Row(c).Grow(1).FillHeight().Children(func() {
			a.contentList(c)
			if a.detail != nil {
				ui.Divider(c).Background(t.Border)
				a.detailPanel(c)
			}
		})
	})
}

// filterBar 是分类下面的筛选条：子分类、年份、排序。
func (a *App) filterBar(c *ui.Context) {
	t := c.Theme()
	st := a.state()
	cat, hasCat := a.currentCat()
	// FillWidth 而不是 Fill，理由同顶栏。
	ui.Column(c).FillWidth().Padding(10, 16).Gap(8).Children(func() {
		if hasCat {
			ui.Row(c).Gap(6).Children(func() {
				for _, sub := range cat.Subs {
					a.chip(c, sub.Name, st.subID == sub.ID, func() {
						st.subID = sub.ID
						a.loadItems(true)
					})
				}
				for _, y := range cat.Years {
					label := y.Name
					if y.ID == 0 {
						label = "不限年份"
					}
					a.chip(c, label, st.year == y.ID, func() {
						st.year = y.ID
						a.loadItems(true)
					})
				}
			})
		}
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "排序").TextColor(t.TextMuted).FontSize(12)
			a.chip(c, "最新", st.sort == 1, func() { a.setSort(1) })
			a.chip(c, "最热", st.sort == 2, func() { a.setSort(2) })
			ui.Spacer(c)
			if st.loading {
				ui.Spinner(c)
			} else if st.err != "" {
				ui.Text(c, st.err).TextColor(t.Danger).FontSize(12)
			} else {
				ui.Text(c, itoa(len(st.items))+" 条").TextColor(t.TextMuted).FontSize(12)
			}
		})
	})
}

// chip 是一个筛选按钮，选中的时候用强调色。
func (a *App) chip(c *ui.Context, label string, on bool, action func()) {
	t := c.Theme()
	btn := ui.Button(c, label).Padding(4, 10).Radius(6)
	if on {
		btn = btn.Background(t.Accent).TextColor(t.AccentText)
	}
	if btn.Clicked() {
		action()
	}
}

// contentList 是内容列表。
func (a *App) contentList(c *ui.Context) {
	t := c.Theme()
	st := a.state()
	items := a.filteredItems()

	a.listState.Key = func(i int) any {
		if i < len(items) {
			return items[i].ID
		}
		return i
	}
	if a.listState.Selected == nil {
		a.selectedRow = -1
		a.listState.Selected = &a.selectedRow
	}

	list := ui.List(c, &a.listState, len(items), func(i int) {
		if i >= len(items) {
			return
		}
		it := items[i]
		ui.Row(c).Key(it.ID).Gap(10).Padding(8, 12).AlignItems(ui.Center).Children(func() {
			a.cover(c, it.Cover, 52, 52)
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, it.Title).SingleLine().Bold()
				ui.Row(c).Gap(8).Children(func() {
					if it.Author != "" {
						ui.Text(c, it.Author).SingleLine().TextColor(t.TextMuted).FontSize(12)
					}
					if it.Meta != "" {
						ui.Text(c, it.Meta).SingleLine().TextColor(t.TextMuted).FontSize(12)
					}
				})
			})
			if ui.Button(c, "").Label("下载 " + it.Title).Tooltip("下载").Children(func() {
				ui.Icon(c, iconDownload).FontSize(16)
			}).Clicked() {
				a.openDownload(it.ID, it.Title)
			}
		})
	}).Grow(1).FillHeight().Children(func() {
		// 列表里没有内容时给个说法，不然是一片空白。
		if len(items) > 0 {
			return
		}
		switch {
		case st.loading:
			ui.Text(c, "正在加载…").TextColor(t.TextMuted).Padding(20)
		case st.err != "":
			ui.Text(c, st.err).TextColor(t.Danger).Padding(20)
		case st.catID == "":
			ui.Text(c, "正在取分类…").TextColor(t.TextMuted).Padding(20)
		default:
			ui.Text(c, "这里还没有内容，换个分类试试").TextColor(t.TextMuted).Padding(20)
		}
	})

	if list.Changed() && a.listState.Selected != nil {
		idx := *a.listState.Selected
		if idx >= 0 && idx < len(items) {
			a.loadDetail(items[idx].ID)
		}
	}

	// 列表快到底了就接着取下一页。
	if st.hasMore && !st.loading && len(items) > 0 {
		if _, last := a.listState.Visible(); last >= len(items)-4 {
			a.loadItems(false)
		}
	}
}

// cover 显示封面图，图片还没下下来时先占个位。
func (a *App) cover(c *ui.Context, url string, w, h float32) {
	t := c.Theme()
	if url == "" {
		ui.Box(c).Size(w, h).Radius(6).Background(t.Surface)
		return
	}
	src := a.images.get(url)
	if src == nil {
		ui.Box(c).Size(w, h).Radius(6).Background(t.Surface)
		a.images.fetch(url)
		return
	}
	ui.Image(c, src).Size(w, h).Radius(6).Fit(ui.Cover)
}

// loadDetail 取一条内容的详情。
func (a *App) loadDetail(id string) {
	if a.detailID == id && a.detail != nil {
		return
	}
	p := a.platform()
	a.detailID = id
	a.detailLoading = true
	go func() {
		d, err := p.Detail(id)
		a.update(func() {
			a.detailLoading = false
			if err != nil {
				a.detail = nil
				return
			}
			a.detail = d
		})
	}()
}

// detailPanel 是右边的详情面板。
func (a *App) detailPanel(c *ui.Context) {
	t := c.Theme()
	d := a.detail
	ui.Column(c).Width(340).FillHeight().Padding(16).Gap(12).Children(func() {
		ui.Row(c).Gap(12).AlignItems(ui.Start).Children(func() {
			a.cover(c, d.Cover, 84, 112)
			ui.Column(c).Grow(1).Gap(4).Children(func() {
				ui.Text(c, d.Title).Bold().FontSize(15)
				if d.Author != "" {
					ui.Text(c, d.Author).TextColor(t.TextMuted).FontSize(12)
				}
				if d.Meta != "" {
					ui.Text(c, d.Meta).TextColor(t.TextMuted).FontSize(12)
				}
			})
		})
		if d.Summary != "" {
			ui.Text(c, d.Summary).FontSize(12).TextColor(t.TextMuted).MaxLines(4)
		}
		ui.Row(c).Gap(8).Children(func() {
			if ui.PrimaryButton(c, "下载").Clicked() {
				a.openDownload(d.ID, d.Title)
			}
			if ui.Button(c, "关闭").Clicked() {
				a.detail = nil
				a.detailID = ""
				a.listState.Selected = nil
			}
		})
		if len(d.Chapters) > 0 {
			ui.Divider(c).Background(t.Border)
			ui.Text(c, "章节 ("+itoa(len(d.Chapters))+")").Bold().FontSize(13)
			ui.Scroll(c).Grow(1).Children(func() {
				a.chapterList(c, d)
			})
		}
	})
}

// chapterList 是详情里的章节列表。
func (a *App) chapterList(c *ui.Context, d *platform.Detail) {
	t := c.Theme()
	currentGroup := ""
	for i, ch := range d.Chapters {
		if ch.GroupID != currentGroup {
			currentGroup = ch.GroupID
			ui.Text(c, currentGroup).TextColor(t.TextMuted).FontSize(12).Bold().Padding(4, 0)
		}
		ch := ch
		ui.Row(c).Key(d.ID+"/"+ch.ID).Gap(8).Padding(4, 0).AlignItems(ui.Center).Children(func() {
			ui.Text(c, ch.Seq).TextColor(t.TextMuted).FontSize(12).Width(36)
			ui.Text(c, ch.Title).Grow(1).SingleLine().FontSize(13)
			if ch.Duration > 0 {
				ui.Text(c, media.FormatSeconds(ch.Duration)).TextColor(t.TextMuted).FontSize(11)
			}
			if ui.Button(c, "").Label("下载 " + ch.Title).Tooltip("下载这一节").Children(func() {
				ui.Icon(c, iconDownload).FontSize(14)
			}).Clicked() {
				a.openChapterDownload(d, ch)
			}
		})
		_ = i
	}
}

// openChapterDownload 打开单节下载的弹窗。
func (a *App) openChapterDownload(d *platform.Detail, ch platform.Chapter) {
	p := a.platform()
	if !p.LoggedIn() {
		a.loginOpen = true
		a.loginErr = "下载前请先登录"
		return
	}
	formats := p.Formats(d.ID)
	if len(formats) == 0 {
		return
	}
	a.downloadTarget = d.ID
	a.downloadTitle = d.Title
	a.downloadFormat = formats[0].ID
	a.downloadChapter = ch.ID
	a.downloadOpen = true
}

// itoa 把整数转成字符串。
func itoa(n int) string {
	return strconv.Itoa(n)
}
