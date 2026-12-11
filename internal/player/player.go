// Package player 一次放一条音频：把地址取回本地缓存，
// 用 mygo 的 audio 放出来，界面上点一下播放、再点一下暂停。
package player

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
	// 注册 MP3 解码。
	_ "github.com/egoist/mygo/audio/mp3"

	"github.com/yann0917/course-downloader/internal/config"
	"github.com/yann0917/course-downloader/internal/media"
)

// State 是播放器的状态。
type State int

const (
	// Idle 没放东西，或者上次没放起来（出错时 Err 里有原因）。
	Idle State = iota
	// Loading 正在把音频取回本地。
	Loading
	// Playing 正在放。
	Playing
	// Paused 暂停中，再点一下接着放。
	Paused
)

// Track 是一条能播放的音频。
type Track struct {
	// Key 是唯一标识，界面上靠它认出「放的就是这条」。
	Key string
	// Title 是显示的名字。
	Title string
	// URL 是音频地址。
	URL string
}

// Manager 管当前这一条：取回来、放出来、暂停继续。
type Manager struct {
	mu     sync.Mutex
	track  Track
	state  State
	err    string
	player *audio.Player
	cancel context.CancelFunc
	seq    int
	notify func()
	// trackEnd 是一条自然放完时的回调，连播接着放下一条用。
	trackEnd func()
	// volume 和 speed 是音量（0 到 1）和倍速（1 是原速），
	// 这一条和新放的每一条都用它，换条不变。
	volume float64
	speed  float64
}

// New 创建一个播放器。
func New() *Manager {
	m := &Manager{volume: 1, speed: 1}
	go m.loop()
	return m
}

// loop 每 500ms 报一次进度，只在放着的时候报，不然界面不动。
func (m *Manager) loop() {
	tk := time.NewTicker(500 * time.Millisecond)
	defer tk.Stop()
	for range tk.C {
		m.mu.Lock()
		playing := m.state == Playing
		m.mu.Unlock()
		if playing {
			m.Notify()
		}
	}
}

// SetNotify 设置状态变化时的回调。回调在后台线程上被调用，
// 它应该安排一次界面刷新。
func (m *Manager) SetNotify(fn func()) {
	m.mu.Lock()
	m.notify = fn
	m.mu.Unlock()
}

// Notify 通知界面刷新。
func (m *Manager) Notify() {
	m.mu.Lock()
	fn := m.notify
	m.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// Current 返回放的一条，没有时是零值。
func (m *Manager) Current() Track {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.track
}

// StateOf 返回某条的播放状态，不是当前这条就是 Idle。
func (m *Manager) StateOf(key string) State {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.track.Key != key {
		return Idle
	}
	return m.state
}

// Err 返回当前这条的出错信息，没出错就是空。
func (m *Manager) Err() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.err
}

// Position 返回放到了哪里。
func (m *Manager) Position() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.player == nil {
		return 0
	}
	return m.player.Position()
}

// Duration 返回这条音频多长，还没放起来时是 0。
func (m *Manager) Duration() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.player == nil {
		return 0
	}
	return m.player.Duration()
}

// Seek 跳到 t。
func (m *Manager) Seek(t time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.player != nil {
		m.player.Seek(t)
	}
}

// SetVolume 设音量，0 静音，1 原声。现在放的和之后放的每一条都用它。
func (m *Manager) SetVolume(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	m.mu.Lock()
	m.volume = v
	if m.player != nil {
		m.player.SetVolume(v)
	}
	m.mu.Unlock()
	m.Notify()
}

// Volume 返回当前音量。
func (m *Manager) Volume() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.volume
}

// SetSpeed 设倍速，1 是原速。现在放的和之后放的每一条都用它。
func (m *Manager) SetSpeed(s float64) {
	if s <= 0 {
		return
	}
	m.mu.Lock()
	m.speed = s
	if m.player != nil {
		m.player.SetSpeed(s)
	}
	m.mu.Unlock()
	m.Notify()
}

