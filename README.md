# FrameToolbox 本地工具箱

TinyTools 出品的 Windows 单文件本地媒体工具箱：抽帧、裁剪、压缩、格式转换、合并、音频、图片、PDF 都在这一个 exe 里，内置 ffmpeg，不装运行库、不装浏览器内核、不联网。

从 [FrameGrab 视频抽帧](https://github.com/XMLRXXX/frame-grab) v1.11.1 拆出的独立仓库；两仓库独立发版，FrameGrab 的抽帧功能保持原样（1.11.2 仅更换图标），本仓库版本号从 0.1.0 起。

> 状态：**0.6.1** 已发布（14 个工具全开），完整方案见 [docs/PLAN.md](docs/PLAN.md)。

> 同系列：[FrameGrab 视频抽帧](https://github.com/XMLRXXX/frame-grab) · [ChatClean 对话清洗](https://github.com/XMLRXXX/chat-clean) · [PhoneRemote 手机遥控](https://github.com/XMLRXXX/phone-remote)

[![platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-0078D6)](https://github.com/XMLRXXX/frame-toolbox/releases/latest)
[![license](https://img.shields.io/github/license/XMLRXXX/frame-toolbox?label=license)](LICENSE)

## 组成与引用

- **自身实现**：工具箱首页、通用工具页，以及 14 个工具中的 13 个（视频裁剪 / 压缩 / 格式转换 / 合并，音频 4 个，图片 2 个，文档 3 个）。
- **引用 / 沿用自 FrameGrab**：本仓库从 [FrameGrab](https://github.com/XMLRXXX/frame-grab) v1.11.1 拆出；「视频抽帧」页及其抽帧逻辑、内置 FFmpeg 的释放与调用、窗口外壳与构建资源方式沿用自 FrameGrab。FrameGrab 仓库本身不受本仓库影响。
- **引用的其他同系列代码**：无。本仓库不引用 ChatClean / PhoneRemote 的代码，仅 README 互链。
- **第三方组件**：FFmpeg 7.1（GPLv3，内嵌 exe，首次使用释放）、Poppler 26.09（GPL v2/v3，仅 PDF 转图片）、pdfcpu v0.9.1（Apache-2.0）、Go 依赖 `golang.org/x/image`、`golang.org/x/text`、`go-runewidth` 等。完整许可见 [THIRDPARTY.md](THIRDPARTY.md)。

## 工具

| 分类 | 工具 |
|---|---|
| 视频 | 视频抽帧（原 FrameGrab 界面）、视频裁剪、视频压缩、视频格式转换、视频合并 |
| 音频 | 音频提取、视频转 MP3、音频合并、音频格式转换 |
| 图片 | 图片压缩、HEIC 转换 |
| 文档 | 图片转 PDF、PDF 转图片、PDF 页面管理 |

## 构建

```bash
# 1. 拉内置 ffmpeg 放进 internal/ffmpeg/bin/（87MB，不进仓库）
tools/fetch-ffmpeg.sh

# 2. 拉内置 PDF 渲染组件 poppler（约 21MB，不进仓库）
tools/fetch-poppler.sh

# 3. 生成版本资源并编译（不要加 -s -w）
goversioninfo -64 -o cmd/frametoolbox/rsrc_windows_amd64.syso -icon build/icon.ico -manifest build/app.manifest build/versioninfo.json
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H=windowsgui -X main.version=$(cat VERSION)" -o FrameToolbox.exe ./cmd/frametoolbox
```

Windows 本机可直接跑 `build.bat`。

## 数据与日志

- 日志：`%LOCALAPPDATA%\TinyTools\FrameToolbox\run.log`
- 内置 ffmpeg 首次使用时释放到 `%LOCALAPPDATA%\TinyTools\FrameToolbox\ffmpeg-7.1.exe`
- 内置 poppler（PDF 转图片）首次使用时释放到 `%LOCALAPPDATA%\TinyTools\FrameToolbox\poppler-26.09\`

## 命令行

沿用 FrameGrab 的三个子命令，`FrameToolbox.exe --probe / --frame / --zip`（详见原仓库 README）。

## 第三方组件与许可

内置的 FFmpeg、Poppler（PDF 转图片）、pdfcpu 等组件的许可说明见 [THIRDPARTY.md](THIRDPARTY.md)。
