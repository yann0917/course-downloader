# 课程下载器

把 [樊登读书](https://www.dushu365.com/) 和 [看理想](https://www.vistopia.com.cn/) 两个下载工具并到一个桌面应用里。

界面是 Go 原生写的，MyGo 自己画在 GPU 上，**没有网页、没有 JavaScript、不用起本地服务器**，
窗口打开即用，内存占用也就几十 MB。


## ⚠️ 特别声明

**仅供个人学习使用，请尊重版权，内容版权分别为帆书 APP（樊登读书）和看理想所有，请勿传播内容！**

本工具仅用于学习交流目的，不得用于商业用途。请在下载后 24 小时内删除，支持正版！

## ✨ 界面

界面按 [ui-ux-pro-max](https://github.com/nextlevelbuilder/ui-ux-pro-max-skill) 生成的 Minimalism & Swiss 风格做的，
规范存在 [design-system/course-downloader/MASTER.md](design-system/course-downloader/MASTER.md)：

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

### 会员

看理想的很多内容是会员专享或者会员免费（会员不要钱，非会员得买）。
不是会员的话接口不会返回资源链接，下下来是空的。

所以：

- 账号菜单里能看到自己是会员还是非会员
- 详情里的章节会标出「会员专享」「会员免费」
- 下载之前会标出「需会员」

![需会员](docs/screenshots/9-download-vip.png)

## 📦 安装

### 方式一：下载预编译版本

到 [Releases](https://github.com/yann0917/course-downloader/releases) 下载对应系统的安装包：

| 系统 | 文件 | 怎么装 |
|---|---|---|
| macOS | `course-downloader-<版本>-arm64.dmg`（Apple 芯片）、`-amd64.dmg`（Intel） | 打开后把应用拖进「应用程序」 |
| Windows | `course-downloader-setup-<版本>-amd64.exe` | 双击安装，装在当前用户目录下，不需要管理员权限；ARM 设备下 `-arm64.exe` |
| Linux | `course-downloader_<版本>_amd64.deb` | Debian / Ubuntu 用 `.deb`，Fedora 用 `.rpm`；其它发行版把 `install.sh` 和 `-linux-amd64.tar.gz` 放进同一个目录，`sh install.sh` |

ARM 版 Linux 包的文件名里是 `arm64`（RPM 是 `aarch64`）。`SHA256SUMS` 是各个文件的 SHA-256。

安装包没有做代码签名和公证，第一次打开会被系统拦一下，手动放行就行：

- **macOS** —— Gatekeeper 拦下后，到「系统设置 → 隐私与安全性」里点「仍要打开」。
  没有这个按钮、或者提示应用「已损坏」时，在终端里去掉隔离属性再打开：

  ```bash
  xattr -dr com.apple.quarantine /Applications/课程下载器.app
  ```

- **Windows** —— SmartScreen 提示「Windows 已保护你的电脑」，点「更多信息 → 仍要运行」。
- **Linux** —— 包管理器不检查本地安装包的签名，不会拦。

### 自动更新

装好的应用启动 10 秒后会在后台查一次有没有新版本。有的话弹窗提示，点「立即更新」
会下载、安装，然后自动重启；点「稍后再说」这次就不打扰了，下次启动再提醒。

更新包是签过名的，应用只认签得上的。用 `.deb` / `.rpm` 装的不走这条路，
靠系统的包管理器更新。v1.0.1 和更早的版本还没有这个功能，要手动下载一次。

### 方式二：从源码构建

需要 Go 1.27.3 以上。`go tool mygo build` 会在 `build/` 下生成 `.app`（macOS）、
`.exe`（Windows）和 Linux 的可执行文件与安装包。

```bash
git clone <这个仓库>
cd course-downloader

# 打包成 .app / 安装包
go tool mygo build

# 本地开发，热重载
go tool mygo dev

# 打包
go tool mygo build

# 真连上游的测试（会真的下载文件），用的是本机配置里的密钥和令牌
LIVE=1 go test -run TestLive ./...
```

应用图标放在 `resources/icon.png`，要正方形 PNG，mygo 会自己切出各个尺寸。
形状和留白按 macOS 的规矩来：图形占画布的 80%，四角透明。

界面上的每个页面都有截图式的渲染测试（`internal/app/render_debug_test.go`），
跑一次会把各个页面存成 PNG，可以直接看画出来是什么样：

```bash
SNAPSHOT_DIR=/tmp/shots go test -run TestRenderSnapshots ./internal/app/
```

### 发新版本

版本号以 tag 为准。发版前先在 `CHANGELOG.md` 里把这次的改动写成一个小节，
标题是 `## [版本号] - 日期`：更新提示里显示的就是它，漏写了发布会失败。
然后推一个 `v` 开头的 tag 上去，GitHub Actions 会先跑测试，
再打出三个平台的安装包和更新文件，发到 Releases，装了旧版本的人会收到更新提示：

```bash
git tag v1.1.0
git push origin v1.1.0
```

想先确认打包没问题，可以在 Actions 里手动运行「发布」，只产出构建文件，不发 Release。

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

目录名跟 `mygo.json` 里的 `slug` 一致（`course-downloader`），不是显示用的名字。
开发和打包出来的版本用的是同一个地方，不会各存一份。

目录权限是 `700`，里面的文件是 `600`——config.yaml 里有 AES 密钥和令牌，
只有本人能读。

### 配置项

| 键 | 说明 |
|---|---|
| `aeskey` | 樊登读书接口的 AES 密钥，24 或 32 位。**樊登读书的平台必须要它**。安装包里不带，**密钥可联系我获取**，拿到后在「设置」里填 |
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

外部程序只有一个 **ffmpeg**，处理视频和 m3u8 分片流时要用。
PDF 默认用应用内置的引擎，不需要装任何东西。

## 📄 许可证

[MIT](./LICENSE)

## 🙏 致谢

- [樊登读书](https://www.dushu365.com/) 和 [看理想](https://www.vistopia.com.cn/) 提供内容
- [MyGo](https://github.com/egoist/mygo) 提供原生界面框架
