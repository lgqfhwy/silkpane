# Silkpane

**一款小于 20 MB 的文本编辑器，也能打开同一文件夹里的文档、图片和视频。**

你可以在同一个窗口里写 Markdown、查代码、改表格、放大照片，还能播放幻灯片里的视频。

纯 Go（`CGO_ENABLED=0`）与 [MyGo](https://github.com/egoist/mygo) 构建——无 Electron、无 WebView，单个约 14–15 MB 的原生可执行文件（压缩包约 6 MB），支持 macOS、Windows 和 Linux。

[English](README.md) · [下载发行包](https://github.com/lgqfhwy/silkpane/releases) · [试用示例文件](#试用示例文件) · [从源码编译](#从源码编译)

[![在 macOS 上用 Silkpane 从同一文件夹依次打开 Markdown、Word、Excel、PDF、Python、JSON、JPEG、PowerPoint 和 MP4 文件](docs/media/silkpane-demo.gif)](docs/media/silkpane-demo.mp4?raw=true)

**一个文件夹，九种文件格式。** [观看 25 秒 macOS 演示（1080p MP4）](docs/media/silkpane-demo.mp4?raw=true) · [素材署名](docs/media/credits.md)

## 试用示例文件

示例文件夹位于本仓库的 [`test_file/`](test_file/) 目录中（不包含在发行压缩包内）：

- 打开 [Showcase.pptx](test_file/Showcase.pptx) 第 10 页，点击湖面上的播放按钮即可离线观看内嵌航拍片段，按 Esc 返回幻灯片。
- 打开 [Studio.xlsx](test_file/Studio.xlsx)，在 **Cut** 工作表中把 E5 从 4 改成 3，观察总时长增加一秒，再撤销修改。
- 如需查看 [Silkpane.md](test_file/Silkpane.md) 中引用的高清原图和视频片段，可在仓库根目录执行 `python3 scripts/fetch-showcase-media.py`（详见[素材说明与署名](test_file/Credits.md)）。

## 文件管理

右键点击文件夹或文件树下方的空白处，选择 **New File…**，直接输入完整文件名，例如 `main.py`、`LICENSE`、`report.docx`、`budget.xlsx` 或 `slides.pptx`。按 Enter 创建，按 Esc 取消。选择 **Find in Folder…** 可在该文件夹内按文件名搜索。

右键点击文件，可在新标签页或其他应用中打开、创建副本、复制工作区相对路径。剪切和粘贴可以在工作区的同一磁盘卷内移动文件。焦点在文件树时，按 **⌘Z**（macOS）或 **Ctrl+Z**（Windows 和 Linux）可撤销最近一次重命名或移动。删除操作会使用系统废纸篓或回收站。

## 支持的文件

- **Markdown** 支持阅读、大纲、实时预览、源码编辑和本地媒体。已有文件默认以阅读模式打开——把鼠标移到标题栏，点击铅笔进入编辑，点击书本返回阅读。
- **文本与代码** 支持语法高亮、查找替换、跳行和语言切换。达到 10 MiB 的文件以只读方式打开。
- **Office 文档** 支持编辑 DOCX、XLSX、PPTX、CSV、TSV，还能打开 XLSM，不执行宏。部分高级格式和公式支持有限，建议先用副本试用。
- **PDF** 支持在 macOS 和 Linux 阅读与缩放。Windows 预览版暂不支持 PDF 阅读。
- **图片** 支持 PNG、JPEG、BMP、静态 WebP、GIF 首帧和基础 SVG，支持缩放、平移和 SVG 源码编辑。
- **视频** 支持本地播放、快进、变速和全屏，实际格式取决于系统解码器。

更多快捷键、操作方式与格式限制见[格式指南](docs/01-research-report.md)。

## 安装与编译

Apple 芯片和 64 位 Arm 设备选 arm64，Intel 或 AMD 设备选 x64。下载后对照 **SHA256SUMS** 验证文件。每个可执行文件和每个压缩包都小于 20,000,000 字节。

- **macOS**：解压后将 Silkpane.app 移至“应用程序”目录。首次打开时请参考下方说明。
- **Windows**：解压后运行 Silkpane.exe。程序未签名，系统可能提示风险。视频播放依赖 Media Foundation。
- **Linux**：解压后运行 `./silkpane`。PDF 依赖 Poppler GLib 和 Cairo，视频依赖 GStreamer 1.x 及解码插件。

### 在 macOS 上首次打开

从 v0.1.1 起，Silkpane 使用临时签名（Ad Hoc）校验应用包的完整性。临时签名无法证明开发者身份，预览版尚未使用 Developer ID 签名，也未经过 Apple 公证。

1. 从 [Silkpane 发行页](https://github.com/lgqfhwy/silkpane/releases) 下载对应的 ZIP。在终端执行 `shasum -a 256 文件路径`，对照同版 SHA256SUMS 中对应文件的校验值。解压后将 **Silkpane.app** 拖至“应用程序”。
2. 双击打开 **Silkpane**。如果 macOS 提示无法验证开发者，先关闭提示。
3. 仅在确认来源可信且校验值一致时，进入**系统设置 → 隐私与安全性**，找到 Silkpane。如果有“仍要打开”按钮，点击并确认“打开”。这项例外只针对该应用。

如果校验值不符，或系统提示应用已损坏、含有恶意软件，请停止操作。详见 [Apple 安全打开应用指南](https://support.apple.com/zh-cn/102445)。

### 从源码编译

在 macOS 或 Linux 准备 Go 1.27.5（已在 [go.mod](go.mod) 中固定 `toolchain`）和 Make：

```sh
make build
./silkpane README.zh-CN.md
```

日常本地编译也可直接运行 `go build ./cmd/silkpane`。修改代码后请在本地运行 `make test`。延伸文档：[回归测试指南](testdata/README.md) · [架构设计](docs/02-architecture-and-design.md) · [性能与体积说明](docs/03-performance-roadmap-and-risks.md) · [发版说明](docs/releases.md)。

## 反馈与问题提交

如果遇到某个文件渲染或保存异常，欢迎提交 [GitHub Issue](https://github.com/lgqfhwy/silkpane/issues)，附上操作系统、架构以及最小化的合成或脱敏示例文件。**请勿上传包含个人或业务隐私的原始文档**，脱敏规范参见[回归测试指南](testdata/README.md)。

## 许可与署名

项目代码使用 [MIT 许可证](LICENSE)。界面基于 [MyGo](https://github.com/egoist/mygo) 构建，[第三方依赖](docs/04-opensource-components.md)和[演示素材](test_file/Credits.md)保留各自的许可与署名。
