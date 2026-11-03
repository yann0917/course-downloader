# 课程下载器

把 [樊登读书](https://www.dushu365.com/) 和 [看理想](https://www.vistopia.com.cn/) 两个下载工具并到一个桌面应用里。

界面是 Go 原生写的，MyGo 自己画在 GPU 上，**没有网页、没有 JavaScript、不用起本地服务器**，
窗口打开即用，内存占用也就几十 MB。

原来两个项目是分开的两套：

| | fs-gui | vistopia-gui |
|---|---|---|
| 前端 | React 18 + Vite + Tailwind，跑在 Gin 起的 `:8080` 上 | Vue 3 + Vite + Tailwind，跑在 Gin 起的 `:8080` 上 |
| 接口 | `gateway-api.dushu365.com`，整段请求体和响应体 AES-ECB 加密 | `www.vistopia.com.cn`，普通 JSON，令牌走 `api_token` 查询参数 |
| 下载格式 | MP3、MP4、Markdown、PDF、思维导图 | MP3、Markdown、PDF |
| 账号 | 一套 | 另一套 |

现在它们共用一个窗口、一套界面和一套任务队列，账号仍然是分开的：
每个平台记得自己的登录状态和浏览位置，切换平台互不干扰。

## ⚠️ 特别声明

**仅供个人学习使用，请尊重版权，内容版权分别为帆书 APP（樊登读书）和看理想所有，请勿传播内容！**

本工具仅用于学习交流目的，不得用于商业用途。请在下载后 24 小时内删除，支持正版！

## ✨ 界面

界面按 [ui-ux-pro-max](https://github.com/) 生成的 Minimalism & Swiss 风格做的，
规范存在 [design-system/course-downloader/MASTER.md](design-system/course-downloader/MASTER.md)：
高对比的近黑文字、浅细的分割线、靠留白分组，
不用大圆角，也不把什么都做成按钮。

![应用图标](resources/icon.png)

![主界面](docs/screenshots/1-library.png)

整体是桌面软件的三栏结构，跟着系统的明暗和强调色走。

左边是侧边栏：

- **平台** —— 樊登读书、看理想，切换后右边整个换掉
- **分类** —— 当前平台的一级分类（樊登读书的「樊登讲书 / 非凡精读馆 / 李蕾讲经典 / 课程」，看理想的各个专栏）
- **其他** —— 下载任务、设置

右边是主区域：

- **工具栏** —— 平台标识、搜索框、网格/列表切换、账号菜单
- **筛选条** —— 子分类自己占一行，窗口窄了会自动换行，全都点得到；
  第二行是年份下拉框、数量和排序（最新 / 最热）
- **内容区** —— 网格视图是一张张封面，列表视图是一行一条；
  点一下打开右边的详情面板，可以整本下载，也可以只下某一节
- **详情面板** —— 封面、简介、**接口给的下载格式**、章节列表；
  书没有章节，接口给的是「文字稿」，正文直接显示出来

![列表视图](docs/screenshots/7-list.png)

![深色模式](docs/screenshots/8-dark.png)

![详情面板](docs/screenshots/2-detail.png)

![下载弹窗](docs/screenshots/4-download.png)

下载任务单独一页，能看到进度、成功和失败的数量，点一下就能打开下载目录。

## 📦 安装

### 方式一：下载预编译版本

`go tool mygo build` 会在 `build/` 下生成 `.app`（macOS）、`.exe`（Windows）和
Linux 的可执行文件与安装包。

### 方式二：从源码构建

需要 Go 1.27.3 以上。

```bash
git clone <这个仓库>
cd course-downloader

# 打包成 .app / 安装包
go tool mygo build

# 本地开发，热重载
go tool mygo dev

# 打包
go tool mygo build

# 真连上游的测试（会真的下载文件）
LIVE=1 go test -run TestLive ./...
```

应用图标放在 `resources/icon.png`，要正方形 PNG，mygo 会自己切出各个尺寸。
形状和留白按 macOS 的规矩来：图形占画布的 80%，四角透明。

界面上的每个页面都有截图式的渲染测试（`internal/app/render_debug_test.go`），
跑一次会把各个页面存成 PNG，可以直接看画出来是什么样：

```bash
SNAPSHOT_DIR=/tmp/shots go test -run TestRenderSnapshots ./internal/app/
```

## 🔑 登录与配置

### 登录

两个平台的账号是分开的，各登各的，互不影响。点工具栏右边的「登录」：

- **樊登读书** —— 手机号 + 验证码，或者手机号 + 密码
- **看理想** —— 手机号 + 验证码，或者手机号 + 密码

登录令牌存在系统钥匙串里（macOS 的登录钥匙串、Linux 的 Secret Service、
Windows 的凭据管理器），读的是系统加密过的版本，不是一个明文的文件。
系统没有凭据存储时退回写在 `config.yaml` 里。

### 配置文件在哪儿

配置文件**不在应用自己的目录里**，在系统的用户数据目录：

| 系统 | 位置 |
|---|---|
| macOS | `~/Library/Application Support/course-downloader/` |
| Linux | `$XDG_CONFIG_HOME/course-downloader/`（默认 `~/.config/course-downloader/`） |
| Windows | `%AppData%\course-downloader\` |

这个目录里有两个文件：

| 文件 | 说明 |
|---|---|
| `config.yaml` | 配置和令牌 |
| `window-state.json` | 窗口上次的位置和大小 |

目录名跟 `mygo.json` 里的 `slug` 保持一致（`course-downloader`），
不是显示用的名字「课程下载器」，所以开发和打包出来的版本用的是同一个地方，
不会各存一份。mygo 只在打包的时候用 slug、运行时拿不到，
有个测试盯着这两边别改岔了。

目录权限是 `700`，里面的文件是 `600`——config.yaml 里有 AES 密钥和令牌，
只有本人能读。

**为什么不放在应用目录里**：打包出来是 `.app`，装到 `/Applications` 之后
那个目录是只读的，而且 macOS 还会重签名它，往里面写东西迟早出问题。
两个原项目都是把 `config.yaml` 放在可执行文件旁边（`fs-gui` 的
`GetExecutablePath()`、`vistopia-gui` 的 `AppDir()`），移植的时候没有沿用。

在「设置 → 文件位置」里能看到配置文件的完整路径，也能直接打开。

### 配置项

| 键 | 说明 |
|---|---|
| `aeskey` | 樊登读书接口的 AES 密钥，24 或 32 位。**樊登读书的平台必须要它** |
| `ffmpeg` | ffmpeg 的位置，留空就从 `PATH` 里找。视频和 m3u8 要用 |
| `wkhtmltopdf` | wkhtmltopdf 的位置，留空就用应用内置的 PDF 引擎 |
| `outputdir` | 下载目录，留空就用系统的「下载」文件夹下面的 `课程下载器` |
| `tokens` | 两个平台的令牌，登录之后会改存进系统钥匙串 |

界面里的**设置**页能改上面每一项，不用手动编辑文件。

## 🗂 下载到哪儿

默认是系统的「下载」文件夹下面的 `课程下载器` 子目录：

| 系统 | 位置 |
|---|---|
| macOS | `~/Downloads/课程下载器` |
| Linux | `~/Downloads/课程下载器`（按 XDG 的下载目录） |
| Windows | `%USERPROFILE%\Downloads\课程下载器` |

下载的是你自己的内容，要放在看得见、找得到的地方，所以不放应用自己的目录里。
在「设置」里可以改成别的位置。

下载出来是这个样子：

```
~/Downloads/课程下载器/
├── 樊登讲书/            樊登读书的书籍，按业务类型分目录
│   └── 400128567.尽忠报国：岳飞新传.mp3
├── 非凡精读/
├── 李蕾讲经典/
├── 课程/                樊登读书的课程
│   └── 韩秀云讲经济·投资理财实践篇/
│       └── 31.AI产业：哪些人不担心被机器人淘汰？.mp3
└── 历史的新知与批判…/   看理想的课程，目录名是课程名
    ├── MP3/
    │   └── 00.发刊词：通“史”致用？.mp3
    ├── MD/
    └── PDF/
```

文件名沿用原来两个项目的规矩：去掉非法字符，超过 80 个字截断，
章节按 `序号.标题` 命名。

## 🧩 代码结构

```
course-downloader/
├── main.go                  入口，开窗口
├── mygo.json                应用的名字、标识、图标
├── resources/
│   └── icon.png             应用图标，mygo 自动切出各个尺寸
├── design-system/           界面规范（ui-ux-pro-max 生成的）
├── internal/
│   ├── platform/            两个平台共同的接口和数据模型
│   ├── fs/                  樊登读书：AES 加密的接口层、书籍和课程
│   ├── vistopia/            看理想：接口层、专栏和课程
│   ├── jobs/                下载任务队列和进度
│   ├── media/               下载、ID3 标签、ffmpeg、文件名
│   ├── htmlx/               HTML 转 Markdown、HTML 转 PDF
│   ├── aes/                 AES-ECB 加解密
│   ├── config/              配置和令牌的存放
│   └── app/                 原生界面
```

`platform` 这个包是两个平台唯一的交汇点：界面只认这里的
`Item`、`Detail`、`Chapter`、`Format`、`Progress`，两个平台各自的接口细节
都关在自己的包里。加第三个平台只要再实现一遍这个接口。

## 🔧 依赖

| 模块 | 用途 |
|---|---|
| `github.com/egoist/mygo` | 窗口和原生界面 |
| `github.com/go-resty/resty/v2` | 上游接口的 HTTP 客户端 |
| `github.com/PuerkitoBio/goquery` | HTML 解析，转 Markdown 和 PDF 要用 |
| `github.com/bogem/id3v2/v2` | 给下载的 MP3 写标签 |
| `github.com/carlos7ags/folio` | 内置的 HTML 转 PDF 引擎 |
| `github.com/SebastiaanKlippert/go-wkhtmltopdf` | 可选的 PDF 后备引擎 |
| `gopkg.in/yaml.v3` | 配置文件 |

外部程序只有一个 **ffmpeg**，处理视频和 m3u8 分片流时要用。
PDF 默认用应用内置的引擎，不需要装任何东西。

## 📄 许可证

[MIT](./LICENSE)

## 🙏 致谢

- [樊登读书](https://www.dushu365.com/) 和 [看理想](https://www.vistopia.com.cn/) 提供内容
- [MyGo](https://github.com/egoist/mygo) 提供原生界面框架
