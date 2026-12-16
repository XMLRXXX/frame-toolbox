<div align="center">
  <img src="build/icon.png" width="112" alt="FrameToolbox 图标">
  <h1>FrameToolbox 本地工具箱</h1>
  <p>抽帧、裁剪、压缩、格式转换、合并、音频、图片、PDF —— 14 个本地媒体工具，收进一个 Windows 单文件 exe。</p>
  <p>
    <a href="https://github.com/XMLRXXX/frame-toolbox/releases/latest"><img src="https://img.shields.io/github/v/release/XMLRXXX/frame-toolbox?label=release" alt="release"></a>
    <a href="https://github.com/XMLRXXX/frame-toolbox/releases"><img src="https://img.shields.io/github/downloads/XMLRXXX/frame-toolbox/total?label=downloads" alt="downloads"></a>
    <img src="https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-0078D6" alt="platform">
    <a href="LICENSE"><img src="https://img.shields.io/github/license/XMLRXXX/frame-toolbox?label=license" alt="license"></a>
    <img src="https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white" alt="Go 1.23">
    <a href="https://github.com/XMLRXXX/frame-toolbox/actions/workflows/ci.yml"><img src="https://github.com/XMLRXXX/frame-toolbox/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  </p>
  <p><a href="https://github.com/XMLRXXX/frame-toolbox/releases/latest"><b>下载最新版（GitHub Releases）</b></a></p>
</div>

