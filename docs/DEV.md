# FrameToolbox 开发与构建

写给要改代码、自己编译或跑测试的人；普通使用看仓库根目录的 [README](../README.md)。完整功能方案见 [PLAN.md](PLAN.md)。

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

