# Silkpane —— 基于 `egoist/mygo` 的极速、极简、极优雅跨平台办公套件方案

> Silkpane 是基于 Go 和原生 GPU 渲染的桌面办公套件，支持 **Word、Excel、PowerPoint、Markdown、PDF、图片、视频和 Code** 八类文件。

新建菜单提供 Markdown、Word、Excel、PowerPoint 和 Code 五个入口。PDF、图片和视频可直接打开查看。

### Markdown 阅读与编辑

- 打开已有文件时默认显示阅读视图。点击正文、选择和复制文字、打开链接均会保持阅读状态。新建空白文件可直接输入。
- 将鼠标移到标题栏，点击右上角的铅笔进入编辑，点击同一位置的书本返回阅读。鼠标移开后，图标随其他标题栏按钮一起隐藏。切换视图会保留未保存的修改和撤销记录。编辑时可用 `⌘/Ctrl + /` 切换实时预览与源码。
- 实时预览中，光标进入代码块或选中其中的文字时会展开围栏，移出后恢复预览。点击语言标签可编辑开头的围栏，点击 `Copy` 只复制代码正文。未闭合的围栏保持可见。行内代码、强调和链接分别随光标位置展开。
- 在已打开的标签页之间切换时，每个标签页保留自己的视图。关闭后重新打开文件会回到阅读视图。

### 视频播放

- 拖入本地视频或从文件菜单、侧栏打开。空格暂停或继续，左右方向键跳转 5 秒，双击画面或按 `F` 切换全屏，`Esc` 退出全屏。移动鼠标可调节进度、音量和 0.5–2 倍速。切换标签页时自动暂停。
- Markdown 中将 `![预览](media/demo.mp4)` 单独写成一段，可在阅读视图、实时预览或分栏预览中点击播放。仅解析工作区内的相对路径，未打开工作区时以文档目录为界。
- PPTX 编辑和放映时，点击视频封面中央的播放按钮，在独立标签页预览。点击 `Back` 或按 `Esc` 返回幻灯片。仅播放内嵌视频，单个视频解压后上限 64 MiB。
- 推荐使用 H.264 + AAC 的 MP4。实际格式支持取决于系统的 AVFoundation、Media Foundation 或 GStreamer 1.x 及解码插件。本地文件无法播放时可选择 `Open in default player`。扩展名 `.ts` 和 `.mts` 保留给 TypeScript。

### PPT 文字编辑

- 双击文本框、形状文字或表格单元格，在点击处输入。通过 `Insert → + Text` 新建文本框后，可直接输入替换占位文字。
- 拖选文字后，用 `Format` 修改选区，或按 `⌘/Ctrl + B`、`I`、`U` 切换粗体、斜体、下划线。调整字号时保留原来的字号差异。
- `Enter` 新建段落，`Shift + Enter` 在段内换行。`⌘/Ctrl + S` 保存后可以继续输入。
- 点击框外、点击 `Done` 或按 `⌘/Ctrl + Enter` 完成编辑。`Esc` 放弃本次编辑中尚未保存的修改。

### Code 编辑器

- 纯文本、日志、JSON、HTML、编程语言和配置文件都使用 Code 编辑器，支持行号、语法高亮、查找替换、跳行和自动换行。
- 新建 Code 默认打开 `Untitled.txt`，语言模式为 `Plain Text`。打开文件、首次保存或另存为新路径时，根据文件名和脚本首行识别语言。`.jsonl` 和 `.ndjson` 使用 JSON 高亮。
- 点击文件名，或用 `⌘/Ctrl + K` 打开命令面板，选择 `Change Language Mode…` 切换语言。`Auto Detect` 恢复自动识别。原路径保存保留当前选择。
- Code 文件达到 10 MiB 时切换到只读模式，按可见行渲染，支持搜索和跳行。

---

## 核心目标指标（对标“包体最小、速度最快”）

| 性能 / 体验维度 | 传统重型套件 (MS Office / LibreOffice) | Electron / Web 套件 (OnlyOffice / Typora 等) | **Silkpane (MyGo 原生 GPU + 极限瘦身架构)** |
| :--- | :--- | :--- | :--- |
| **核心可执行文件体积** | 800 MB ~ 4 GB | 150 MB ~ 500 MB | **< 12–15 MB**（压缩发布包 **< 8–10 MB**，零外部运行时） |
| **冷启动到首帧（TTFF）** | 1.5 s ~ 4.0 s | 0.8 s ~ 5.0 s | **< 50–80 ms**（按需懒初始化，点击即开零闪屏） |
| **空载 / 常规文档内存** | 200 MB ~ 600 MB | 150 MB ~ 800 MB+ | **空载 < 20 MB，常规文档 20–50 MB** |
| **静默空闲 CPU 占用** | 1% ~ 5% | 1% ~ 8% | **0.0%**（MyGo 帧休眠 + 零后台常驻进程） |
| **渲染帧率与按键延迟** | 60 fps | 30 ~ 60 fps | **120 fps**（Metal / D3D11 / Vulkan，按键到上屏 < 8 ms） |
| **超大文件首屏打开** | 10万行表格 3~8 s；1GB 日志卡死 | 10万行表格 5~15 s；大文件崩溃 | **10万行 XLSX < 200 ms；500页 DOCX < 80 ms；1000页 PDF < 50 ms；1GB TXT/CSV/JSON < 250 ms** |
| **界面风格** | 多层 Ribbon 杂乱臃肿 | 多数偏重或带广告/弹窗 | **Typora 级极简无边框纸面**（默认零工具栏，内容占屏 > 95%） |

