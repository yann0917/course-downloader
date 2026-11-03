package app

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/media"
	"github.com/yann0917/course-downloader/internal/platform"
)

// libraryView 是主区域的内容页面：筛选条、内容、详情。
func (a *App) libraryView(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillHeight().Children(func() {
		a.filterBar(c)
		ui.Divider(c).Background(t.Border)
		ui.Row(c).Grow(1).FillHeight().Children(func() {
			a.contentArea(c)
			if a.detail != nil || a.detailErr != "" {
				ui.Divider(c).Background(t.Border)
				a.detailPanel(c)
			}
		})
	})
}

// filterBar 是筛选条。
//
// 子分类常有十来个，年份更多，一行根本放不下，
// 所以子分类放在可以横向滚动的条里，年份用下拉框，
// 右边固定是数量和排序，不会被滚走。
func (a *App) filterBar(c *ui.Context) {
	t := c.Theme()
	st := a.state()
	cat, hasCat := a.currentCat()
	ui.Column(c).FillWidth().PaddingX(spaceXL).PaddingY(spaceSM).Gap(spaceSM).Children(func() {
		if hasCat && len(cat.Subs) > 0 {
			// 子分类自己占一行，放不下就换行，全都看得见点得到。
			ui.Row(c).Wrap().Gap(spaceSM).Children(func() {
				for _, sub := range cat.Subs {
					chip(c, sub.Name, st.subID == sub.ID, func() {
						st.subID = sub.ID
						a.loadItems(true)
					})
				}
			})
		}
		ui.Row(c).FillWidth().Gap(spaceSM).AlignItems(ui.Center).Children(func() {
			if hasCat && len(cat.Years) > 0 {
				a.yearSelect(c, cat)
			}
			ui.Spacer(c)
			if st.loading {
				ui.Spinner(c)
			}
			ui.Text(c, itoa(len(st.items))+" 条").FontSize(11).TextColor(t.TextMuted)
			segmented(c, &st.sortIdx, []string{"最新", "最热"}, func(i int) { a.setSort(i) })
			if st.hasMore && !st.loading {
				if ui.Button(c, "加载更多").FontSize(12).Padding(4, 10).Radius(6).Clicked() {
					a.loadItems(false)
				}
			}
		})
	})
}

// yearSelect 是年份的下拉框。年份有十来个，做成一排按钮的话
// 会把子分类全挤走，所以收进下拉框里。
func (a *App) yearSelect(c *ui.Context, cat platform.Category) {
	t := c.Theme()
	st := a.state()
	labels := make([]string, 0, len(cat.Years))
	for _, y := range cat.Years {
		labels = append(labels, y.Name)
	}
	// 换分类之后年份要重置，不然下拉框里可能没有当前这一项。
	if !contains(labels, st.yearLabel) {
		st.yearLabel = ""
		st.year = 0
	}
	if st.yearLabel == "" {
		st.yearLabel = labels[0]
	}
	for _, y := range cat.Years {
		if y.Name == st.yearLabel {
			st.year = y.ID
			break
		}
	}
	// 自己画下拉框，这样能显示「年份：2024年」，
	// 也不会跟子分类里的「全部」撞名字。
	sel := ui.SelectBase(c, &st.yearLabel)
	sel.Trigger.Gap(6).Padding(4, 10).Radius(6).Border(1, t.Border).Background(t.Background).Children(func() {
		ui.Text(c, "年份："+st.yearLabel).FontSize(12)
		ui.Icon(c, iconChevron).FontSize(12).TextColor(t.TextMuted)
	})
	sel.Popup(func(panel ui.Element) {
		panel.Margin(4, 0, 0, 0).Padding(4).Radius(8).Background(t.Background).Border(1, t.Border)
		panel.Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, 0.15))
		for _, y := range cat.Years {
			item := sel.Item(y.Name).Gap(8).Padding(5, 10).Radius(6)
			if item.Highlighted() {
				item.Background(t.Accent).TextColor(t.AccentText)
			}
			item.Children(func() {
				ui.Text(c, y.Name).FontSize(12)
			})
		}
	})
	if sel.Trigger.Changed() {
		for _, y := range cat.Years {
			if y.Name == st.yearLabel {
				st.year = y.ID
				break
			}
		}
		a.loadItems(true)
	}
}

// contains 看列表里有没有这一项。
func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

// contentArea 是内容区：网格或者列表，看用户选的。
func (a *App) contentArea(c *ui.Context) {
	items := a.filteredItems()

	if len(items) == 0 {
		a.emptyState(c)
		return
	}

	if a.viewMode == 1 {
		a.contentList(c, items)
		return
	}

	a.gridState.Key = func(i int) any {
		if i < len(items) {
			return items[i].ID
		}
		return i
	}
	if a.gridState.Selected == nil {
		a.selectedItem = -1
		a.gridState.Selected = &a.selectedItem
	}

	grid := ui.GridView(c, &a.gridState, len(items), 172, 276, func(i int) {
		if i >= len(items) {
			return
		}
		a.contentCard(c, items[i], i, a.selectedItem == i)
	}).Grow(1).FillHeight()

	if grid.Changed() && a.gridState.Selected != nil {
		idx := *a.gridState.Selected
		if idx >= 0 && idx < len(items) {
			a.openItem(items[idx].ID)
		}
	}

}

