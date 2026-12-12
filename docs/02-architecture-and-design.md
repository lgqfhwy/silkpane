# 产品哲学与系统架构设计方案

> **术语约定**：本文档中所有“XX 模块 / XX 引擎”均为 MyOffice 内部自研子系统名称；外部引用的开源库均会显式标注其仓库名与开源链接（详见文末第六章《开源组件清单与架构映射总表》）。

---

## 一、界面美学与交互哲学：对标 Typora 的极致简洁

传统办公软件（MS Office / WPS / LibreOffice）令人窒息的根源，是把数百个低频按钮永久焊死在屏幕顶部的多层 Ribbon 里。MyOffice 的 UI/UX 以 **Typora 的“无干扰纯粹纸面”** 为精神标杆，并将其优雅地延展到 Word、Excel、PPT、Markdown、PDF 查看、TXT、JSON、HTML 全格式之中：

### 1.1 五大极简视觉与交互准则

1. **默认“零工具栏”无边框画布（Typora-Style Chromeless Canvas）**
   - 彻底取消多层 Ribbon 和常驻格式栏。打开任何文档时，**文档内容默认占据 > 95% 的窗口面积**。
   - 借助 `mygo.TitleBarHidden`，将极简标题与窗口红绿灯/控制按钮融进纸面顶部（仅 34px，静止写作时标题栏文字自动柔和淡出，鼠标移近时优雅显露）。
   - 多文档采用极轻量的可折叠标签页，单文件打开时自动隐藏标签栏，呈现出与 Typora 完全一致的极致纯净单纸面。
2. **无缝即时渲染（Seamless Live Preview）**
   - 在 Markdown 与 Word 流式写作模式下，彻底消除“左源码 / 右预览”的割裂感：语法标记在光标离开后自动优雅隐藏，光标移入瞬间平滑展开源码，所思即所得。
3. **沉浸写作模式（Focus Mode & Typewriter Mode）**
   - 原生复刻并升华 Typora 最受喜爱的两大特性，并覆盖 Markdown / Word / TXT：
     - **专注模式（Focus Mode）**：仅高亮当前编辑段落，其余上下段落柔和淡化（透明度降至 25%）；
     - **打字机模式（Typewriter Mode）**：编辑行始终平滑居中锁定在屏幕黄金中线，长文写作永不低头看底边。
4. **“藏而不露，召之即来”的极简控件体系**
   - **隐藏式极简侧边栏（`Cmd+Shift+L`）**：默认收起不占 1 像素；呼出时以半透明液态毛玻璃（`plugins/glass`）展示文档大纲（Outline）、文件树或 PPT 缩略图。
   - **选区迷你气泡**：仅在选中文字/单元格/形状时，在光标上方轻柔浮现 1 行精简操作气泡（加粗/斜体/链接/颜色/格式化）；绝不在静止时遮挡视线。
   - **统一命令面板（`Cmd+K` / `Ctrl+K`）与 `/` 斜杠命令**：全软件 100% 功能均可通过键盘毫秒级直达；低频专业属性（如页边距、图形精确坐标、条件格式）收纳于可随时折叠的极简右侧检查器（Inspector）。
5. **出版级极简主题与呼吸感留白**
   - 内置 4 套克制耐看的高审美极简主题（灵感源自 Typora 经典主题：**Paper 纸白 / Newsprint 报刊衬线 / Minimal 现代无衬线 / Night 护眼深灰**），严格控制行宽（默认 68–76 字符黄金阅读列宽）、1.65–1.75 舒适行高与细腻排版节奏，自动跟随系统深浅色切换。

### 1.2 全格式统一极简工作流（跨格式无缝互操作）

- **本地优先、零打扰**：无登录墙、无广告弹窗、无强制云盘、无后台常驻进程。
- **跨格式丝滑流转**：
  - Markdown ⇄ Word (`.docx`) / HTML / PDF 一键高颜值互转；
  - Markdown 按标题/分隔线一键生成极简风格 PowerPoint (`.pptx`)；
  - JSON 数组 / CSV 一键在 Excel 网格视图中透视编辑，或导出为 Markdown 表格；
  - HTML 文件可直接源码编辑、极速原生预览或一键转为纯净 Markdown。

---

## 二、技术路线深度对比与最终架构选型

基于 `egoist/mygo` 的双模特性，对比三条技术路线：

