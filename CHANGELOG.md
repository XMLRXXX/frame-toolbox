# 更新日志

## 0.5.0（2026-12-16）

体验与稳健性完善：

- HEIC 转换：用真实 HEIC 样张（libheif example.heic，1280×854）实测通过，JPG / PNG 均正常；输出加 `-update 1` 消除 ffmpeg 图像序列告警
- 图片压缩：改格式时状态文案改为「已转换」，转换后体积未变小时明确提示「（体积未变小）」
- 工具页：未选择文件时「开始处理」按钮置灰不可点；返回按钮留白加宽
- `--view <工具id>` 无文件时也能直接打开对应工具页（用于整页截图自检）
- 新增 [THIRDPARTY.md](THIRDPARTY.md) 与 licenses/GPL-2.0.txt，写明 FFmpeg / Poppler / pdfcpu 等第三方组件许可

## 0.4.0（2026-12-16）

- 文档 3 个工具全部上线：
  - 图片转 PDF：纯 Go 生成，JPEG 原样嵌入、PNG/WebP 转 JPEG 嵌入，支持 A4 居中留白 / 原始尺寸两种版式
  - PDF 转图片：内嵌 poppler 26.09（首次使用自动释放），支持 150/200/300 DPI、PNG/JPG、页码范围导出
  - PDF 页面管理：合并（支持混入图片）、拆出指定页、删除指定页（pdfcpu）
- 新增 `tools/fetch-poppler.sh` 生成内嵌的 poppler 运行时包
- 首页分组计数宽度修正

## 0.3.0（2026-12-16）

- 图片 2 个工具上线：
  - 图片压缩：批量压缩 JPG / PNG / WebP，质量 40–95 滑杆，可转 WebP / JPG 或保持原格式；PNG 透明通道转 JPEG 时铺白底
  - HEIC 转换：把苹果 HEIC / HEIF 照片批量转成 JPG / PNG（依赖内置 ffmpeg 的 HEIF 解码）
- 修复纯音频文件媒体探测（mp3 / m4a 等无视频轨文件之前被判为读不出）

## 0.2.0（2026-12-16）

- 音频 4 个工具上线：
  - 音频提取：从视频 / 音频取音轨，可选原样复制或转 WAV
  - 视频转 MP3：可选 128 / 192 / 320 kbps
  - 音频合并：多段音频首尾相接，统一 48 kHz 立体声重采样后合并
  - 音频格式转换：MP3 / FLAC / WAV / M4A / OGG 互转，可选码率

## 0.1.0（2026-12-16）

- 从 FrameGrab 拆出 FrameToolbox 工具箱
- 新建独立仓库，沿用 frame-grab v1.11.1 的外壳（Win32 + GDI 自绘、内置 ffmpeg 7.1），模块名改为 `tinytools/frame-toolbox`
- 程序标识全部换成自己的：窗口类 `FrameToolboxNativeWnd`、窗口标题「FrameToolbox 本地工具箱」、单实例锁、数据目录 `%LOCALAPPDATA%\TinyTools\FrameToolbox`
- 版本号从 0.1.0 起；完整方案见 docs/PLAN.md
- 首页：分类胶囊（全部 / 视频 / 音频 / 图片 / 文档）+ 分组卡片网格（自适应列数、悬停 / 按压反馈、滚动、滚轮、Esc 返回）
- 通用工具页：拖放 / 选择文件（单文件卡、多文件列表 ↑↓✕）、参数 chip / 文本 / 滑杆、输出路径冲突自动另存 `_2`、进度百分比与取消、完成后「打开文件 / 打开文件夹 / 再做一个」
- 视频 4 个工具上线：视频裁剪（无损复制 / 精确重编码，时间码起止）、视频压缩（CRF 20/24/28、分辨率档位）、视频格式转换（MP4 / MKV / MOV / TS / WebM）、视频合并（参数一致无损合并，不一致先统一转码再合并）
- 保留原 FrameGrab 视频抽帧页与 `--probe / --frame / --zip` 命令行
