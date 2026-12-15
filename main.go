// 课程下载器：把樊登读书和看理想的内容下载工具并到一个窗口里。
//
// 两个平台接口不同、账号也不同，界面把它们放在同一个侧边栏里切换，
// 每个平台记住自己的登录状态和浏览位置。
package main

import (
	"log"

	"github.com/egoist/mygo"

	"github.com/yann0917/course-downloader/internal/app"
	"github.com/yann0917/course-downloader/internal/config"
)

func main() {
	if err := config.Load(); err != nil {
		log.Printf("读取配置失败: %v", err)
	}
	// 显示模式在窗口出来之前定好，标题栏这些原生外观从第一帧就跟着它。
	mygo.Theme.SetSource(mygo.ThemeSource(config.ThemeOrSystem()))
	// 窗口状态跟配置放在一起，应用的数据都在一个目录里。
	mygo.App.SetWindowStateStore(config.WindowStateStore())
	a := app.New()
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     "课程下载器",
			Width:     1180,
			Height:    760,
			MinWidth:  920,
			MinHeight: 600,
			// 窗口打开在用户上次关掉它的地方。
			StateKey: "main",
			// 窗口里显示的是 MyGo 自己画的界面，不是网页。
			Content: a.View(),
		})
		a.SetWindow(win)
		a.Start()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
