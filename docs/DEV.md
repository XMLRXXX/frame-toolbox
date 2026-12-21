# FrameToolbox 开发与构建

写给要改代码、自己编译或跑测试的人；普通使用看仓库根目录的 [README](../README.md)。完整功能方案见 [PLAN.md](PLAN.md)。

## 目录结构

```
cmd/frametoolbox/       入口（窗口、命令行参数、--shot 截图自检）
internal/app/           首页、工具页、视频预览、任务队列、Win32 窗口与 GDI 绘制（theme.go / theme_windows.go 为主题 token 与系统深浅色同步）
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

## 组成与引用

- **自身实现**：工具箱首页、通用工具页，以及 14 个工具中的 13 个（视频裁剪 / 压缩 / 格式转换 / 合并，音频 4 个，图片 2 个，文档 3 个）。
- **引用 / 沿用自 FrameGrab**：本仓库从 [FrameGrab](https://github.com/XMLRXXX/frame-grab) v1.11.1 拆出；「视频抽帧」页及其抽帧逻辑、内置 FFmpeg 的释放与调用、窗口外壳与构建资源方式沿用自 FrameGrab。FrameGrab 仓库本身不受本仓库影响。
- **引用的其他同系列代码**：无。本仓库不引用 ChatClean / PhoneRemote 的代码，仅 README 互链。
- **第三方组件**：FFmpeg 7.1（GPLv3，内嵌 exe，首次使用释放）、Poppler 26.09（GPL v2/v3，仅 PDF 转图片）、pdfcpu v0.9.1（Apache-2.0）、Go 依赖 `golang.org/x/image`、`golang.org/x/text`、`go-runewidth` 等。完整许可见 [THIRDPARTY.md](../THIRDPARTY.md)。

