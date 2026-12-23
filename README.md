<div align="center">
  <img src="build/icon.png" width="112" alt="FrameToolbox 图标">
  <h1>FrameToolbox 本地工具箱</h1>
  <p>抽帧、裁剪、压缩、格式转换、合并、音频、图片、PDF —— 14 个本地媒体工具，收进一个 Windows 单文件 exe。</p>
  <p>内置 FFmpeg / Poppler，不装运行库、不装浏览器内核、不联网。</p>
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

> **TinyTools 系列**：[MusicSorter 歌单整理（桌面 / 安卓）](https://github.com/XMLRXXX/music-playlist-sorter) · [FrameToolbox 本地工具箱](https://github.com/XMLRXXX/frame-toolbox) · [FrameGrab 视频抽帧](https://github.com/XMLRXXX/frame-grab) · [ChatClean 对话清洗](https://github.com/XMLRXXX/chat-clean) · [PhoneRemote 手机遥控](https://github.com/XMLRXXX/phone-remote) · [旧版存档](https://github.com/XMLRXXX/tinytools-archive)

---

## 应用截图

<p align="center">
  <img src="docs/screenshot-home.png" width="420" alt="FrameToolbox 首页">
  <img src="docs/screenshot-tool.png" width="420" alt="FrameToolbox 视频裁剪页">
</p>

## 核心特性

- **14 个本地媒体工具**：视频 5 个、音频 4 个、图片 2 个、文档 3 个，全部在一个窗口里完成。
- **单文件、离线运行**：内置 FFmpeg 7.1 与 Poppler 26.09，不装运行库、不套浏览器内核、不联网。
- **视频预览**：视频类工具支持静帧大图 + 12 格缩略图时间轴，裁剪页支持双滑块、关键帧刻度与逐帧微调。
- **批量处理**：图片压缩、HEIC 转换、PDF 页面管理支持多文件；支持把文件或文件夹直接拖进窗口。
- **常用格式齐全**：MP4 / MKV / MOV / TS / WebM、MP3 / FLAC / WAV / M4A / OGG、JPG / PNG / WebP / HEIC 与 PDF。
- **可控的输出参数**：裁剪支持无损复制或精确重编码；压缩与格式转换提供画质档、分辨率和码率选项。
- **原生轻量界面**：Win32 + GDI 自绘，支持浅色 / 深色主题，长文件名悬停显示完整文本。

## 快速开始

| 平台 | 文件 | 系统要求 |
|---|---|---|
| Windows 桌面版 | Release 附件 [`FrameToolbox-0.8.2.exe`](https://github.com/XMLRXXX/frame-toolbox/releases/latest/download/FrameToolbox-0.8.2.exe) | Windows 10 / 11 64 位 |

下载时可同时下载 [`SHA256SUMS.txt`](https://github.com/XMLRXXX/frame-toolbox/releases/latest/download/SHA256SUMS.txt) 核对文件。

1. 下载 `FrameToolbox-0.8.2.exe` 并双击打开；单文件，无需安装。
2. 在首页选择工具 → 拖入文件 → 调整参数 → 点「开始处理」。
3. 没买代码签名证书，Windows 可能提示「未知发布者」；如果被 SmartScreen 拦住，右键 → 属性 → 勾「解除锁定」→ 确定。

## 使用说明

1. 首页按「视频 / 音频 / 图片 / 文档」四类选择工具，点击卡片进入。
2. 把文件或文件夹拖入窗口，或点选择按钮添加；视频类工具会在左侧显示预览与缩略图时间轴。
3. 设置输出格式、尺寸、画质等参数，点「开始处理」；处理日志写入 `%LOCALAPPDATA%\TinyTools\FrameToolbox\run.log`。

完整的 14 工具说明、视频预览细节、数据与日志位置、命令行见 **[docs/USAGE.md](docs/USAGE.md)**。

## 工具总表

| 分类 | 工具 | 说明 |
|---|---|---|
| 视频 · 5 | 视频抽帧 | 逐帧预览、按秒 / 按帧 / 指定时间批量抽帧、队列与 ZIP 导出 |
| | 视频裁剪 | 起止时间裁剪；无损复制或精确重编码；支持预览、双滑块与逐帧微调 |
| | 视频压缩 | 画质档 高 / 中 / 小（CRF 20 / 24 / 28），分辨率 原画 / 1080p / 720p / 480p |
| | 视频格式转换 | MP4 / MKV / MOV / TS / WebM 互转，带画面预览与编码信息 |
| | 视频合并 | 多段按顺序拼接；规格一致无损 concat，不一致自动统一重编码 |
| 音频 · 4 | 音频提取 | 从视频 / 音频取音轨：原样复制或转 WAV / MP3 / FLAC |
| | 视频转 MP3 | 128 / 192 / 320 kbps |
| | 音频合并 | 多段首尾相接；输出 MP3 / FLAC / WAV |
| | 音频格式转换 | MP3 / FLAC / WAV / M4A / OGG 互转，可选码率 |
| 图片 · 2 | 图片压缩 | 批量 JPG / PNG / WebP，质量 40–95，可转 JPG / WebP 或保持原格式 |
| | HEIC 转换 | 苹果 HEIC / HEIF 照片批量转 JPG / PNG |
| 文档 · 3 | 图片转 PDF | 多图合成 PDF，A4 居中留白或原始尺寸；列表带缩略图与逐张旋转 |
| | PDF 转图片 | 页范围导出，150 / 200 / 300 DPI，PNG / JPG |
| | PDF 页面管理 | 合并 PDF（可混入图片）、拆出指定页、删除指定页 |

已明确不做：GIF 动图、视频去水印 / 加水印 / 播放器、音频编辑、证件照、图片编辑 / 水印 / 去水印、NCM、视频解析。

## 技术栈

- **语言**：Go 1.23
- **界面**：Win32 + GDI 自绘，无 WebView、无浏览器内核
- **媒体组件**：内置 FFmpeg 7.1、Poppler 26.09、pdfcpu v0.9.1

## 开发与构建

自己编译、测试、项目结构、组成与引用与完整方案整理在 [docs/DEV.md](docs/DEV.md)（方案原文见 [docs/PLAN.md](docs/PLAN.md)）。每个版本改了什么见 [CHANGELOG.md](CHANGELOG.md)，历史版本在 [Releases](https://github.com/XMLRXXX/frame-toolbox/releases)。

欢迎提 Issue 或 PR，提交前请看 [CONTRIBUTING.md](CONTRIBUTING.md)；遇到安全问题请按 [SECURITY.md](SECURITY.md) 私下反馈。

## 免责声明

- 本项目为个人开发的开源工具，与 FFmpeg、Poppler、pdfcpu 等第三方项目无隶属或官方关联。
- 软件按「现状」提供，不保证处理结果完全准确、画质无损或兼容所有文件；批量转换 / 裁剪 / 压缩 / 删除前请自行备份原始文件。
- 内置或调用的第三方组件按其各自许可证分发，使用前请阅读对应条款。
- 因使用或无法使用本工具造成的数据丢失、输出异常或其他损失，作者不承担责任；请勿用于处理来源不明或无权处理的文件。

## License

本仓库代码 [MIT](LICENSE)。内置的 FFmpeg、Poppler、pdfcpu 等第三方组件按各自许可证分发，详见 [THIRDPARTY.md](THIRDPARTY.md)。