// Speed 返回当前倍速。
func (m *Manager) Speed() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.speed
}

// SetOnTrackEnd 设置一条自然放完时的回调，在后台线程上被调用。
// 连播靠它接队里的下一条；没有下一条就停在暂停上。
func (m *Manager) SetOnTrackEnd(fn func()) {
	m.mu.Lock()
	m.trackEnd = fn
	m.mu.Unlock()
}

// Stop 收掉当前这条，播放条跟着消失。
func (m *Manager) Stop() {
	m.mu.Lock()
	m.stopLocked()
	m.track = Track{}
	m.state = Idle
	m.err = ""
	m.mu.Unlock()
	m.Notify()
}

// Toggle 点一下：放的不是这条就开始放它，
// 是这条就在放着和暂停之间切换。
func (m *Manager) Toggle(t Track) {
	m.mu.Lock()
	if m.track.Key != t.Key {
		m.mu.Unlock()
		m.play(t)
		return
	}
	switch m.state {
	case Playing:
		m.player.Pause()
		m.state = Paused
	case Paused:
		m.player.Play()
		m.state = Playing
	case Idle:
		// 上次没放起来，再点一次重试。
		m.mu.Unlock()
		m.play(t)
		return
	}
	m.mu.Unlock()
	m.Notify()
}

// play 开始放一条：先把音频取回本地缓存，再交给 audio 放。
func (m *Manager) play(t Track) {
	m.mu.Lock()
	m.stopLocked()
	m.seq++
	seq := m.seq
	m.track = t
	m.state = Loading
	m.err = ""
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.mu.Unlock()
	m.Notify()

	go func() {
		file, err := m.fetch(ctx, t.URL)
		m.mu.Lock()
		if m.seq != seq {
			// 期间点了别的，这次的结果丢掉。
			m.mu.Unlock()
			return
		}
		if err == nil {
			f, openErr := os.Open(file)
			if openErr == nil {
				m.player, err = audio.OpenStream(f)
			} else {
				err = openErr
			}
		}
		if err != nil {
			// 缓存坏了就删掉，下次点重新取。
			_ = os.Remove(file)
			m.state = Idle
			m.err = err.Error()
			m.mu.Unlock()
			m.Notify()
			return
		}
		m.player.SetVolume(m.volume)
		m.player.SetSpeed(m.speed)
		m.player.Play()
		m.state = Playing
		pl := m.player
		m.mu.Unlock()
		// 放完了把状态停在暂停上：图标变回播放，
		// 再点一下 audio 会从头放。要连播的话回调会接下一条，
		// 下一条开始放 seq 就变了，这边停下的状态留不住也无所谓。
		pl.OnEnd(func() {
			m.mu.Lock()
			if m.seq != seq {
				m.mu.Unlock()
				return
			}
			m.state = Paused
			fn := m.trackEnd
			m.mu.Unlock()
			m.Notify()
			if fn != nil {
				fn()
			}
		})
		m.Notify()
	}()
}

// stopLocked 停掉现在的一切，调用时已经拿着锁。
func (m *Manager) stopLocked() {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	if m.player != nil {
		m.player.Close()
		m.player = nil
	}
}

// fetch 把音频取回本地缓存，返回文件路径。
// mp3 直接下；m3u8 这类分片流播放器放不了，交给 ffmpeg 先转成 mp3。
func (m *Manager) fetch(ctx context.Context, rawURL string) (string, error) {
	dir := filepath.Join(config.Dir(), "player-cache")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, media.Md5(rawURL)+".mp3")
	if media.GetUrlExt(rawURL) == ".mp3" {
		if _, err := media.Download(ctx, path, rawURL); err != nil {
			return "", err
		}
		return path, nil
	}
	if media.FileExists(path) {
		return path, nil
	}
	return path, media.TranscodeAudio(ctx, rawURL, path)
}