// contentCard 是一张内容卡片：封面、标题、作者，下面是元信息和下载按钮。
func (a *App) contentCard(c *ui.Context, it platform.Item, index int, selected bool) {
	t := c.Theme()
	border := t.Border
	if selected {
		border = t.Accent
	}

	// 按钮要在卡片里面建：元素在哪儿建，就归谁管。
	// Column 之后要重新对齐，不然里面的文字会居中。
	var btn ui.Element
	card := ui.Column(c).FillWidth().Radius(10).Border(1, border).Background(t.Background).
		Padding(spaceSM).Gap(spaceSM).Children(func() {
		// 封面和标题点一下打开详情。
		btn = ui.ButtonBase(c).Column().AlignItems(ui.Stretch).FillWidth().Gap(spaceXS)
		btn.Children(func() {
			a.cover(c, it.Cover, 0, 170)
			ui.Text(c, it.Title).FontSize(13).Bold().MaxLines(2).LineHeight(1.25)
		})
		// 底下是作者、时间和下载按钮。
		ui.Row(c).Gap(spaceXS).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).Gap(0).Children(func() {
				if it.Author != "" {
					ui.Text(c, it.Author).FontSize(11).TextColor(t.TextMuted).SingleLine()
				}
				if it.Meta != "" {
					ui.Text(c, it.Meta).FontSize(11).TextColor(t.TextMuted).SingleLine()
				}
			})
			if ui.Button(c, "").Label("下载 " + it.Title).Tooltip("下载").Children(func() {
				ui.Icon(c, iconDownload).FontSize(iconSM)
			}).Clicked() {
				a.openDownload(it.ID, it.Title)
			}
		})
	})
	// 点封面或标题打开详情。
	if btn.Clicked() {
		a.selectedItem = index
		a.openItem(it.ID)
	}
	if btn.Hovered() {
		card.Background(t.SurfaceHover)
	}
}

// contentList 是列表视图：一行一条。
func (a *App) contentList(c *ui.Context, items []platform.Item) {
	t := c.Theme()
	st := a.state()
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
		row := ui.Row(c).Key(it.ID).Gap(spaceMD).Padding(spaceSM, spaceMD).AlignItems(ui.Center).Radius(8).Children(func() {
			a.cover(c, it.Cover, 34, 44)
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, it.Title).SingleLine().Bold().FontSize(13)
				ui.Row(c).Gap(spaceSM).Children(func() {
					if it.Author != "" {
						ui.Text(c, it.Author).SingleLine().TextColor(t.TextMuted).FontSize(11)
					}
					if it.Meta != "" {
						ui.Text(c, it.Meta).SingleLine().TextColor(t.TextMuted).FontSize(11)
					}
				})
			})
			if ui.Button(c, "").Label("下载 " + it.Title).Tooltip("下载").Children(func() {
				ui.Icon(c, iconDownload).FontSize(iconSM)
			}).Clicked() {
				a.openDownload(it.ID, it.Title)
			}
		})
		if row.Hovered() {
			row.Background(t.SurfaceHover)
		}
	}).Grow(1).FillHeight()

	if list.Changed() && a.listState.Selected != nil {
		idx := *a.listState.Selected
		if idx >= 0 && idx < len(items) {
			a.openItem(items[idx].ID)
		}
	}

	if st.hasMore && !st.loading {
		if _, last := a.listState.Visible(); last >= len(items)-4 {
			a.loadItems(false)
		}
	}
}

// emptyState 是没有内容时的说法。
func (a *App) emptyState(c *ui.Context) {
	t := c.Theme()
	st := a.state()
	ui.Column(c).Grow(1).FillHeight().Center().Gap(spaceSM).Children(func() {
		switch {
		case st.loading:
			ui.Spinner(c)
			ui.Text(c, "正在加载…").FontSize(12).TextColor(t.TextMuted)
		case st.err != "":
			ui.Icon(c, iconAlert).FontSize(iconXL).TextColor(t.Danger)
			ui.Text(c, st.err).FontSize(12).TextColor(t.Danger).MaxLines(3).TextAlign(ui.Center)
		case st.catID == "":
			ui.Spinner(c)
			ui.Text(c, "正在取分类…").FontSize(12).TextColor(t.TextMuted)
		default:
			ui.Icon(c, iconSearch).FontSize(iconXL).TextColor(t.TextMuted)
			ui.Text(c, "这里还没有内容，换个分类看看").FontSize(12).TextColor(t.TextMuted)
		}
	})
}