| 评估维度 | 方案 A：纯 MyGo Native GPU 架构 | 方案 B：MyGo WebView 混合架构 | 方案 C：纯 Native GPU 核心 + 可选外部桥接 (**最终方案**) |
| :--- | :--- | :--- | :--- |
| **核心包体积** | **极致 (< 12–15 MB)** | 15–25 MB（但强依赖系统 WebView 运行时） | **极致 (< 12–15 MB)** |
| **冷启动速度** | **极致 (< 50–80 ms)** | 500 ms ~ 1.5 s（WebView 进程冷启） | **极致 (< 50–80 ms)** |
| **空载 / 常规内存** | **极低 (< 20–50 MB)** | 180 ~ 400 MB+ | **极低 (< 20–50 MB)** |
| **120fps 与大文件** | **完美（零 IPC 拷贝，直接 GPU 绘制）** | 受限于 JSON IPC 与 DOM 重排 | **完美** |
| **跨平台像素一致性** | **极高（Metal / D3D11 / Vulkan）** | Linux WebKitGTK 与 macOS/Win 差异大 | **极高** |
| **长尾旧格式（`.doc`/`.xls`/`.ppt`）** | 自研成本高 | 同样难以解决 | 保持主程序极致纯净，通过可选外部插件/转换器按需桥接 |

> **选型结论**：坚定选择 **方案 C（100% Pure MyGo Native GPU UI 核心 + 按需懒加载模块 + 零侵入可选扩展）**。即使对于 HTML 预览也绝不拉起沉重的 WebView 内核，从而守住 **< 15 MB 包体、< 80 ms 冷启动、< 20 MB 空载内存** 的极限底线。

---

## 三、核心公共底座设计（Unified Document Core）

### 3.1 与 `egoist/mygo` 解耦的统一绘制层（`internal/platform/gfx`）

为隔离 `egoist/mygo` 在 `v1.0.0-beta` 期的 API 演进，并实现“屏幕与 PDF 导出共用一套渲染指令”，定义极薄的零分配 `Canvas` 抽象接口：

```go
// internal/platform/gfx/canvas.go
package gfx

type Rect struct{ X, Y, W, H float32 }
type Point struct{ X, Y float32 }
type Color struct{ R, G, B, A uint8 }
type Matrix2D [6]float32 // 2D 仿射变换矩阵 [a, b, c, d, tx, ty]

// Canvas 同时由 MyGo *ui.Painter（屏幕 120fps GPU）
// 与 PDFCanvas（gopdf 矢量 PDF 导出）双端实现 —— 100% 所见即所得。
type Canvas interface {
    Save()
    Restore()
    ClipRect(r Rect)
    ConcatTransform(m Matrix2D)

    FillRect(r Rect, c Color, radius float32)
    StrokeRect(r Rect, c Color, width, radius float32)
    DrawLine(p1, p2 Point, c Color, width float32)
    DrawPath(path *VectorPath, fill *Paint, stroke *StrokeStyle)
    DrawShapedText(origin Point, run *ShapedTextRun, c Color)
    DrawImage(dst Rect, img ImageHandle, opacity float32)
    DrawSVG(dst Rect, svg SVGHandle)
}
```

### 3.2 OOXML 无损回写内核（Lossless Round-Trip Engine）

针对 `.docx` / `.xlsx` / `.pptx`（本质均为 OPC ZIP + XML），引入 **DOM-Preserving Overlay（保真覆盖层）** 防止轻量编辑器保存时破坏用户原文件：

```mermaid
flowchart LR
    File["原始 .docx / .xlsx / .pptx"] --> ZipCache["Raw Part Store<br/>未修改零件保留原始压缩字节"]
    File --> XmlParse["增量流式 XML 解析"]
    XmlParse --> Model["内存编辑模型"]
    XmlParse --> RawBag["Unknown XML Bag<br/>原样透传未建模节点<br/>(批注/SmartArt/修订/宏/扩展)"]
    Model -->|"仅对 Dirty 节点做最小补丁"| Patcher["Surgical XML Patcher"]
    RawBag --> Patcher
    ZipCache -->|"未改零件零解压直接流式直拷"| OutFile["原子落盘<br/>(Temp -> fsync -> Rename)"]
    Patcher --> OutFile
```

- **极速保存**：未修改的工作表、幻灯片或高清媒体零件跳过解压与重压缩直接流式拷贝，保存耗时 **< 20 ms**。
- **零数据破坏**：所有未建模的冷门 OOXML 标签随父节点原样写回；写入全程原子替换，断电不损坏原文件。

