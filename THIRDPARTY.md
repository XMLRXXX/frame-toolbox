# 第三方组件与许可

FrameToolbox 自身代码见 [LICENSE](LICENSE)。程序内还包含 / 会释放以下第三方组件：

| 组件 | 版本 | 许可 | 使用方式 |
|---|---|---|---|
| [FFmpeg](https://ffmpeg.org/)（GyanD/codexffmpeg essentials build） | 7.1 | GPL v3 | 以独立进程 `ffmpeg-7.1.exe` 调用，未修改源码；首次使用时释放到 `%LOCALAPPDATA%\TinyTools\FrameToolbox\` |
| [Poppler](https://poppler.freedesktop.org/)（pdftoppm-windows） | 26.09.0 | GPL v2/v3（本项目按 GPL v2 分发，见 [licenses/GPL-2.0.txt](licenses/GPL-2.0.txt)） | 以独立进程 `pdftoppm.exe` 调用，未修改；压缩包内嵌在 exe 中，首次用「PDF 转图片」时释放到 `%LOCALAPPDATA%\TinyTools\FrameToolbox\poppler-26.09\` |
| [pdfcpu](https://github.com/pdfcpu/pdfcpu) | v0.9.1 | Apache-2.0 | 以 Go 依赖形式链接进程序，用于 PDF 合并 / 拆页 / 删页 |
| Go 标准库及依赖（golang.org/x/text、go-runewidth、hhrutter/lzw、hhrutter/tiff、pkg/errors、yaml.v2 等） | 见 go.mod | BSD / MIT / Apache-2.0 | 链接进程序 |

说明：

- Poppler、FFmpeg 均以独立可执行文件形式随程序分发，对应源码可从上方官网获取。
- Poppler 的 GPL-2.0 许可全文放在仓库 `licenses/GPL-2.0.txt`（FFmpeg 的 GPL v3 全文见 ffmpeg.org）。
- 本程序不修改上述第三方组件的源码。
