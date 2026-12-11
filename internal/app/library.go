package app

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/yann0917/course-downloader/internal/htmlx"
	"github.com/yann0917/course-downloader/internal/media"
	"github.com/yann0917/course-downloader/internal/platform"
	"github.com/yann0917/course-downloader/internal/player"
)

// libraryView 是主区域的内容页面：筛选条、内容、详情。
func (a *App) libraryView(c *ui.Context) {
	ui.Column(c).Grow(1).FillHeight().Children(func() {
		a.filterBar(c)
		hairline(c)
		ui.Row(c).Grow(1).FillHeight().Children(func() {
			a.contentArea(c)
			if a.detail != nil || a.detailErr != "" {
				hairline(c)
				a.detailPanel(c)
			}
		})
	})
}

// filterBar 是筛选条。
//
// 子分类常有十来个，年份更多，全挤在一行的话后面的就够不着了。
// 所以子分类自己占一行，放不下就换行（Wrap），全都看得见点得到；
// 年份有十来个，收到下拉框里。
// 第二行放年份、数量和排序。
func (a *App) filterBar(c *ui.Context) {
	t := c.Theme()
	st := a.state()
	cat, hasCat := a.currentCat()
	ui.Column(c).FillWidth().PaddingX(spaceXL).PaddingY(spaceMD).Gap(spaceMD).Children(func() {
		if hasCat && len(cat.Subs) > 0 {
			ui.Row(c).Wrap().Gap(spaceMD).Children(func() {
				for _, sub := range cat.Subs {
					filterItem(c, sub.Name, st.subID == sub.ID, func() {
						st.subID = sub.ID
						a.loadItems(true)
					})
				}
			})
		}
		ui.Row(c).FillWidth().Gap(spaceMD).AlignItems(ui.Center).Children(func() {
			if hasCat && len(cat.Years) > 0 {
				a.yearSelect(c, cat)
			}
			ui.Spacer(c)
			if st.loading {
				ui.Spinner(c)
			}
			ui.Text(c, itoa(len(st.items))+" 条").FontSize(fontCaption).TextColor(t.TextMuted)
			if st.hasMore && !st.loading {
				if ui.Button(c, "更多").FontSize(fontCaption).Padding(2, 8).Clicked() {
					a.loadItems(false)
				}
			}
			if ui.Segmented(c, &st.sortIdx, "最新", "最热").Label("排序").Changed() {
				a.loadItems(true)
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
		labels = append(labels, yearLabel(y))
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
		if yearLabel(y) == st.yearLabel {
			st.year = y.ID
			break
		}
	}
	// 自己画下拉框：能显示「年份：2024年」，
	// 也不会跟子分类里的「全部」撞名字。
	sel := ui.SelectBase(c, &st.yearLabel)
	sel.Trigger.Gap(spaceXS).Padding(2, 6).Radius(t.Radius).Children(func() {
		ui.Text(c, "年份："+st.yearLabel).FontSize(fontCaption).TextColor(t.Text)
		ui.Icon(c, iconChevron).FontSize(iconSM).TextColor(t.TextMuted)
	})
	sel.Popup(func(panel ui.Element) {
		panel.Margin(4, 0, 0, 0).Padding(4).Radius(t.Radius).Background(t.Surface).Border(1, t.Border)
		for _, y := range cat.Years {
			item := sel.Item(yearLabel(y)).Gap(spaceSM).Padding(5, 10).Radius(t.Radius)
			if item.Highlighted() {
				item.Background(t.Accent).TextColor(t.AccentText)
			}
			item.Children(func() {
				ui.Text(c, yearLabel(y)).FontSize(fontBody)
			})
		}
	})
	if sel.Trigger.Changed() {
		for _, y := range cat.Years {
			if yearLabel(y) == st.yearLabel {
				st.year = y.ID
				break
			}
		}
		a.loadItems(true)
	}
}

// yearLabel 把接口返回的年份名字变成界面上显示的。
// 接口里「不限」叫「全部」，跟子分类的「全部」重名，改成「不限」。
func yearLabel(y platform.Year) string {
	if y.ID == 0 {
		return "不限"
	}
	return y.Name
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

	grid := ui.GridView(c, &a.gridState, len(items), 172, 296, func(i int) {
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

// contentCard 是一张内容卡片。
// 卡片本身没有边框也没有底色，就封面加两行字，
// 靠留白分组，不是靠画一个框。
func (a *App) contentCard(c *ui.Context, it platform.Item, index int, selected bool) {
	t := c.Theme()
	var btn, cover ui.Element

	ui.Column(c).FillWidth().Gap(spaceSM).Children(func() {
		// 封面和标题点一下打开详情。
		btn = ui.ButtonBase(c).Column().AlignItems(ui.Stretch).FillWidth().Gap(spaceSM)
		btn.Children(func() {
			cover = a.cover(c, it.Cover, 0, 220)
			ui.Text(c, it.Title).FontSize(fontTitle).FontWeight(weightSemibold).
				MaxLines(2).LineHeight(1.35).TextColor(t.Text)
		})
		// 底下是作者、时间和一个只有图标的下载按钮。
		ui.Row(c).Gap(spaceXS).AlignItems(ui.Center).Children(func() {
			ui.Text(c, itemMeta(it)).FontSize(fontCaption).TextColor(t.TextMuted).Grow(1).SingleLine()
			iconButton(c, iconDownload, "下载 "+it.Title, func() { a.openDownload(it.ID, it.Title) })
		})
	})
	if selected {
		cover.Border(2, t.Accent)
	}
	// 指过去的时候封面轻轻浮起来，阴影是渐显渐隐的。
	cover.Shadow(0, 2, 10, 0, hoverColor(cover, ui.RGBA(0, 0, 0, 0), ui.RGBA(0, 0, 0, 0.14)))
	if btn.Clicked() {
		a.selectedItem = index
		a.openItem(it.ID)
	}
}

// itemMeta 把作者和时间拼成一行小字。
func itemMeta(it platform.Item) string {
	out := ""
	if it.Author != "" {
		out = it.Author
	}
	if it.Meta != "" {
		if out != "" {
			out += " · "
		}
		out += it.Meta
	}
	return out
}

// contentList 是列表视图：一行一条，中间用细线分开。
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
		row := ui.Row(c).Key(it.ID).Transition(rowMotion(i)).
			Gap(spaceMD).Padding(spaceSM, spaceMD).AlignItems(ui.Center).Children(func() {
			a.cover(c, it.Cover, 30, 40)
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, it.Title).SingleLine().FontWeight(weightSemibold).FontSize(fontTitle)
				ui.Text(c, itemMeta(it)).SingleLine().TextColor(t.TextMuted).FontSize(fontCaption)
			})
			iconButton(c, iconDownload, "下载 "+it.Title, func() { a.openDownload(it.ID, it.Title) })
		})
		if i > 0 {
			row.BorderWidth(0, 0, 1, 0).BorderColor(t.Border)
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
			ui.Text(c, "正在加载…").FontSize(fontBody).TextColor(t.TextMuted)
		case st.err != "":
			ui.Icon(c, iconAlert).FontSize(iconLG).TextColor(t.Danger)
			ui.Text(c, st.err).FontSize(fontBody).TextColor(t.Danger).MaxLines(3).TextAlign(ui.Center)
		case st.catID == "":
			ui.Spinner(c)
			ui.Text(c, "正在取分类…").FontSize(fontBody).TextColor(t.TextMuted)
		default:
			ui.Icon(c, iconSearch).FontSize(iconLG).TextColor(t.TextMuted)
			ui.Text(c, "这里还没有内容，换个分类看看").FontSize(fontBody).TextColor(t.TextMuted)
		}
	})
}

// cover 显示封面图，图片还没下下来时先占个位。
// 宽度给 0 就是撑满所在的那一列。
func (a *App) cover(c *ui.Context, url string, width, height float32) ui.Element {
	t := c.Theme()
	newBox := func() ui.Element {
		b := ui.Box(c).Height(height).Radius(t.Radius)
		if width > 0 {
			b = b.Width(width)
		} else {
			b = b.FillWidth()
		}
		// 封面给一道细边，不然在纸一样的背景上看不出边界。
		return b.Background(t.Surface).Border(1, t.Border)
	}
	if url == "" {
		return newBox().Center().Children(func() {
			ui.Icon(c, iconBook).FontSize(iconLG).TextColor(t.TextMuted)
		})
	}
	src := a.images.get(url)
	if src == nil {
		// 还没下下来，先放个图标占位。
		b := newBox().Center().Children(func() {
			ui.Icon(c, iconBook).FontSize(iconLG).TextColor(t.TextMuted)
		})
		a.images.fetch(url)
		return b
	}
	// 用 Contain 而不是 Cover：Cover 会裁掉多余的部分，
	// 书封会被切掉一截，Contain 是整个显示出来。
	return newBox().Clip().Children(func() {
		ui.Image(c, src).Fill().Fit(ui.Contain)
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
			a.detailMD = ""
			if d.RichText != "" {
				a.detailMD = htmlx.Html2Md(d.RichText)
			}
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
		ui.Column(c).Key("详情占位").Transition(detailMotion).
			Width(320).FillHeight().Padding(spaceXL).Gap(spaceSM).Children(func() {
			if a.detailErr != "" {
				ui.Icon(c, iconAlert).FontSize(iconLG).TextColor(t.Danger)
				ui.Text(c, a.detailErr).FontSize(fontBody).TextColor(t.Danger).MaxLines(8)
			} else {
				ui.Spinner(c)
				ui.Text(c, "正在取详情…").FontSize(fontBody).TextColor(t.TextMuted)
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
	ui.Column(c).Key("详情").Transition(detailMotion).
		Width(340).FillHeight().Padding(spaceXL).Gap(spaceMD).Children(func() {
		ui.Row(c).Gap(spaceMD).AlignItems(ui.Start).Children(func() {
			if d.Cover != "" {
				a.cover(c, d.Cover, 84, 112)
			}
			ui.Column(c).Grow(1).Gap(spaceXS).Children(func() {
				ui.Text(c, d.Title).FontWeight(weightSemibold).FontSize(fontHeading).MaxLines(3)
				if d.Author != "" {
					ui.Text(c, d.Author).TextColor(t.TextMuted).FontSize(fontBody)
				}
				if d.Meta != "" {
					ui.Text(c, d.Meta).TextColor(t.TextMuted).FontSize(fontCaption)
				}
			})
		})
		if d.Summary != "" {
			ui.Text(c, d.Summary).FontSize(fontBody).TextColor(t.TextMuted).MaxLines(4).LineHeight(1.5)
		}
		// 能下什么格式是详情接口给的，按它显示。
		formats := a.formatsFor(d.ID)
		if len(formats) > 0 {
			ui.Row(c).Gap(spaceXS).Wrap().Children(func() {
				for _, f := range formats {
					f := f
					if ui.Button(c, f.Label).FontSize(fontCaption).Padding(3, 8).Clicked() {
						a.openDownloadFormat(d.ID, d.Title, f.ID)
					}
				}
			})
		}
		// 书的详情接口直接给了整本音频，放一个播放按钮。
		if d.AudioURL != "" {
			a.bookPlayButton(c, d)
		}
		ui.Row(c).Gap(spaceSM).Children(func() {
			if ui.PrimaryButton(c, "全部下载").Clicked() {
				a.openDownload(d.ID, d.Title)
			}
			if ui.Button(c, "关闭").Clicked() {
				a.detail = nil
				a.detailID = ""
				a.detailErr = ""
				a.detailMD = ""
				a.listState.Selected = nil
				a.gridState.Selected = nil
			}
		})
		// 章节是课程有的，文字稿是书有的。
		hasChapters := len(d.Chapters) > 0
		hasDoc := d.RichTextTitle != "" && len(a.detailMD) > 0
		if hasChapters || hasDoc {
			hairline(c)
			if hasChapters {
				ui.Text(c, "章节").FontWeight(weightSemibold).FontSize(fontBody)
			}
			if hasDoc {
				ui.Text(c, d.RichTextTitle).FontWeight(weightSemibold).FontSize(fontBody)
			}
			ui.Scroll(c).Grow(1).Children(func() {
				if hasChapters {
					a.chapterList(c, d)
				}
				if hasDoc {
					markdown.View(c, a.detailMD, &a.mdOpts)
				}
			})
		}
	})
}

// bookPlayButton 是书详情里的播放按钮：图标加文字，
// 放着时变成「暂停」。
func (a *App) bookPlayButton(c *ui.Context, d *platform.Detail) {
	t := c.Theme()
	playing := a.player.StateOf(d.ID) == player.Playing
	btn := ui.ButtonBase(c).Row().Gap(spaceSM).AlignItems(ui.Center).
		Padding(spaceSM, spaceMD).Radius(t.Radius).Label("播放 " + d.Title)
	btn.Children(func() {
		icon := iconPlay
		label := "播放"
		if playing {
			icon = iconPause
			label = "暂停"
		}
		ui.Icon(c, icon).FontSize(iconMD).TextColor(t.Text)
		ui.Text(c, label).FontSize(fontBody).FontWeight(weightMedium).TextColor(t.Text)
	})
	btn.Background(hoverColor(btn, ui.RGBA(0, 0, 0, 0), t.SurfaceHover))
	if btn.Clicked() {
		a.playBook(d)
	}
}

// formatsFor 是这条内容能下的格式，按详情接口给的标志过滤。
func (a *App) formatsFor(id string) []platform.Format {
	all := a.platform().Formats(id)
	d := a.detail
	if d == nil || len(d.AvailableFormats) == 0 {
		return all
	}
	out := make([]platform.Format, 0, len(all))
	for _, f := range all {
		for _, ok := range d.AvailableFormats {
			if f.ID == ok {
				out = append(out, f)
				break
			}
		}
	}
	return out
}

// chapterList 是详情里的章节列表，一行一条，中间用细线分开。
func (a *App) chapterList(c *ui.Context, d *platform.Detail) {
	t := c.Theme()
	currentGroup := ""
	for i, ch := range d.Chapters {
		if ch.GroupID != currentGroup {
			currentGroup = ch.GroupID
			ui.Text(c, currentGroup).TextColor(t.TextMuted).FontSize(fontCaption).
				FontWeight(weightMedium).Padding(spaceSM, 0, spaceXS, 0)
		}
		ch := ch
		row := ui.Row(c).Key(d.ID+"/"+ch.ID).Transition(rowMotion(i)).
			Gap(spaceSM).Padding(spaceXS, 0).
			AlignItems(ui.Center).Children(func() {
			// 音频接口给了就能放，点一下播放/暂停。
			if ch.AudioURL != "" {
				a.chapterPlayButton(c, d.ID, ch)
			} else {
				ui.Icon(c, iconPlay).FontSize(iconSM).TextColor(t.Border)
			}
			ui.Text(c, ch.Seq).TextColor(t.TextMuted).FontSize(fontCaption).Width(28)
			ui.Text(c, ch.Title).Grow(1).SingleLine().FontSize(fontBody)
			if ch.Paid {
				label := ch.PaidLabel
				if label == "" {
					label = "需会员"
				}
				ui.Text(c, label).FontSize(fontCaption).TextColor(t.Warning)
			}
			if ch.Duration > 0 {
				ui.Text(c, media.FormatSeconds(ch.Duration)).TextColor(t.TextMuted).FontSize(fontCaption)
			}
			iconButton(c, iconDownload, "下载 "+ch.Title, func() { a.openChapterDownload(d, ch) })
		})
		if i > 0 {
			row.BorderWidth(0, 0, 1, 0).BorderColor(t.Border)
		}
	}
}

// chapterPlayButton 是章节行开头的播放按钮：放这条时变成暂停。
func (a *App) chapterPlayButton(c *ui.Context, contentID string, ch platform.Chapter) {
	t := c.Theme()
	icon := iconPlay
	if a.player.StateOf(chapterTrack(contentID, ch).Key) == player.Playing {
		icon = iconPause
	}
	color := t.TextMuted
	if icon == iconPause {
		color = t.Accent
	}
	var ic ui.Element
	btn := ui.ButtonBase(c).Padding(spaceXS).Label("播放 " + ch.Title)
	btn.Children(func() {
		ic = ui.Icon(c, icon).FontSize(iconSM)
	})
	ic.TextColor(hoverColor(ic, color, t.Text))
	if btn.Clicked() {
		a.playChapter(contentID, ch)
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

// contains 看列表里有没有这一项。
func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

// itoa 把整数转成字符串。
func itoa(n int) string {
	return strconv.Itoa(n)
}