### 3.3 统一编辑基础设施

- **通用文本存储（Piece Table / B-Tree Rope）**：Markdown、Word、TXT、JSON、HTML 共享同一套高性能文本底层，插入/删除复杂度 $O(\log N)$。
- **Delta Undo/Redo 历史树 + 后台 WAL**：每次编辑仅记录最小增量并每 500ms 异步追加到本地防崩溃日志，意外退出 100% 恢复。
- **统一跨格式剪贴板**：同时写入纯文本、Markdown、HTML 与内部富文本 AST 表示，全格式间无缝粘贴。

---

## 四、六大核心文档引擎模块深度技术方案

> **懒加载原则**：六大引擎按文件扩展名动态按需初始化，打开 `.txt` / `.md` / `.json` / `.pdf` 时绝不加载任何 Office XML 子系统状态，确保冷启动稳定在 50–80 ms。

### 模块 1：Markdown 引擎（`.md` / `.markdown`）

- **底层依赖**：[`yuin/goldmark`](https://github.com/yuin/goldmark)（4.9k★，Hugo 官方同款 CommonMark + GFM 解析器）+ 自研极小零分配词法高亮器（`< 50 KB`）。
- **流程图与数学公式（避开低星不稳定移植库）**：
  - 经尽职调查，纯 Go Mermaid 移植库普遍仅个位数~十几星，不可直接依赖；改为**自研极简稳定的核心流程图/时序图子集**直出 SVG 交由 `mygo/svg` 渲染，复杂专业图支持按需外挂 **26.1k★ 的 [`terrastruct/d2`](https://github.com/terrastruct/d2)** 或本机 Mermaid CLI。
  - 数学公式基于成熟公开的 TeX 盒模型规则自研轻量高频排版子集（不依赖已归档或 2 星小库），覆盖 95% 常用公式且零黑盒坑。
- **增量块级重排**：按空行与围栏切分块索引树，每个块独立缓存 AST、行高与渲染指令；输入字符时仅重排光标所在单块，50 MB 超大 Markdown 照样 120fps。
- **Typora 级三态视图**：
  1. **即时渲染模式（默认）**：隐藏非光标行语法符号，支持 Focus / Typewriter 模式、行内图片实时预览、表格 Tab 跳转与可视化增删行列；
  2. **极简源码模式**：行号 + 极速语义高亮 + 标题块折叠；
  3. **分屏预览模式**：AST 行号级精准同步滚动。
- **一键出版**：支持一键导出 `.pdf`、`.docx`、`.html` 及按标题自动分帧的 `.pptx`。

---

### 模块 2：轻量文本与结构化文档引擎（`.txt` / `.log` / `.json` / `.jsonl` / `.html`）

该模块专门为开发者与高频日常办公打造，追求**“比系统记事本还轻，比专业 IDE 还快”**的瞬开体验：

#### 2.1 纯文本与超大日志（`.txt` / `.log`）
- **GB 级秒开**：小文件（< 10 MB）直接加载进 Piece Table；大文件（10 MB ~ 数 GB）自动启用只读/写时复制的 **`mmap` + SWAR/SIMD 64 位并行换行符索引器**，1 GB 文本文件 **< 250 ms** 完成首屏呈现与滚动条映射，内存仅占用几 MB 索引表。
- **全编码自动检测**：基于 [`golang.org/x/text`](https://github.com/golang/text) 自动识别 UTF-8（含/不含 BOM）、GBK/GB18030、UTF-16 LE/BE、Shift-JIS，彻底解决跨平台中文乱码。
- **极简体验**：无缝享受 Typora 风格的 Focus/打字机专注写作模式，同时支持正则查找替换、自动换行切换、行号与空白符显示、实时日志尾部追踪（Tail Mode）。

#### 2.2 JSON 极速查看与编辑器（`.json` / `.jsonc` / `.jsonl`）
- **零反射极速引擎**：结合 [`tidwall/gjson`](https://github.com/tidwall/gjson)（无反射零分配路径检索）与 [`tidwall/pretty`](https://github.com/tidwall/pretty)（微秒级格式化/压缩）+ 自研紧凑扁平节点表（Flat Value-Type Node Arena，无指针 GC 零负担），支持 **100 MB+ 大 JSON 毫秒级解析与无卡顿浏览**。
- **双视图无缝切换**：
  - **源码模式（Raw View）**：基于自研超轻量 JSON 状态机高亮器、括号匹配、按对象/数组层级折叠、实时精准错误定位（标红具体行列与语法错误提示）；
  - **结构树模式（Tree View）**：虚拟化 GPU 树形列表，一键展开/折叠任意深度节点、复制 JSONPath（如 `$.data.users[3].name`）、实时路径过滤查询；
  - **JSONL（NDJSON）流式模式**：按行懒解析，专为日志流与 AI 数据集优化。
- **跨格式联动**：一键将 JSON 对象数组在 **Excel 网格视图** 中打开进行筛选、排序与导出 `.xlsx`/`.csv`。

#### 2.3 HTML 极简编辑与原生预览（`.html` / `.htm`）
- **严格零浏览器依赖原则**：为了守住 `< 15 MB` 包体积与 `< 80 ms` 启动速度，**绝不内嵌 Chromium 或拉起 WebView 渲染 HTML**。
- **纯 Go 原生解析与渲染**：使用 Go 官方维护的 [`golang.org/x/net/html`](https://github.com/golang/net)（100% HTML5 规范解析器）构建轻量 DOM 树，配合极简内联 CSS 子集解析器（盒模型、字体、颜色、表格、列表、图片、链接），直接映射到我们的原生排版渲染管线实现 **毫秒级安全沙箱预览（无 JS 执行风险）**。
- **双向工作流**：支持源码高亮编辑 / 原生阅读预览 / 分屏同步；支持一键将网页文档净化转换为 Markdown 或 `.docx`；若用户需要运行复杂交互式 JS 网页，提供快捷键一键调起系统默认浏览器预览。

---

### 模块 3：Word 引擎（`.docx`）

- **分层 DOM 与完整样式级联**：`Document` → `Section`（纸张/页边距/栏数/页眉页脚）→ `Block`（段落/表格/图片/分页符/目录）→ `InlineRun`；严格遵循 OOXML 继承链（直接格式 > 字符样式 > 段落样式 > BasedOn > 默认值 > 主题）。
- **独创双视图架构**：
  - **流式专注模式（Typora 风格）**：默认隐藏纸张边界与分页断层，享受纯粹流畅的长文写作体验；
  - **精确纸张分页模式**：自研 **异步增量分页引擎**——打开 500 页 `.docx` 同步排版前 3 页（**< 80 ms** 首屏渲染），其余页面在后台 Goroutine 静默流式完成；编辑局部仅重算至分页断点重新收敛。
- **排版与保真**：原生接入 Core Text / DirectWrite 度量实现精准 CJK 避头尾禁则断行；支持合并单元格、跨页表头重复、嵌入式/环绕图片、极简右侧批注卡片与修订审阅；**不引入任何低星社区 DOCX 库**，直接基于 Go 标准库 `archive/zip` + `encoding/xml` 自研统一无损 Round-Trip `.docx` Codec。

---

### 模块 4：Excel 引擎（`.xlsx` / `.csv` / `.tsv`）

- **面向 GC 零压力的稀疏列式瓦片存储**：
  - 将 `1,048,576 × 16,384` 逻辑网格切分为 `256 × 16` 稀疏 Tile，空区零内存；
  - 同列连续数值采用无指针纯值切片 `[]float64` + 位图掩码，**Go GC 扫描耗时趋近于 0**；
  - 全局字符串驻留池（String Interning）直接对应 `sharedStrings.xml`，文本内存直降 70%–85%。
- **120fps 纯 GPU 虚拟画布网格**：
  - 基于 `gfx.Canvas` 每帧仅绘制视口可见的 ~40×15 个单元格（单帧耗时 < 1 ms）；
  - 完整支持 4 象限冻结窗格、合并单元格、文本溢出、条件格式（数据条/色阶）、数字格式与拖拽填充柄；
  - 编辑时在单元格精确坐标动态挂载原生 `ui.TextInput`，零延迟适配所有中文/日文 IME 输入法。
- **多线程并行 DAG 增量公式引擎**：
  - `.xlsx` 流式读写采用 [`qax-os/excelize`](https://github.com/qax-os/excelize)（`github.com/xuri/excelize/v2`），词法解析采用 [`xuri/efp`](https://github.com/xuri/efp)；
  - 自研区间索引依赖图（大范围引用 `SUM(A1:A100000)` 以区间节点存储避免边爆炸），变更时仅对脏子图按拓扑层在后台 Goroutine Pool 并行求值，**UI 线程永不阻塞**；
  - 超大 CSV 走 `mmap` 分块索引，1 GB CSV **< 250 ms** 瞬开。

---

### 模块 5：PowerPoint 引擎（`.pptx`）

- **矢量场景图与三层母版继承**：完整对齐 PresentationML（`Slide Master` → `Slide Layout` → `Slide`）与 DrawingML 主题色板；经尽调 Go 生态无高星成熟 PPTX 库（现有开源库仅 1–2 星），**坚决基于 Go 标准库自研统一 `internal/ooxml` 保真 Codec**，与 `.docx` 共用 OPC 打包与 DrawingML 图形解析。
- **类 Figma / Keynote 极简无限画布**：
  - 硬件加速双指缩放/平移、GPU 缩略图纹理缓存（百页拖拽排序稳跑 120fps）；
  - 自研 2D 仿射变换矩阵栈与命中测试（解决当前 `mygo/ui` 通用布局任意角度旋转限制），支持 8 锚点缩放、任意角度旋转、编组与像素级智能吸附对齐线（Smart Guides）。
- **双屏演讲者模式与 Markdown 联动**：借助 `mygo.NewWindow` 原生多屏输出全屏播放与 GPU Shader 平滑转场；支持侧栏切换 Markdown 大纲快速生成高颜值演示文稿。

---

### 模块 6：PDF 极速查看引擎（`.pdf`）

**核心难题与破局思路**：在 Go 生态中，真实世界的 PDF 渲染（CMYK、ICC 色彩、JBIG2/JPEG2000 扫描图、CID 中文字体、透明叠加、表单 XObject）是极重型工程：
- 纯 Go 成熟库 `pdfcpu`（8.9k★）**不支持页面光栅化渲染**；
- 引入 `PDFium`（WASM/CGO）会使主包瞬间暴涨 **15–30 MB**，直接击穿 `< 15 MB` 体积红线；
- 引入 `MuPDF`（`gen2brain/go-fitz`）存在 **AGPL-3.0 强传染风险**且包体庞大。

**MyOffice 终极方案 —— 与 `egoist/mygo` 一脉相承的“零 CGO、0 MB 增量系统原生 PDF 后端”**：

| 目标平台 | 底层调用方式（`CGO_ENABLED=0`） | 系统内置原生引擎 | 主包体积增量 |
| :--- | :--- | :--- | :---: |
| **macOS** | `ebitengine/purego` 动态调用 | **CoreGraphics (`CGPDFDocument`) / PDFKit**（苹果 Preview.app 同款硬件级引擎） | **0 MB** |
| **Windows 10/11** | Go `syscall` / COM / WinRT | **`Windows.Data.Pdf` (`PdfDocument`)**（系统内置 Direct2D GPU 加速渲染） | **0 MB** |
| **Linux** | `ebitengine/purego` 动态 `dlopen` | 宿主桌面预装的 **`libpoppler-glib.so`**（几乎所有主流桌面发行版内置；无预装时提供按需下载外部 PDFium 动态库降级） | **0 MB** |

- **120fps GPU 分块瓦片渲染管线（Tiled Page Renderer）**：
  - 打开 1,000 页超长论文/财报 PDF 时，仅同步读取页数、每页几何尺寸与目录书签（**< 50 ms** 首屏框架上屏）；
  - 后台 Worker Pool 仅按当前视口及前后 ±2 页、按实际屏幕 DPI 与缩放倍率光栅化并上传为 GPU 纹理缓存（LRU 淘汰，内存极省）；
  - 高倍率放大（200%–800%）时自动切分为视口瓦片（Tiles）按需高清渲染，缩放过程先以低清纹理丝滑补间过渡、毫秒级替换高清切片，全程 **120 fps 零掉帧**。
- **Typora 级极简 PDF 阅读体验**：
  - 默认无边框纯粹阅读纸面；`Cmd+Shift+L` 一键呼出毛玻璃 **目录大纲（Outline）** 与 **页面缩略图**；
  - 支持连续滚动 / 单页 / 双页对开书籍视图、全文快速检索高亮（`Cmd+F`）、文本划选复制、页内超链接跳转、加密 PDF 密码解锁；
  - **GPU Shader 护眼暗色阅读模式**：利用 `ui/shader` 对 PDF 渲染纹理做实时智能亮度反色（文字/白纸转柔和深灰，同时尽量保护彩色图表与照片观感），夜间阅读极其舒适。
  - **与全套件无缝联动**：Word / Excel / PPT / Markdown 导出的 PDF 直接在同窗口新标签页毫秒级打开预览与校对。

---

## 五、精简后的核心开源依赖总表（已淘汰全部低星风险库）

> 经尽职调查，已淘汰所有低星/归档社区库，仅保留 **工业级高星或 Go 官方库** 进入核心依赖；完整尽调星标数据与淘汰原因见 [04-opensource-components.md](file:///Users/lgqfhwy/Documents/my_projects/my_office/docs/04-opensource-components.md)。

| 所属架构层 | 组件名称 | 开源链接 | 真实星标 / 背景 | 协议 | 包体影响 | 采用策略 |
| :--- | :--- | :--- | :--- | :---: | :---: | :--- |
| **桌面 GPU 框架** | **MyGo** | https://github.com/egoist/mygo <br> https://mygo.run | **~8.0k ★** (`v1.0-beta`) | MIT | ~7 MB | **核心底座**（通过 `gfx` 适配层严格隔离 Beta 期风险） |
| **零 CGO 基石** | **Purego** | https://github.com/ebitengine/purego | **~4.2k ★** | Apache-2.0 | 已内置 | MyGo 底层零 CGO 调用原生系统库基石 |
| **Excel 读写** | **Excelize** | https://github.com/qax-os/excelize | **~21.2k ★** | BSD-3 | ~2–3 MB | **核心采用**：Go 生态绝对霸主，`.xlsx` 流式读写 |
| **Excel 公式词法** | **EFP** | https://github.com/xuri/efp | ~137 ★ *(Excelize 同作者子包)* | BSD-3 | < 0.1 MB | **核心采用**：被 Excelize 内部强依赖，供自研 DAG 引擎使用 |
| **Markdown 解析** | **Goldmark** | https://github.com/yuin/goldmark | **~4.9k ★** *(Hugo 官方)* | MIT | ~0.3 MB | **核心采用**：100% CommonMark + GFM 增量块解析 |
| **JSON 引擎** | **tidwall/gjson** | https://github.com/tidwall/gjson | **~15.6k ★** | MIT | < 0.1 MB | **核心采用**：无反射零分配 JSONPath 检索与流式遍历 |
| **JSON 格式化** | **tidwall/pretty** | https://github.com/tidwall/pretty | ~425 ★ *(gjson 同作者)* | MIT | < 0.05 MB | **核心采用**：极简数百行零依赖格式化/压缩库 |
| **HTML 解析** | **golang.org/x/net/html** | https://github.com/golang/net | **Go 官方维护** | BSD-3 | ~0.2 MB | **核心采用**：纯 Go HTML5 规范解析，零浏览器预览 |
| **编码探测** | **golang.org/x/text** | https://github.com/golang/text | **Go 官方维护** | BSD-3 | ~0.5 MB | **核心采用**：按需引入子包处理 GBK/UTF-16/UTF-8 |
| **PDF 查看渲染** | **OS 原生 PDF 引擎** *(macOS PDFKit / WinRT `Windows.Data.Pdf` / Linux Poppler)* | 通过 https://github.com/ebitengine/purego 与 `syscall` 零 CGO 调用 | 系统内置（~4.2k★ `purego` 已内置） | 系统原生 | **0 MB！** | **核心采用**：0 体积增量、100% 工业级 PDF 兼容（CMYK/CJK/扫描图），规避 20MB PDFium 与 AGPL MuPDF |
| **PDF 矢量导出** | **gopdf** *(备选 `tdewolff/canvas`)* | https://github.com/signintech/gopdf <br> https://github.com/tdewolff/canvas | **~2.9k ★** <br> *(备选 ~1.9k ★)* | MIT | ~0.4 MB | **核心采用**：承接 `gfx.Canvas` 直出矢量 PDF + CJK 字体嵌入 |
| **DOCX / PPTX / 词法高亮 / 轻量公式图** | **基于 Go 标准库自研** | Go stdlib (`archive/zip`, `encoding/xml`) | Go 官方标准库 | BSD-3 | 极小 | **拒绝 1–136 星低验证库 & 拒绝 10MB 膨胀库**，100% 自主可控 |
| **高阶图表（可选外挂）** | **D2** | https://github.com/terrastruct/d2 | **~26.1k ★** | MPL-2.0 | 外置 (0 MB) | 按需下载外部 CLI 调用转 SVG，绝不打入主包 |