---

## 整体架构全景

```mermaid
flowchart TB
    subgraph UI["MyGo Native GPU UI 层 (CGO_ENABLED=0 · Typora 级极简美学)"]
        Shell["默认零工具栏无边框壳层<br/>TitleBarHidden · 隐藏式大纲侧栏 · Focus/打字机模式 · Cmd+K 命令面板 · 毛玻璃按需气泡"]
        MDView["Markdown 模块<br/>阅读 / 即时渲染 / 源码 / 分屏"]
        TextView["Code 编辑器<br/>统一源码视图 · 自动识别语言 · 大文件只读模式"]
        DocView["Word 模块 (.docx)<br/>流式专注 / 精确分页"]
        SheetView["Excel 模块 (.xlsx/.csv)<br/>120fps GPU 虚拟网格画布"]
        SlideView["PPT 模块 (.pptx)<br/>矢量无限画布 / 双屏演讲"]
        ImageView["图片查看器<br/>MyGo 位图与 SVG · 缩放和平移 · Markdown 本地插图"]
        VideoView["视频播放器<br/>本地文件 · Markdown 行内播放 · PPTX 内嵌视频"]
        PDFView["PDF 阅读模块 (.pdf)<br/>0MB 增量系统原生渲染 / 120fps 切片缩放"]
    end

    subgraph Engine["纯 Go 六大自研文档模块 (internal/engine · 按需懒加载)"]
        MDEng["Markdown 引擎<br/>Goldmark AST + 增量块重排"]
        TextEng["Code 引擎<br/>MyGo 编辑器 · mmap 行索引 · 可见行语法高亮"]
        DocEng["Word 引擎<br/>OOXML 样式级联 + 异步增量分页器"]
        SheetEng["Excel 引擎<br/>Excelize/EFP + 稀疏列式瓦片 + 并行 DAG 公式引擎"]
        SlideEng["PPT 引擎<br/>矢量场景图 + 自研 2D 仿射变换与智能对齐"]
        PDFEng["PDF 极速查看引擎<br/>purego/WinRT 直调系统 PDF 引擎 + GPU 瓦片缓存"]
    end

    subgraph Core["统一极简公共底座 (internal/core)"]
        Kernel["文档内核: Rope/PieceTable · Delta Undo/Redo · 防崩溃 WAL · 跨格式剪贴板"]
        OOXML["无损 OOXML Round-Trip 内核<br/>ZIP 零件原样直拷 + 未知 XML 节点透传 + 局部增量补丁"]
        Render["统一渲染与导出服务<br/>SVG (mygo/svg) · 极简矢量图表 · 纯 Go 公式 · DisplayList 直出矢量 PDF (gopdf)"]
    end

    subgraph Platform["MyGo 跨平台底层 (github.com/egoist/mygo)"]
        GPU["GPU 后端: Metal (macOS) · Direct3D 11 (Win) · Vulkan/OpenGL (Linux) · WebGL2 (Wasm)"]
        Text["系统原生字体排版: Core Text · DirectWrite · Fontconfig/FreeType + Glyph Atlas"]
        OS["原生集成: IME · 文件关联 · 剪贴板 · 拖拽 · 原生菜单/对话框 · 自动更新"]
    end

    UI --> Engine
    Engine --> Core
    UI --> Platform
    Core --> Platform
```

---

## 本地调研与方案文档导航

1. **[01-research-report.md](docs/01-research-report.md)** — **深度调研报告**
   - `egoist/mygo` 框架源码级能力评估与当前 `v1.0.0-beta` 局限分析
   - 主流 Office 与 Markdown 竞品（MS Office / WPS / LibreOffice / OnlyOffice / Apple iWork / Typora）架构与性能对比
   - 纯 Go 办公、代码编辑与 PDF 生态库全景调研与协议/体积审查

