package app

import (
	"sync"

	"github.com/egoist/mygo/ui"

	"github.com/yann0917/course-downloader/internal/media"
)

// imageCache 缓存封面图。封面在后台下载，下载好了再通知界面重画。
type imageCache struct {
	mu      sync.Mutex
	images  map[string]ui.ImageSource
	fetched map[string]bool
	notify  func()
}

// newImageCache 创建一个封面缓存。
func newImageCache() *imageCache {
	return &imageCache{
		images:  map[string]ui.ImageSource{},
		fetched: map[string]bool{},
	}
}

// SetNotify 设置下载完成后的回调。
func (ic *imageCache) SetNotify(fn func()) {
	ic.mu.Lock()
	ic.notify = fn
	ic.mu.Unlock()
}

// get 返回已经下好的封面图，没有就返回 nil。
func (ic *imageCache) get(url string) ui.ImageSource {
	if url == "" {
		return nil
	}
	ic.mu.Lock()
	defer ic.mu.Unlock()
	return ic.images[url]
}

// fetch 在后台把封面图下下来。
func (ic *imageCache) fetch(url string) {
	ic.mu.Lock()
	if ic.fetched[url] {
		ic.mu.Unlock()
		return
	}
	ic.fetched[url] = true
	notify := ic.notify
	ic.mu.Unlock()

	go func() {
		data, err := media.FetchBytes(url)
		if err != nil {
			return
		}
		src, err := ui.DecodeImage(data)
		if err != nil {
			return
		}
		ic.mu.Lock()
		ic.images[url] = src
		ic.mu.Unlock()
		if notify != nil {
			notify()
		}
	}()
}