> **TinyTools 系列**：[FrameToolbox 本地工具箱](https://github.com/XMLRXXX/frame-toolbox) · [FrameGrab 视频抽帧](https://github.com/XMLRXXX/frame-grab) · [ChatClean 对话清洗](https://github.com/XMLRXXX/chat-clean) · [PhoneRemote 手机遥控](https://github.com/XMLRXXX/phone-remote) · [旧版存档](https://github.com/XMLRXXX/XMLRXXX)

| 首页：14 个工具一览 | 视频裁剪：画面预览、缩略图时间轴、起止滑块 |
| :---: | :---: |
| <img src="docs/screenshot-home.png" width="420" alt="FrameToolbox 首页"> | <img src="docs/screenshot-tool.png" width="420" alt="FrameToolbox 视频裁剪页：视频预览与时间轴"> |

Windows 单文件 exe，内置 FFmpeg / Poppler，不装运行库、不装浏览器内核、不联网。当前版本 **0.7.2**，14 个工具全开，视频类工具已支持静帧画面 + 缩略图时间轴预览；完整方案见 [docs/PLAN.md](docs/PLAN.md)。

## 能做什么

| 分类 | 工具 | 说明 |
|---|---|---|
| 视频 · 5 | 视频抽帧 | 保留 FrameGrab 原界面：逐帧预览、按秒 / 按帧 / 指定时间批量抽帧、队列与 ZIP 导出 |
| | 视频裁剪 | 起止时间裁剪；无损复制或精确重编码（libx264 CRF 18）；支持画面预览、起止双滑块、关键帧刻度、逐帧微调 |
| | 视频压缩 | 画质档 高 / 中 / 小（CRF 20 / 24 / 28），分辨率 原画 / 1080p / 720p / 480p；压缩前可看画面与输出尺寸 |
| | 视频格式转换 | MP4 / MKV / MOV / TS / WebM 互转；带画面预览与编码信息 |
| | 视频合并 | 多段按顺序拼接；规格一致时无损 concat，不一致自动统一重编码（多段缩略图预览计划在 0.7.3） |
| 音频 · 4 | 音频提取 | 从视频 / 音频取音轨：原样复制或转 WAV / MP3 / FLAC；视频源可预览画面，纯音频显示占位提示 |
| | 视频转 MP3 | 128 / 192 / 320 kbps；视频源可预览画面 |
| | 音频合并 | 多段首尾相接；输出 MP3 / FLAC / WAV |
| | 音频格式转换 | MP3 / FLAC / WAV / M4A / OGG 互转，可选码率 |
| 图片 · 2 | 图片压缩 | 批量 JPG / PNG / WebP，质量 40–95，可转 JPG / WebP 或保持原格式 |
| | HEIC 转换 | 苹果 HEIC / HEIF 照片批量转 JPG / PNG |
| 文档 · 3 | 图片转 PDF | 多图合成 PDF，A4 居中留白或原始尺寸；列表带缩略图，可逐张左转 / 右转 |
| | PDF 转图片 | 页范围导出，150 / 200 / 300 DPI，PNG / JPG |
| | PDF 页面管理 | 合并 PDF（可混入图片，图片按 A4 转为页面并可逐张旋转）、拆出指定页、删除指定页 |

已明确不做：GIF 动图、视频去水印 / 加水印 / 播放器、音频编辑、证件照、图片编辑 / 水印 / 去水印、NCM、视频解析。

## 视频预览

视频裁剪、视频压缩、视频格式转换、音频提取、视频转 MP3 选中视频后，左侧会直接显示画面：

- **大图静帧 + 12 格缩略图时间轴**：点选或拖动胶片条切换时间点，先显示拼图格再替换为高清帧
- **信息条**：分辨率、帧率、时长、编码、码率、文件大小
- **视频裁剪**：起止双滑块与输入框同步；无损复制模式显示关键帧刻度与提示；`←/→` 逐帧、`Shift+←/→` 1 秒、`I/O` 设起止、双击手柄清除
- **视频压缩 / 格式转换**：右上角实时显示输出尺寸 / 目标格式
- 只抽帧显示，不播放声音，不增加播放器或解码库依赖；纯音频文件显示占位卡片

## 安装与使用

1. 到 [Releases](https://github.com/XMLRXXX/frame-toolbox/releases/latest) 下载最新版 `FrameToolbox-<版本>.exe`（如 `FrameToolbox-0.7.2.exe`）
2. 双击就能用；支持把文件或文件夹直接拖进窗口
3. 在首页选工具 → 拖入文件 → 改参数 → 点「开始处理」

没买代码签名证书，Windows 可能提示「未知发布者」。从浏览器下载的 exe 如果被 SmartScreen 拦住，右键 → 属性 → 勾「解除锁定」→ 确定。

真出问题看日志：`%LOCALAPPDATA%\TinyTools\FrameToolbox\run.log`。

## 组成与引用

- **自身实现**：工具箱首页、通用工具页，以及 14 个工具中的 13 个（视频裁剪 / 压缩 / 格式转换 / 合并，音频 4 个，图片 2 个，文档 3 个）。
- **引用 / 沿用自 FrameGrab**：本仓库从 [FrameGrab](https://github.com/XMLRXXX/frame-grab) v1.11.1 拆出；「视频抽帧」页及其抽帧逻辑、内置 FFmpeg 的释放与调用、窗口外壳与构建资源方式沿用自 FrameGrab。FrameGrab 仓库本身不受本仓库影响。
- **引用的其他同系列代码**：无。本仓库不引用 ChatClean / PhoneRemote 的代码，仅 README 互链。
- **第三方组件**：FFmpeg 7.1（GPLv3，内嵌 exe，首次使用释放）、Poppler 26.09（GPL v2/v3，仅 PDF 转图片）、pdfcpu v0.9.1（Apache-2.0）、Go 依赖 `golang.org/x/image`、`golang.org/x/text`、`go-runewidth` 等。完整许可见 [THIRDPARTY.md](THIRDPARTY.md)。

## 数据与日志

- 日志：`%LOCALAPPDATA%\TinyTools\FrameToolbox\run.log`
- 内置 FFmpeg 首次使用时释放到 `%LOCALAPPDATA%\TinyTools\FrameToolbox\ffmpeg-7.1.exe`
- 内置 Poppler（PDF 转图片）首次使用时释放到 `%LOCALAPPDATA%\TinyTools\FrameToolbox\poppler-26.09\`

## 目录结构

```
cmd/frametoolbox/       入口（窗口、命令行参数、--shot 截图自检）
internal/app/           首页、工具页、视频预览、任务队列、Win32 窗口与 GDI 绘制
internal/ffmpeg/        内嵌 FFmpeg 的释放、进度解析与各工具参数
internal/doc/           图片转 PDF、PDF 转图片（Poppler）、PDF 页面管理（pdfcpu）
build/                  app.manifest、icon.ico/png、versioninfo.json
docs/                   截图、方案
tools/                  构建前拉取 FFmpeg / Poppler 的脚本（二进制不进仓库）
licenses/               第三方许可证原文
```

## 构建

```bash
# 需要 Go 1.23+ 与 goversioninfo
go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest

# 1. 拉内置 FFmpeg（87MB，不进仓库）
tools/fetch-ffmpeg.sh
#    Windows 可用 PowerShell：
#    powershell -ExecutionPolicy Bypass -File tools\fetch-ffmpeg.ps1

# 2. 拉内置 PDF 渲染组件 Poppler（约 21MB，不进仓库）
tools/fetch-poppler.sh

# 3. 生成版本资源并编译（不要加 -s -w）
goversioninfo -64 -o cmd/frametoolbox/rsrc_windows_amd64.syso \
  -icon build/icon.ico -manifest build/app.manifest build/versioninfo.json
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "-H=windowsgui -X main.version=$(cat VERSION)" \
  -o FrameToolbox.exe ./cmd/frametoolbox
```

Windows 本机也可直接运行 `build.bat`。**不要加 `-s -w`**：剥掉符号表的 Go 程序容易被国产杀软按「代码混淆器 / 加壳」误报。

测试：`go test ./internal/ffmpeg ./internal/doc`。

## 命令行

沿用 FrameGrab 的三个子命令：`FrameToolbox.exe --probe / --frame / --zip`（详见 [FrameGrab README](https://github.com/XMLRXXX/frame-grab#命令行)）。

## 参与贡献

欢迎提 Issue 或 PR，提交前请看 [CONTRIBUTING.md](CONTRIBUTING.md)；遇到安全问题请按 [SECURITY.md](SECURITY.md) 私下反馈。每个版本改了什么见 [CHANGELOG.md](CHANGELOG.md)，历史版本在 [Releases](https://github.com/XMLRXXX/frame-toolbox/releases)。

## License

本仓库代码 [MIT](LICENSE)。内置的 FFmpeg、Poppler、pdfcpu 等第三方组件按各自许可证分发，详见 [THIRDPARTY.md](THIRDPARTY.md)。