2. **[02-architecture-and-design.md](docs/02-architecture-and-design.md)** — **产品哲学与系统架构设计方案**
   - **对标 Typora 的极简交互与视觉设计系统**（默认零工具栏、即时渲染、Focus/打字机模式、按需浮现控件）
   - 三大技术路线对比与纯 Native GPU 选型依据
   - 统一文档内核与 **OOXML 无损回写（Round-Trip）** 架构
   - **Word / Excel / PPT / Markdown / PDF 查看 / Code** 六大引擎模块深度技术方案
   - **开源组件清单与架构映射总表**（含全部仓库链接、协议与包体积影响评估）

3. **[03-performance-roadmap-and-risks.md](docs/03-performance-roadmap-and-risks.md)** — **极致性能与极限包体工程、目录结构与落地路线图**
   - 冷启动 `< 80 ms`、单二进制 `< 15 MB`、空载 `< 20 MB` 的硬核优化与瘦身工程规范（含 `Chroma` 体积陷阱规避、SWAR/SIMD 扫描、零分配热路径）
   - Go Monorepo 目录结构、分阶段研发路线图（Phase 0 → v1.0）与风险应对矩阵

4. **[04-opensource-components.md](docs/04-opensource-components.md)** — **开源组件清单与源码调研导航**
   - 全部核心依赖、参考实现与协议避坑清单的独立速查手册及推荐源码阅读顺序

---

## 提交与合并

所有改动都在独立分支上提交，并通过 GitHub Pull Request 合并到 `main`。禁止直接推送到 `main`。

## 快速编译与运行（已全部开发完成）

```bash
# 1. 编译极致瘦身生产单二进制（CGO_ENABLED=0，已实测 macOS 14 MB / gzip 5.8 MB）
make build

# 2. 启动应用（支持双击关联文件、拖放文件或命令行传参）
./silkpane
./silkpane README.md

# 3. 运行全套引擎测试 + 严格模式无头 UI 集成测试与基准
make test
make bench

# 4. 一键跨平台交叉编译 macOS / Linux / Windows
make cross
```

### 查看图片

- 用打开文件、拖放、文件侧栏或 `./silkpane photo.jpg` 查看 PNG、JPEG、静态 WebP、BMP、GIF 首帧和基础 SVG。左右方向键按侧栏顺序浏览同目录图片。
- 双击切换适应窗口和实际像素。滚轮或触控板捏合缩放，放大后可拖动。右键可开启透明网格。快捷键为 `⌘/Ctrl + 0`（实际像素）和 `⌘/Ctrl + 9`（适应窗口）。
- 点击 SVG 文件名，在菜单中选择 `Edit SVG Source` 编辑源码，选择 `Preview SVG` 查看未保存的修改。
- Markdown 阅读视图和实时预览支持独占一行的本地插图，如 `![示例](images/photo.jpg)`。点击图片可打开独立标签，编辑时将光标移入该行可修改源文本。分栏预览也支持本地图片。图片路径相对于 Markdown 文件，限工作区内，网络图片只显示替代文字。
- 使用 MyGo 内置解码器。位图上限为 32 MiB、2500 万像素、单边 8192 像素。SVG 预览上限为 1 MiB。Markdown 缩略图缓存预算为 64 MiB，超出后显示替代文字。

### 实测工程指标（Apple M1 Pro, Go 1.27.5, `CGO_ENABLED=0`）

| 实测项 | 实测结果 | 说明 |
| :--- | :--- | :--- |
| **macOS 单二进制体积** | **14 MB**（gzip 发布包 **5.8 MB**） | 通过 `-dumpdep` 揪出 `excelize` 间接依赖 `go-deepcopy` 的反射 DCE 阻断后，改用统一 `ooxml` 无损流式编解码直降 **6 MB** |
| **Linux / Windows 交叉编译体积** | **15 MB** / **16 MB** | 在 macOS 零 CGO 一键交叉编译通过 |
| **Excel 虚拟网格 UI 单帧耗时** | **0.11 ms / frame** | 1180×780 窗口，相当于 8,800+ FPS CPU 预算（120Hz 预算的 1.3%） |
| **Markdown Typora 实时视图单帧** | **0.35 ms / frame** | 隐藏语法符号 + 交互复选框 + 内联表格 |
| **64 位 SWAR 换行扫描吞吐** | **6.90 GB/s** | 10 MB 仅 1.5 ms（1 GB 超大 TXT/日志约 150 ms 建完索引） |
| **Excel 10 万行（20 万单元格）装入** | **13.3 ms** | 稀疏 256×16 无指针数值瓦片 + 字符串驻留池 |
| **macOS 原生 CoreGraphics PDF 渲染** | **0 MB 包体增量，40 ms** | 零 CGO `purego` 直调系统 `CGPDFDocument`，已通过像素级真实渲染验证 |
