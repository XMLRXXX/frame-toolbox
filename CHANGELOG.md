# 0.1.0（开发中）

## 从 FrameGrab 拆出 FrameToolbox 工具箱
- 新建独立仓库，沿用 frame-grab v1.11.1 的外壳（Win32 + GDI 自绘、内置 ffmpeg 7.1），模块名改为 `tinytools/frame-toolbox`
- 程序标识全部换成自己的：窗口类 `FrameToolboxNativeWnd`、窗口标题「FrameToolbox 本地工具箱」、单实例锁、数据目录 `%LOCALAPPDATA%\TinyTools\FrameToolbox`
- 版本号从 0.1.0 起；完整方案见 docs/PLAN.md
- 本版待做：工具箱首页（分类胶囊 + 卡片网格）与视频裁剪 / 压缩 / 格式转换 / 合并四个工具
