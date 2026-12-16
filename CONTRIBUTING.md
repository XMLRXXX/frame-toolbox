# 参与贡献

FrameToolbox 是 TinyTools 系列中的一个独立仓库，欢迎提 Issue、修 Bug、补文档。

## 提 Issue

- 先搜一下已有 Issue，避免重复。
- Bug 请写清：Windows 版本、软件版本、复现步骤、期望结果、实际结果；有日志请贴 `%LOCALAPPDATA%\TinyTools\FrameToolbox\run.log` 相关几行（注意打码隐私路径）。
- 功能建议直接说明使用场景，不用先写实现方案。
- 工具范围有明确边界：GIF 动图、水印、视频播放器、音频编辑、证件照、图片编辑、NCM、视频解析等已明确不做，先看 README 和 [docs/PLAN.md](docs/PLAN.md)。

## 提 PR

1. 从 `main` 切分支，一个 PR 只做一件事。
2. 保持现有代码风格，不顺手格式化无关文件。
3. 涉及界面 / 交互的改动，附一张改动后的截图或验证步骤。
4. 提交前至少跑一遍：

```bash
# 纯逻辑测试（需要先拉好内嵌 bin）
go test ./internal/ffmpeg ./internal/doc

# Windows 本机完整构建
build.bat
```

5. PR 描述写清楚「改了什么、为什么改、怎么验证的」。

## 提交信息

用一句短句说明改动，例如 `fix: 修复缩放后按钮错位`、`docs: 补充常见问题`。

## 许可

提交代码即表示同意按本仓库的 MIT License 发布；涉及第三方组件时请同步更新 [THIRDPARTY.md](THIRDPARTY.md)。