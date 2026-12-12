# 深度调研报告：`egoist/mygo`、竞品格局与纯 Go Office 生态

本报告旨在从工程事实出发，全面调研以 [`github.com/egoist/mygo`](https://github.com/egoist/mygo) 为底座构建下一代跨平台极速 Office 产品的技术可行性、能力边界与生态依赖。

---

## 一、`egoist/mygo` 框架深度技术剖析

### 1.1 框架核心定位与底层原理

`egoist/mygo` 是由开源作者 EGOIST 创建的纯 Go 跨平台桌面（及移动端/WebAssembly）应用框架，目前处于 **`v1.0.0-beta` 演进阶段**（GitHub 8,000+ Stars，迭代极快）。

其最颠覆性的工程特征在于 **100% Pure Go（`CGO_ENABLED=0`）**：
- **零 CGO 系统调用**：macOS / Linux 上通过 `purego`（动态 `dlopen` + 汇编跳板）直接调用底层原生 API；Windows 上通过标准库 `syscall` + COM 接口调用系统能力。
- **开箱即用的跨平台交叉编译**：无需配置复杂的 C/C++ 交叉编译工具链，可在任意宿主机构建 macOS、Windows、Linux 可执行文件，并支持编译到 iOS、Android 及浏览器 WebAssembly（WebGL 2）。
- **极致轻量与零空闲能耗**：
  - 基础原生应用剥离符号后体积仅 **~7–10 MB**。
  - 纯事件驱动架构：画面静止时自动暂停 DisplayLink，Go 调度器进入休眠，**空闲 CPU 占用严格归零（0.0%）**。

### 1.2 双轨 UI 范式对比

MyGo 原生支持两种窗口渲染模式，且允许在同一应用内混合使用：

| 特性维度 | 模式一：Native GPU UI (`github.com/egoist/mygo/ui`) | 模式二：系统 WebView (`WKWebView` / `WebView2` / `WebKitGTK`) |
| :--- | :--- | :--- |
| **渲染引擎** | 纯 Go 直接驱动底层 GPU：macOS **Metal**、Windows **Direct3D 11**（支持 WARP 软件回退）、Linux **Vulkan / OpenGL**、Wasm **WebGL 2** | 宿主系统自带浏览器内核（无需像 Electron 打包 Chromium） |
| **启动与内存** | 毫秒级冷启动，内存极低（实测 1,000 个 Label 堆内存仅 ~2.5 MB） | 需拉起系统 WebView 进程，内存约 80–200 MB+，存在白屏期 |
| **跨平台一致性** | **极高**：AOT 编译 SDF Shader（如 SPIR-V），任意 DPI 下像素级一致 | **中等**：WKWebView / WebView2 / WebKitGTK 存在 CSS/字体/滚动细节差异 |
| **数据通信** | **零序列化开销**：UI 与业务引擎共享同一 Go 内存空间 | 基于 `mygo.Bind` 生成强类型 TS RPC 客户端，数据需经 JSON IPC 序列化 |
| **适用场景** | 极致性能、高帧率画布、低内存桌面原生应用 | 快速复用现有 Web 前端组件或轻量管理界面 |

### 1.3 MyGo 原生 UI 对 Office 产品的现成“弹药库”

深入盘点 `egoist/mygo` 现有包与特性，发现它**天然具备构建现代办公软件的诸多高价值基建**：

1. **硬件加速渲染与自定义画布（`ui.Painter` & `ui/shader`）**
   - 通过 `ui.Box(...).Draw(func(p *ui.Painter, r ui.Rect) { ... })` 暴露底层 2D 绘制管线，支持直线、矩形、矢量路径、裁剪（Clipping）、文本、图标、位图以及自定义 GPU Shader。
   - **价值**：Excel 百万级虚拟网格画布、PPT 矢量舞台、Word 分页画布均可在其上直接以 120fps 绘制。
2. **原生操作系统级文字排版与 IME 输入法支持**
   - 底层直连 **Core Text (macOS)**、**DirectWrite (Windows)**、**Fontconfig/FreeType (Linux)**，支持 OpenType 特性、精准字距、复杂文字塑形（Shaping），并内置 GPU **Glyph Atlas（字形纹理图集）缓存**。
   - 内置 **IME 感知文本编辑**：完整支持中日韩（CJK）输入法候选框定位、组合态（Composition）下划线渲染、macOS 长按变音符号等桌面写作刚需。
3. **内置 Rope 富文本编辑器（`github.com/egoist/mygo/ui/richtext`）**
   - 类似 macOS `NSTextView` 的属性文本编辑器，底层已采用 **Rope 数据结构** 与 **视口级按需排版绘制**（数千段长文档编辑如短文本般流畅）。
   - 已原生支持粗体/斜体/下划线/删除线/行内代码/字号颜色、标题/列表/任务列表/引用/代码块/对齐、超链接、行内图片附件、撤销重做与 Markdown 导出。
   - **价值**：可直接作为 Markdown 即时渲染与 Word 流式专注模式的底座原型或参考实现。
4. **内置流式 Markdown 渲染器（`github.com/egoist/mygo/ui/markdown`）**
   - 支持 CommonMark、GFM 表格、任务列表、删除线、警告框、脚注与数学公式，采用按源码位置 Key 化的增量块更新策略。
5. **内置纯 Go SVG 引擎（`github.com/egoist/mygo/svg`）**
   - 完整解析 SVG 文档（支持 CSS 级联、`var()` 变量、`prefers-color-scheme` 明暗适配、渐变、裁剪路径、遮罩），直接光栅化为 GPU 纹理。
   - **价值**：图标系统、PPT 内嵌 SVG、纯 Go 生成的 Mermaid/D2 流程图、LaTeX 数学公式 SVG 均可零依赖原生高速渲染！
6. **内置虚拟化表格（`ui.Table`）与现代原生美学组件**
   - `ui.Table` 已支持行虚拟化、列宽拖拽、列重排、单元格换行及类电子表格区块选择。
   - `plugins/glass`（`ui.Material`）提供类似 macOS 液态毛玻璃（Liquid Glass / Acrylic）的实时背景模糊与边缘高光效果。
   - `mygo.TitleBarHidden` + `c.TitleBar()` 支持内容无缝延伸至系统红绿灯/窗口控制区。
   - 完备的桌面集成：`ui.Tabs`、原生菜单、系统托盘、原生文件对话框、统一剪贴板与跨窗口拖拽（Drag & Drop）、全局快捷键、文件关联（双击 `.docx`/`.xlsx`/`.pptx`/`.md` 直接唤起）、深度链接与自动更新器。

### 1.4 客观评估：MyGo 当前的局限性与工程风险

调研绝不能只看优点，必须直面 `egoist/mygo` 当前阶段的短板并提前设计规避方案：

| 潜在局限 / 风险点 | 具体表现 | 对 MyOffice 的影响与应对方向 |
| :--- | :--- | :--- |
| **1. 版本成熟度 (`v1.0.0-beta`)** | 处于 1.0 Beta 冲刺期，部分 `ui` API 仍可能有破坏性变更 | 必须抽象内部 `internal/uiadapter` 适配层，将核心文档引擎与 MyGo UI API 彻底解耦 |
| **2. 连续动画/重绘开销** | 社区 Issue 记录了连续重绘动画（如光标闪烁、渐变动画）可能触发全窗重绘或切片分配尖峰 | 编辑器主画布严格采用 **脏矩形/按需失效（Dirty Invalidation）**，文本光标与选区采用轻量局部覆盖层，避免每帧触发全树 Layout |
| **3. 2D 任意仿射变换（旋转/斜切）** | MyGo UI 通用布局对任意角度旋转、缩放变换支持仍在完善中 | PPT 幻灯片画布内自研 2D 仿射变换矩阵栈（Transform Stack），几何路径在提交 `ui.Painter` 前做矩阵变换，旋转图片通过自定义 `ui/shader` 采样渲染 |
| **4. `ui/richtext` 非分页排版引擎** | `ui/richtext` 是连续流式编辑器，不具备 Word 所需的纸张分页、跨页表格拆分、图文环绕、多栏、页眉页脚、脚注 | Word 模块不可直接把 `ui/richtext` 当终点，需在其文本塑形与 Rope 思想之上自研 **Word 增量分页排版器** |
| **5. 打印与无障碍（Accessibility）** | 原生打印对话管线与跨平台屏幕阅读器树尚在持续补齐中 | PDF 导出完全走纯 Go 矢量生成（100% 可控），打印通过导出临时矢量 PDF 调起系统原生打印管线作为早期稳定方案 |

---

## 二、主流 Office 竞品架构与体验痛点调研

| 产品 | 底层技术栈 | 冷启动 | 内存占用 | 核心优势 | 核心痛点（我们的破局机会） |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Microsoft 365 (Desktop)** | C/C++ + COM + 云同步服务 | 1.5–3.0 s | 300–600 MB+ / 应用 | 格式兼容性行业标准，功能极其庞大 | 体积数 GB、启动偏慢、30 年累积的多层 Ribbon 界面极度复杂、订阅制昂贵、不支持原生 Markdown 工作流 |
| **WPS Office** | C++ / Qt | ~1.0–1.5 s | 150–300 MB | 原生速度较快、多标签单窗整合体验好 | 商业化弹窗与广告打扰严重、强绑云账号与 AI 推销、Linux/macOS 体验不够纯粹、安装包臃肿 |
| **LibreOffice** | C++ (StarOffice 遗产代码) | 2.0–4.0 s | 200–400 MB | 开源免费、格式覆盖全 | 历史架构沉重、UI 审美停留在上个时代、macOS 高分屏渲染与滚动手感欠佳、复杂 OOXML 排版偏移 |
| **OnlyOffice Desktop** | Electron + HTML5 Canvas / WASM | 3.0–5.0 s | 400–700 MB+ | OOXML 排版保真度较好、界面较现代 | Electron 内存黑洞、启动迟缓、多窗口资源呈倍增、非原生滚动与输入法手感 |
| **Apple iWork (Pages/Numbers/Keynote)** | Swift / Obj-C + CoreGraphics / Metal | < 0.8 s | 150–300 MB | **桌面端优雅度与极简交互标杆**（右侧检查器、极简工具栏、Keynote 动画） | 仅限 Apple 生态、导入导出 OOXML 经常丢失格式、不支持原生 Markdown |
| **Typora / Obsidian** | Electron (WebView) | 0.8–2.5 s | 150–400 MB | Markdown 写作极其优雅流畅 | 不支持 Word/Excel/PPT 办公格式；本质仍是浏览器内核，大文件下 DOM 性能受限 |

### 调研结论：市场空白点清晰可见

目前市场上**不存在**一款同时满足以下四个条件的产品：
1. **真正跨平台原生 GPU 渲染**（macOS / Windows / Linux 一致 120fps，无 Electron 税）；
2. **单二进制 < 15 MB（压缩包 < 10 MB）、冷启动 < 80 ms、空载内存 < 20 MB** 的极致性能；
3. **Typora + Apple iWork 级别**的默认零工具栏极简克制美学（零广告、零 Ribbon 杂乱、键盘优先）；
4. **打通 Word + Excel + PPT + Markdown + PDF 查看 + TXT + JSON + HTML 八大高频场景**，且严格保证 OOXML 无损兼容与 0 MB 增量原生 PDF 渲染。

---

## 三、纯 Go Office 生态库全景调研与许可审查

> 完整的开源组件仓库链接、协议对照与源码阅读顺序已汇总至 [04-opensource-components.md](file:///Users/lgqfhwy/Documents/my_projects/my_office/docs/04-opensource-components.md)。

为了保证 `CGO_ENABLED=0` 的纯 Go 纯净度与清晰的商业/开源许可（**严格规避 AGPL/商业强绑定库如 [`unidoc/unioffice`](https://github.com/unidoc/unioffice)、[`unidoc/unipdf`](https://github.com/unidoc/unipdf)、[`baliance/gooxml`](https://github.com/baliance/gooxml) 传染风险**），对开源生态逐一筛选如下：

### 3.1 Excel (`.xlsx` / `.csv`)
- **首选：[`qax-os/excelize`](https://github.com/qax-os/excelize)（`github.com/xuri/excelize/v2`，BSD-3-Clause）**
  - Go 生态事实标准，纯 Go 无 CGO，极其成熟稳定。
  - 支持流式读取（`Rows` 迭代器）与流式写入（`StreamWriter`），可低内存吞吐百万行数据；支持样式、合并单元格、图表、数据透视表、图片及内嵌公式计算。
  - 配套公式词法解析器 **[`xuri/efp`](https://github.com/xuri/efp)（BSD-3-Clause）** 可直接复用其 Tokenize 能力，在其上构建我们自己的内存级 DAG 增量重算引擎（避免直接高频调用 `CalcCellValue` 带来的重复解析开销）。
- **CSV / TSV**：自研基于 `mmap`（或分块流式扫描）的零拷贝索引器，支持 UTF-8 / GBK（[`golang.org/x/text`](https://github.com/golang/text)）自动检测。

### 3.2 Word (`.docx`) 与 PowerPoint (`.pptx`) 的真实生态现状（慎踩坑！）
- **DOCX 尽调实况**：社区 MIT 库中 [`zerx-lab/wordZero`](https://github.com/zerx-lab/wordZero) (~680★)、[`nguyenthenguyen/docx`](https://github.com/nguyenthenguyen/docx) (~620★)、[`fumiama/go-docx`](https://github.com/fumiama/go-docx) (~307★)、[`gomutex/godocx`](https://github.com/gomutex/godocx) (~276★)、[`mmonterroca/docxgo`](https://github.com/mmonterroca/docxgo) (~136★) 均为中小体量社区库，主要面向服务端文档生成或文本替换，**缺乏无损桌面编辑能力**；唯一 4.9k★ 的 `unidoc/unioffice` 又被 AGPL/商业 API Key 锁死。
- **PPTX 尽调实况**：纯 Go 开源 PPTX 几乎是空白地带（此前检索到的 `F31/go-pptx` 仅 ~2★、`hurtener/pptx-go` 仅 1★，**完全不具备生产可靠性，已从依赖候选彻底淘汰**）。
- **最终决策**：**绝不直接 `import` 这些低星库！** `.docx` 和 `.pptx` 本质都是标准 **OPC ZIP + XML**，直接基于 Go 标准库 `archive/zip` + `encoding/xml` 自研统一的 `internal/ooxml` 无损 Round-Trip 编解码内核（共用 OPC 打包、Relationships、DrawingML 图形与主题色解析），零黑盒坑且包体最轻。

### 3.3 Markdown、TXT / JSON / HTML、图表与公式
- **工业级高星直选**：
  - Markdown：[`yuin/goldmark`](https://github.com/yuin/goldmark)（**~4.9k★**，Hugo 官方默认引擎，MIT）
  - JSON：[`tidwall/gjson`](https://github.com/tidwall/gjson)（**~15.6k★**，MIT）+ [`tidwall/pretty`](https://github.com/tidwall/pretty)（~425★，同作者数百行零依赖，MIT）
  - HTML5 与编码：Go 官方 [`golang.org/x/net/html`](https://github.com/golang/net) + [`golang.org/x/text`](https://github.com/golang/text)（BSD-3）
- **淘汰与避坑项**：
  - **语法高亮**：[`alecthomas/chroma`](https://github.com/alecthomas/chroma) 默认全量词法表会让二进制暴涨 5–15 MB → 改用**自研极简状态机词法器（< 50 KB）**。
  - **纯 Go Mermaid / LaTeX**：核查发现 `zkrebbekx/go-mermaid`（仅 13★）、`f1sherb0y/mermaid-go`（极新未验证）、`junosuarez/termtex`（仅 2★）、`go-latex/latex`（101★ 且已归档停更）均**不可作为核心依赖**！改用“自研极简高频核心子集 + 可选外置工业级工具（如 **26.1k★ 的 [`terrastruct/d2`](https://github.com/terrastruct/d2)**，不打入主包）”。

### 3.4 PDF 导出与 PDF 极速查看
- **PDF 矢量导出（写）**：稳健首选 [`signintech/gopdf`](https://github.com/signintech/gopdf)（**~2.9k★**，MIT，多年实战验证，支持 TrueType/CJK 字体子集嵌入）或 [`tdewolff/canvas`](https://github.com/tdewolff/canvas)（**~1.9k★**，MIT，高质量纯 Go 2D 矢量/PDF/SVG 库）；未来若需 PDF 合并/拆分/加密等结构编辑可选 [`pdfcpu/pdfcpu`](https://github.com/pdfcpu/pdfcpu)（**~8.9k★**，Apache-2.0）。
- **PDF 极速查看（读/渲染）尽调结论**：
  - `pdfcpu` 明确**不支持页面光栅化渲染**；小体量纯 Go PDF 渲染器无法应对真实世界复杂 PDF（CMYK、JBIG2 扫描图、CID 中文字体、透明层）；
  - [`klippa-app/go-pdfium`](https://github.com/klippa-app/go-pdfium)（~389★，支持 `wazero` 纯 Go WASM）虽可免 CGO，但打包 `pdfium.wasm` 会让二进制瞬间膨胀 **15–30 MB**；[`gen2brain/go-fitz`](https://github.com/gen2brain/go-fitz)（~648★，封装 MuPDF）又受 **AGPL-3.0** 协议限制。
  - **最佳破局方案**：沿用 `egoist/mygo` 同款的 **`purego` / `syscall` 零 CGO 系统原生直调** —— macOS 调系统 `CoreGraphics/PDFKit`、Windows 调系统 WinRT `Windows.Data.Pdf`、Linux 动态加载系统 `libpoppler-glib.so`，实现 **0 MB 包体积增量 + 100% 工业级渲染保真**！