// cover 显示封面图，图片还没下下来时先占个位。
// 宽度给 0 就是撑满所在的那一列。
func (a *App) cover(c *ui.Context, url string, width, height float32) {
	t := c.Theme()
	newBox := func() ui.Element {
		b := ui.Box(c).Height(height).Radius(8)
		if width > 0 {
			b = b.Width(width)
		} else {
			b = b.FillWidth()
		}
		return b.Background(t.Surface)
	}
	if url == "" {
		newBox().Center().Children(func() {
			ui.Icon(c, iconBook).FontSize(iconXL).TextColor(t.TextMuted)
		})
		return
	}
	src := a.images.get(url)
	if src == nil {
		// 还没下下来，先放个图标占位。
		newBox().Center().Children(func() {
			ui.Icon(c, iconBook).FontSize(iconXL).TextColor(t.TextMuted)
		})
		a.images.fetch(url)
		return
	}
	newBox().Clip().Children(func() {
		ui.Image(c, src).Fill().Fit(ui.Cover)
	})
}

// loadDetail 取一条内容的详情。
func (a *App) loadDetail(id string) {
	if a.detailID == id && a.detail != nil {
		return
	}
	p := a.platform()
	a.detailID = id
	a.detailLoading = true
	a.detailErr = ""
	a.detailSeq++
	seq := a.detailSeq
	go func() {
		d, err := p.Detail(id)
		a.update(func() {
			if seq != a.detailSeq {
				// 已经点开别的了，这个详情不要了。
				return
			}
			a.detailLoading = false
			if err != nil {
				a.detail = nil
				a.detailErr = err.Error()
				return
			}
			a.detail = d
			a.detailErr = ""
		})
	}()
}

// openItem 打开一条内容的详情。
func (a *App) openItem(id string) {
	a.detailErr = ""
	a.loadDetail(id)
}

// detailPanel 是右边的详情面板。
func (a *App) detailPanel(c *ui.Context) {
	t := c.Theme()
	d := a.detail
	if d == nil {
		// 还没取到，或者取的时候出错了。
		ui.Column(c).Width(320).FillHeight().Padding(spaceLG).Gap(spaceSM).Children(func() {
			if a.detailErr != "" {
				ui.Icon(c, iconAlert).FontSize(iconXL).TextColor(t.Danger)
				ui.Text(c, a.detailErr).FontSize(12).TextColor(t.Danger).MaxLines(8)
			} else {
				ui.Spinner(c)
				ui.Text(c, "正在取详情…").FontSize(12).TextColor(t.TextMuted)
			}
			ui.Spacer(c)
			if ui.Button(c, "关闭").Clicked() {
				a.detail = nil
				a.detailID = ""
				a.detailErr = ""
				a.listState.Selected = nil
				a.gridState.Selected = nil
			}
		})
		return
	}
	ui.Column(c).Width(320).FillHeight().Padding(spaceLG).Gap(spaceMD).Children(func() {
		ui.Row(c).Gap(spaceMD).AlignItems(ui.Start).Children(func() {
			if d.Cover != "" {
				a.cover(c, d.Cover, 84, 120)
			}
			ui.Column(c).Grow(1).Gap(spaceXS).Children(func() {
				ui.Text(c, d.Title).Bold().FontSize(15).MaxLines(3)
				if d.Author != "" {
					ui.Text(c, d.Author).TextColor(t.TextMuted).FontSize(12)
				}
				if d.Meta != "" {
					ui.Text(c, d.Meta).TextColor(t.TextMuted).FontSize(11)
				}
			})
		})
		if d.Summary != "" {
			ui.Text(c, d.Summary).FontSize(12).TextColor(t.TextMuted).MaxLines(4).LineHeight(1.4)
		}
		ui.Row(c).Gap(spaceSM).Children(func() {
			if ui.PrimaryButton(c, "下载").Clicked() {
				a.openDownload(d.ID, d.Title)
			}
			if ui.Button(c, "关闭").Clicked() {
				a.detail = nil
				a.detailID = ""
				a.listState.Selected = nil
				a.gridState.Selected = nil
			}
		})
		if len(d.Chapters) > 0 {
			ui.Divider(c).Background(t.Border)
			ui.Text(c, "章节 ("+itoa(len(d.Chapters))+")").Bold().FontSize(12)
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
	for _, ch := range d.Chapters {
		if ch.GroupID != currentGroup {
			currentGroup = ch.GroupID
			ui.Text(c, currentGroup).TextColor(t.TextMuted).FontSize(11).Bold().Padding(spaceSM, 0, spaceXS, 0)
		}
		ch := ch
		row := ui.Row(c).Key(d.ID+"/"+ch.ID).Gap(spaceSM).Padding(4, spaceXS).AlignItems(ui.Center).Radius(6).Children(func() {
			ui.Text(c, ch.Seq).TextColor(t.TextMuted).FontSize(11).Width(28)
			ui.Text(c, ch.Title).Grow(1).SingleLine().FontSize(12)
			if ch.Duration > 0 {
				ui.Text(c, media.FormatSeconds(ch.Duration)).TextColor(t.TextMuted).FontSize(11)
			}
			if ui.Button(c, "").Label("下载 " + ch.Title).Tooltip("下载这一节").Children(func() {
				ui.Icon(c, iconDownload).FontSize(iconSM)
			}).Clicked() {
				a.openChapterDownload(d, ch)
			}
		})
		if row.Hovered() {
			row.Background(t.SurfaceHover)
		}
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
