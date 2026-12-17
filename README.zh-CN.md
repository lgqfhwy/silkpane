# Silkpane

[English](README.md) · [下载发行包](https://github.com/lgqfhwy/silkpane/releases) · [示例文件与署名](test_file/Credits.md)

**一款小于 20 MB 的文本编辑器，也能打开同一文件夹里的文档、图片和视频。**

你可以在同一个窗口里写 Markdown、查代码、改表格、放大照片，还能播放幻灯片里的视频。

[![在 macOS 上用 Silkpane 从同一文件夹依次打开 Markdown、Word、Excel、PDF、Python、JSON、JPEG、PowerPoint 和 MP4 文件](docs/media/silkpane-demo.gif)](docs/media/silkpane-demo.mp4?raw=true)

**一个文件夹，九种文件格式。** [观看 25 秒 macOS 演示（1080p MP4）](docs/media/silkpane-demo.mp4?raw=true) · [素材署名](docs/media/credits.md)

## 试用示例文件

打开 [Showcase.pptx](test_file/Showcase.pptx) 第 10 页，点击湖面上的播放按钮即可离线观看内嵌航拍片段，按 Esc 返回幻灯片。

打开 [Studio.xlsx](test_file/Studio.xlsx)，在 Cut 工作表中把 E5 从 4 改成 3，观察总时长增加一秒，再撤销修改。

## 支持的文件

- **Markdown** 支持阅读、大纲、实时预览、源码编辑和本地媒体。把鼠标移到标题栏，点击铅笔进入编辑，点击书本返回阅读。
- **文本与代码** 支持语法高亮、查找替换、跳行和语言切换。达到 10 MiB 的文件以只读方式打开。
- **Office 文档** 支持编辑 DOCX、XLSX、PPTX、CSV、TSV，还能打开 XLSM，不执行宏。部分高级格式和公式支持有限，建议先用副本试用。
- **PDF** 支持在 macOS 和 Linux 阅读与缩放。Windows 预览版暂不支持 PDF 阅读。
- **图片** 支持 PNG、JPEG、BMP、静态 WebP、GIF 首帧和基础 SVG，支持缩放、平移和 SVG 源码编辑。
- **视频** 支持本地播放、快进、变速和全屏，实际格式取决于系统解码器。

## 安装与编译

Apple 芯片和 64 位 Arm 设备选 arm64，Intel 或 AMD 设备选 x64。下载后对照 SHA256SUMS 验证文件。每个可执行文件和每个压缩包都小于 20,000,000 字节。

- macOS 解压后将 Silkpane.app 移至应用程序目录。首次打开时请参考下方说明。
- Windows 解压后运行 Silkpane.exe。程序未签名，系统可能提示风险。视频播放依赖 Media Foundation。
- Linux 解压后运行 `./silkpane`。PDF 依赖 Poppler GLib 和 Cairo，视频依赖 GStreamer 1.x 及解码插件。

### 在 macOS 上首次打开

从 v0.1.1 起，Silkpane 使用临时签名（Ad Hoc）校验应用包的完整性。临时签名无法证明开发者身份，预览版尚未使用 Developer ID 签名，也未经过 Apple 公证。

1. 从 [Silkpane 发行页](https://github.com/lgqfhwy/silkpane/releases) 下载对应的 ZIP。在终端执行 `shasum -a 256 文件路径`，对照同版 SHA256SUMS 中对应文件的校验值。解压后将 **Silkpane.app** 拖至“应用程序”。
2. 双击打开 **Silkpane**。如果 macOS 提示无法验证开发者，先关闭提示。
3. 仅在确认来源可信且校验值一致时，进入**系统设置 → 隐私与安全性**，找到 Silkpane。如果有“仍要打开”按钮，点击并确认“打开”。这项例外只针对该应用。

如果校验值不符，或系统提示应用已损坏、含有恶意软件，请停止操作。详见 [Apple 安全打开应用指南](https://support.apple.com/zh-cn/102445)。

### 从源码编译

在 macOS 或 Linux 准备 Go 1.27.5 和 Make，执行 `make build`，再运行 `./silkpane README.zh-CN.md`。开发后在本地执行 `make test`。

项目代码使用 [MIT 许可证](LICENSE)。[第三方依赖](docs/04-opensource-components.md)和[演示素材](test_file/Credits.md)保留各自的许可与署名。
