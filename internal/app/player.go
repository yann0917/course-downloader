package app

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/platform"
	"github.com/yann0917/course-downloader/internal/player"
)

// 底部播放条的高度。
const playerBarHeight = 56

// speedPresets 是倍速按钮里给的几挡。
var speedPresets = []float64{0.75, 1, 1.25, 1.5, 2}

// chapterTrack 把一节变成播放器能放的一条音频。
func chapterTrack(contentID string, ch platform.Chapter) player.Track {
	return player.Track{
		Key:   contentID + "/" + ch.ID,
		Title: ch.Title,
		URL:   ch.AudioURL,
	}
}

// playChapter 点一节的播放：放的就是这条就暂停/继续，不是就开始放。
// 详情里能放的节按顺序排成连播列表，上一条/下一条就在队里切。
func (a *App) playChapter(contentID string, ch platform.Chapter) {
	if ch.AudioURL == "" {
		return
	}
	track := chapterTrack(contentID, ch)
	a.queue = nil
	if a.detail != nil && a.detail.ID == contentID {
		for _, c := range a.detail.Chapters {
			if c.AudioURL != "" {
				a.queue = append(a.queue, chapterTrack(contentID, c))
			}
		}
	}
	if len(a.queue) == 0 {
		a.queue = []player.Track{track}
	}
	a.queuePos = 0
	for i, t := range a.queue {
		if t.Key == track.Key {
			a.queuePos = i
			break
		}
	}
	a.player.Toggle(track)
}

// playBook 点书的播放：整本内容的音频就是一条，队里没有别的可切。
func (a *App) playBook(d *platform.Detail) {
	if d.AudioURL == "" {
		return
	}
	track := player.Track{Key: d.ID, Title: d.Title, URL: d.AudioURL}
	a.queue = []player.Track{track}
	a.queuePos = 0
	a.player.Toggle(track)
}

// playQueueStep 往前（-1）或往后（+1）切队里的一条，出了队就原地不动。
func (a *App) playQueueStep(step int) {
	np := a.queuePos + step
	if np < 0 || np >= len(a.queue) {
		return
	}
	a.queuePos = np
	a.player.Toggle(a.queue[np])
}

// queueStepFunc 返回往 step 方向切一条的动作，
// 队里没有那条就是 nil，按钮灰着不可点。
func (a *App) queueStepFunc(step int) func() {
	np := a.queuePos + step
	if np < 0 || np >= len(a.queue) {
		return nil
	}
	return func() { a.playQueueStep(step) }
}

// setVolume 把音量记下来发给播放器；拖着滑块和点静音都走这里。
func (a *App) setVolume(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	if v > 0 {
		a.volumeBeforeMute = v
	}
	a.volume = v
	a.player.SetVolume(v)
}

// toggleMute 点音量图标：静音和取消静音之间切。
func (a *App) toggleMute() {
	if a.volume > 0 {
		a.setVolume(0)
		return
	}
	v := a.volumeBeforeMute
	if v <= 0 {
		v = 1
	}
	a.setVolume(v)
}

