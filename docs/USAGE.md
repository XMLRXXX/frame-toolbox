# FrameToolbox 使用说明

本文档收口 README 之外的详细说明：14 个工具的功能范围、视频预览、安装与使用、数据与日志位置、命令行。项目总览见 [README](../README.md)，源码构建见 [DEV.md](DEV.md)。

## 能做什么

| 分类 | 工具 | 说明 |
|---|---|---|
| 视频 · 5 | 视频抽帧 | 保留 FrameGrab 原界面：逐帧预览、按秒 / 按帧 / 指定时间批量抽帧、队列与 ZIP 导出 |
| | 视频裁剪 | 起止时间裁剪；无损复制或精确重编码（libx264 CRF 18）；支持画面预览、起止双滑块、关键帧刻度、逐帧微调 |
| | 视频压缩 | 画质档 高 / 中 / 小（CRF 20 / 24 / 28），分辨率 原画 / 1080p / 720p / 480p；压缩前可看画面与输出尺寸 |
| | 视频格式转换 | MP4 / MKV / MOV / TS / WebM 互转；带画面预览与编码信息 |
| | 视频合并 | 多段按顺序拼接；规格一致时无损 concat，不一致自动统一重编码 |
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

1. 到 [Releases](https://github.com/XMLRXXX/frame-toolbox/releases/latest) 下载最新版 `FrameToolbox-<版本>.exe`（如 `FrameToolbox-0.8.2.exe`）
2. 双击就能用；支持把文件或文件夹直接拖进窗口
3. 在首页选工具 → 拖入文件 → 改参数 → 点「开始处理」

没买代码签名证书，Windows 可能提示「未知发布者」。从浏览器下载的 exe 如果被 SmartScreen 拦住，右键 → 属性 → 勾「解除锁定」→ 确定。

真出问题看日志：`%LOCALAPPDATA%\TinyTools\FrameToolbox\run.log`。

## 数据与日志

- 日志：`%LOCALAPPDATA%\TinyTools\FrameToolbox\run.log`
- 内置 FFmpeg 首次使用时释放到 `%LOCALAPPDATA%\TinyTools\FrameToolbox\ffmpeg-7.1.exe`
- 内置 Poppler（PDF 转图片）首次使用时释放到 `%LOCALAPPDATA%\TinyTools\FrameToolbox\poppler-26.09\`

## 命令行

沿用 FrameGrab 的三个子命令：`FrameToolbox.exe --probe / --frame / --zip`（详见 [FrameGrab 使用说明](https://github.com/XMLRXXX/frame-grab/blob/main/docs/USAGE.md#命令行)）。