// playerBar 是底部的播放条：上一条/播放/下一条、快进快退、
// 音量、进度滑块、时长和倍速。没放东西的时候整条不显示。
func (a *App) playerBar(c *ui.Context) {
	track := a.player.Current()
	if track.Key == "" {
		return
	}
	if a.player.Err() != "" {
		a.playerErrorBar(c, track)
		return
	}
	t := c.Theme()

	bar := ui.Row(c).Key("播放条").Transition(barMotion).
		FillWidth().Height(playerBarHeight).PaddingX(spaceXL).Gap(spaceMD).
		AlignItems(ui.Center).Background(t.Surface).BorderWidth(1, 0, 0, 0).BorderColor(t.Border)
	bar.Children(func() {
		// 放着显示暂停，其余时候（暂停、取音频、出错）显示播放。
		icon := iconPlay
		if a.player.StateOf(track.Key) == player.Playing {
			icon = iconPause
		}
		iconButton(c, iconPrev, "上一条", a.queueStepFunc(-1))
		iconButton(c, icon, "播放/暂停 "+track.Title, func() { a.player.Toggle(track) })
		iconButton(c, iconNext, "下一条", a.queueStepFunc(1))

		if a.player.StateOf(track.Key) == player.Loading {
			// 音频还在取回本地的路上，进度还没东西可画。
			ui.Spinner(c).Label("正在加载 " + track.Title)
			ui.Text(c, track.Title).Grow(1).SingleLine().FontSize(fontBody)
			iconButton(c, iconClose, "收起播放条", func() { a.closePlayer() })
			return
		}

		pos := a.player.Position()
		dur := a.player.Duration()
		// 拖着滑块的时候别拿播放位置盖掉手上的值。
		if !a.scrubHeld && dur > 0 {
			a.scrub = pos.Seconds() / dur.Seconds()
		}
		if !(a.scrub >= 0 && a.scrub <= 1) {
			a.scrub = 0
		}

		// 快退快进各 15 秒，audio 那边自己会把位置夹在头尾里。
		if ui.Button(c, "-15秒").FontSize(fontCaption).Padding(2, 8).Clicked() {
			back := pos - 15*time.Second
			if back < 0 {
				back = 0
			}
			a.player.Seek(back)
		}
		if ui.Button(c, "+15秒").FontSize(fontCaption).Padding(2, 8).Clicked() {
			a.player.Seek(pos + 15*time.Second)
		}

		// 音量：图标点一下静音，滑块拖音量。
		volIcon := iconVolume
		if a.volume <= 0 {
			volIcon = iconVolumeOff
		}
		iconButton(c, volIcon, "静音", func() { a.toggleMute() })
		if ui.Slider(c, &a.volume, 0, 1).Width(80).Changed() {
			a.setVolume(a.volume)
		}

		sl := ui.Slider(c, &a.scrub, 0, 1).Grow(1)
		// 按上就算在拖：Pressed 从按住那一帧就是真，
		// Dragging 要挪过几像素、识别器认了才算，按住不动的那段是空的。
		a.scrubHeld = sl.Pressed() || sl.Dragging()
		if sl.Changed() {
			// 拖到时长的一小段：比例乘时长本身（纳秒数），
			// 不能拿 Seconds() 的结果转 Duration，那会把秒当纳秒，一拖就跳回开头。
			a.player.Seek(time.Duration(float64(dur) * a.scrub))
		}
		ui.Textf(c, "%s / %s", formatClock(pos), formatClock(dur)).FontSize(fontCaption).
			TextColor(t.TextMuted).Width(108).SingleLine()

		// 倍速：按钮上写着当前的，点开菜单换挡。
		ui.MenuButton(c, formatSpeed(a.player.Speed()), func(m *ui.Menu) {
			for _, s := range speedPresets {
				if m.Item(formatSpeed(s)).Chosen() {
					a.player.SetSpeed(s)
				}
			}
		})

		iconButton(c, iconClose, "收起播放条", func() { a.closePlayer() })
	})
}

// playerErrorBar 是放不起来的时候的说法：出错的这条还在条上，
// 点播放重试，点叉收掉。
func (a *App) playerErrorBar(c *ui.Context, track player.Track) {
	t := c.Theme()
	ui.Row(c).Key("播放错误").Transition(barMotion).
		FillWidth().Height(playerBarHeight).PaddingX(spaceXL).Gap(spaceMD).
		AlignItems(ui.Center).Background(t.Surface).BorderWidth(1, 0, 0, 0).BorderColor(t.Border).
		Children(func() {
			ui.Icon(c, iconAlert).FontSize(iconSM).TextColor(t.Danger)
			ui.Text(c, track.Title+" 播放失败").FontSize(fontBody).Grow(1).SingleLine()
			ui.Text(c, a.player.Err()).FontSize(fontCaption).TextColor(t.Danger).Grow(2).SingleLine()
			if ui.Button(c, "重试").FontSize(fontCaption).Padding(2, 8).Clicked() {
				a.player.Toggle(track)
			}
			iconButton(c, iconClose, "收起播放条", func() { a.closePlayer() })
		})
}

// closePlayer 把播放条收掉。
func (a *App) closePlayer() {
	a.player.Stop()
}

// formatSpeed 把倍速写成 1x、1.25x 这样。
func formatSpeed(s float64) string {
	return strconv.FormatFloat(s, 'f', -1, 64) + "x"
}

// formatClock 把时长写成 mm:ss，超过一小时是 h:mm:ss。
func formatClock(d time.Duration) string {
	s := int(d.Seconds())
	if s < 0 {
		s = 0
	}
	h := s / 3600
	m := (s % 3600) / 60
	sec := s % 60
	if h > 0 {
		return itoa(h) + ":" + pad2(m) + ":" + pad2(sec)
	}
	return pad2(m) + ":" + pad2(sec)
}

// pad2 把数补成两位。
func pad2(n int) string {
	if n < 10 {
		return "0" + itoa(n)
	}
	return itoa(n)
}
