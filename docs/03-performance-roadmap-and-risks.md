# 极致性能与极限包体工程、目录结构与落地路线图

---

## 一、极致性能与极限瘦身工程指南（如何做到“包最小、速度最快”）

想要真正做到跨平台桌面办公软件的**体积最小、启动最快、内存最省**，必须从第一行代码起就设立铁律级别的 **CI 性能与包体双红线**。

### 1.1 严苛的性能与体积预算红线（CI 自动化回归门禁）

| 指标维度 | 极限预算红线（P95） | 度量与门禁方式 |
| :--- | :--- | :--- |
| **核心单二进制体积（macOS / Win / Linux）** | **< 12–15 MB**（压缩发布包 **< 8–10 MB**） | 每次 PR 通过 `go tool nm` / 体积分析脚本审计，单次增量 > 300 KB 需人工审批 |
| **冷启动到首帧上屏（TTFF）** | **< 50–80 ms** | 应用进程启动至 GPU 首帧 Present 完成 |
| **按键输入到屏幕呈现（Input-to-Glass）** | **< 8 ms**（120Hz 单帧内） | 复用 `mygo/benchmarks/run` 的 Response Time 度量口径 |
| **文档滚动 / 缩放帧时间** | **< 8.3 ms**（稳跑 120 fps） | 连续滚动 10 秒掉帧率 < 0.5% |
| **空载静止 CPU / 内存** | **0.0% CPU / < 20 MB RSS** | 静置 10 秒后系统级采样 |
| **大文件首屏可交互时间** | **1GB TXT/CSV/JSON < 250 ms**<br>**1000页 PDF < 50 ms**<br>**10万行 XLSX < 200 ms**<br>**500页 DOCX < 80 ms** | 黄金测试集自动化压测 |

---

### 1.2 极限包体积控制（Binary Size Diet：如何死守 `< 15 MB`）

Go 原生二进制天然紧凑，但如果随意 `go get` 引入重型库，体积会迅速膨胀到 40–60 MB。以下是必须严守的 **六大瘦身铁律**：

1. **规避“词法表/数据表炸弹”：绝不全量引入 `alecthomas/chroma` 词法注册表**
   - 调研证实，默认引入 `alecthomas/chroma/v2/lexers` 会把 250+ 门语言的静态正则表通过 `init()` 全部打进二进制，**瞬间暴涨 5–15 MB**！
   - **对策**：自研极简零分配状态机词法高亮器，手写或精简覆盖最高频 ~20 种格式（JSON / HTML / XML / CSS / Markdown / JS / TS / Go / Python / SQL / Shell / YAML / C / C++ / Rust / Java），**编译后体积 < 50 KB，且解析速度比正则引擎快 10 倍以上！**
2. **严控静态资产与字体零内嵌**
   - **绝不打包中文字体或大型字体家族**（一套完整 Noto Sans CJK 字体就高达 15–30 MB）：100% 优雅复用操作系统自带顶级字库（macOS PingFang SC / SF Pro、Windows Microsoft YaHei UI / Segoe UI、Linux Noto Sans / Inter）。
   - **图标系统零位图**：全部 UI 图标采用精简单色 SVG Path 常量（总计 < 15 KB），由 `mygo/svg` 运行时按任意 DPI 矢量渲染。
3. **重型长尾能力与主二进制物理隔离**
   - 类似 `terrastruct/d2`（会增加 10+ MB）、老旧 `.doc/.xls/.ppt` 转换器等重型能力，**严禁静态链接入主程序**，统一走“按需下载的可选扩展”机制。
   - 对 `golang.org/x/text/encoding` 等大包，仅精确 import 所需的常用编码子包（`simplifiedchinese` / `traditionalchinese` / `japanese` / `unicode`），避免误引入全部历史冷门字符映射表（否则多增数 MB）。
4. **编译与链接极限优化**
   - 正式构建统一使用：
     ```bash
     CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o myoffice ./cmd/myoffice
     ```
   - 避免使用 `reflect` / `text/template` / `html/template` 在非必要热路径阻断 Go 链接器的死代码消除（Dead Code Elimination, DCE）。
5. **关于 UPX 壳压缩的客观取舍**
   - 虽然 UPX 可将 Go 二进制再压缩 ~50%，但在 **macOS 公证（Apple Notarization）易失败、Windows Defender/杀软高频误报、且启动时需额外 CPU 解压（拖慢冷启动 +20–50ms）**。
   - **策略**：优先靠**代码级零冗余瘦身**把原始二进制控制在 `< 12–15 MB`，仅对分发安装包（`.dmg` / `.msi` / `.tar.zst`）使用高压缩率 `zstd`，做到既无误报又保持 `< 80 ms` 瞬开！
6. **体积预算拆解目标（估算参考）**
   - Go Runtime + `egoist/mygo` 原生 GPU 底座：~7.5 MB
   - Markdown (`goldmark`) + TXT/JSON/HTML (`gjson`/`pretty`/`x/net/html`/`x/text`子集) + 自研词法高亮：~1.2 MB
   - Excel (`excelize` + `efp` + DAG 引擎)：~2.8 MB
   - Word / PPT 自研保真 OOXML 内核 + 排版/场景引擎：~1.8 MB
   - PDF 矢量导出 (`gopdf`) + 轻量图表/公式：~0.9 MB
   - PDF 极速查看（`purego`/WinRT 直调系统原生 PDF 引擎）：**~0.1 MB（几乎 0 增量！）**
   - **合计 stripped 单二进制：~13–14.5 MB（zstd 发布包 ~7–9 MB）**。

---

### 1.3 六大极致运行速度与内存优化手段

1. **按需懒初始化（Lazy Engine Boot）**
   - 启动进程时仅初始化窗口壳层与当前打开文件对应的单一模块；打开 `.txt` / `.md` / `.json` 时，Word/Excel/PPT 引擎处于完全未分配状态，将冷启动压至 **50–80 ms**、空载内存压至 **< 20 MB**。
2. **渲染热路径零堆分配（Zero-Allocation Draw Loop）**
   - `Draw` 回调内严禁产生临时 `string`、切片或逃逸闭包；复用预分配的 `DisplayList` 与 `sync.Pool`。
3. **SWAR / SIMD 加速超大文件扫描**
   - 针对 1 GB 级 `.txt` / `.log` / `.csv` / `.jsonl`，通过 `mmap` 零拷贝映射 + 64 位字宽 SWAR（SIMD Within A Register）并行查找 `\n` 与分隔符，吞吐轻松突破 **3–6 GB/s**，瞬间建立稀疏行偏移索引。
4. **Go GC 零扫描纯值数据结构（Pointer-Free Arenas）**
   - Excel 数值瓦片（`[]float64` + 位图）、JSON 扁平节点表（值类型结构体数组 + 整型索引）、全局 Interned Style ID（`uint32`）全部不含 Go 指针，让百万级数据下的 GC 标记停顿趋近于 **0 ms**。
5. **图片懒解码与视口 LRU 纹理缓存**
   - 打开大文档仅解析 ZIP 中央目录，绝不一次性全量解码图片；按当前缩放倍率降采样解码视口前后 ±2 页图片，内存直降 90%。
6. **全链路异步并发 + 双缓冲无锁快照**
   - 文件解压缩、公式并行重算、Word 后台分页、全文搜索、PDF 导出、防崩溃 WAL 全部运行在独立 Worker Pool，通过不可变快照与 UI 渲染线程通信，**主线程只做输入响应与 GPU 提交**。

---

## 二、推荐工程目录结构

```text
my_office/
├── cmd/
│   └── myoffice/                 # 应用主入口（极速冷启、文件关联与命令行参数路由）
├── internal/
│   ├── app/                      # 应用生命周期、多标签/单窗自适应壳层、Cmd+K 命令注册表
│   ├── theme/                    # Typora 风格极简主题系统（Paper / Newsprint / Minimal / Night）
│   ├── platform/
│   │   ├── gfx/                  # 统一 2D 矢量画布接口（屏蔽 mygo/ui 变动 + 直出 PDF）
│   │   ├── mygoadapter/          # egoist/mygo 绑定实现（Metal/D3D11/Vulkan、IME、毛玻璃、剪贴板）
│   │   ├── pdfnative/            # 0MB 增量系统原生 PDF 绑定（macOS PDFKit / WinRT Pdf / Linux Poppler）
│   │   └── osutil/               # mmap 零拷贝、SWAR 换行扫描、原子写盘、防崩溃 WAL
│   ├── core/
│   │   ├── document/             # 统一 Document 接口、Delta Undo/Redo 历史树、Dirty 状态
│   │   ├── text/                 # 通用 Piece Table / Rope、文本塑形 LRU 缓存、CJK 禁则断行
│   │   ├── highlight/            # 自研极简零分配状态机词法高亮器（< 50 KB，替代全量 Chroma）
│   │   ├── ooxml/                # OPC ZIP 保真容器、Unknown XML 透传与局部补丁、DrawingML 公共解析
│   │   ├── chart/                # 统一极简矢量图表渲染器（折线/柱状/饼图/散点）
│   │   ├── math/                 # 纯 Go LaTeX / OMML 公式排版器
│   │   └── export/               # DisplayList -> gopdf 矢量 PDF 导出与系统打印桥接
│   ├── engine/
│   │   ├── markdown/             # Markdown 模块：Goldmark 增量块、Typora 即时渲染、Mermaid SVG
│   │   ├── textdoc/              # 轻量文本与结构化模块：TXT/LOG (mmap)、JSON (gjson/pretty + Tree)、HTML (x/net/html)
│   │   ├── excel/                # Excel 模块：Excelize/EFP、稀疏列式瓦片、120fps 网格画布、并行 DAG 公式
│   │   ├── word/                 # Word 模块：DOCX 无损编解码、样式级联、流式/增量分页双视图
│   │   ├── ppt/                  # PPT 模块：PPTX 编解码、矢量场景图、2D 仿射变换、双屏演讲者模式
│   │   └── pdfview/              # PDF 查看模块：分块瓦片渲染、LRU GPU 纹理缓存、目录大纲、全文搜索与暗色反色 Shader
│   └── ui/
│       ├── shell/                # 默认零工具栏融合窗体、隐藏式大纲/文件树侧栏、极速启动器
│       ├── bubble/               # 选区按需浮现的液态毛玻璃迷你气泡与折叠检查器
│       └── palette/              # Cmd+K 全局命令面板与 / 斜杠插入菜单
├── benchmarks/                   # CI 自动化基准套件（包体积审计、冷启动、120fps 帧率、内存监控）
├── testdata/                     # 7 大格式黄金回归测试集（含 1GB 生成器、复杂 DOCX/XLSX/PPTX）
├── docs/                         # 调研与架构方案文档
├── go.mod
└── README.md
```

---

## 三、分阶段研发路线图（务实渐进，每阶段即出精品）

### Phase 0：极限性能原型与 MyGo 边界压测（第 1–3 周）
- **目标**：验证 `egoist/mygo` 在 macOS / Windows / Linux 三端的底层上限与包体积基线。
- **交付物**：
  - 搭建 `TitleBarHidden` + `plugins/glass` 极简无边框原型窗口，实测裸包体积与冷启动耗时（验证 `< 10 MB`、`< 60 ms`）。
  - PoC 1：验证 `ui.Painter` 绘制 100 万行虚拟网格 120fps + 原生 IME 悬浮输入法精准定位。
  - PoC 2：验证 `mmap` + SWAR 扫描 1 GB TXT/JSON 并在原生画布丝滑滚动。
  - 建立三端交叉编译 CI 与自动化二进制体积/启动时间监控。

### Phase 1：Typora 级极简壳层 + Markdown + PDF 查看 + TXT / JSON / HTML 模块（第 4–10 周）
- **目标**：**率先交付一款“超越 Typora 速度与体积极限的原生全能文档/阅读/文本神器”**，一次性跑通公共底座（Rope、词法高亮、Focus/打字机模式、大纲侧栏、`Cmd+K`、GPU 纹理缓存、矢量 PDF 导出与原生 PDF 查看）。
- **交付物**：
  - 完整极简无边框壳层（默认零工具栏、4 套极简主题、隐藏式大纲/文件树侧栏、`Cmd+K`）。
  - Markdown 即时渲染 / 源码 / 分屏三态、表格编辑、轻量流程图与公式、PDF 导出。
  - **PDF 极速查看**：macOS PDFKit / WinRT `Windows.Data.Pdf` / Linux Poppler 零 CGO 渲染、120fps GPU 分块缩放、目录大纲、全文搜索高亮、文字复制与护眼暗色 Shader。
  - TXT/LOG GB 级秒开 + 编码自动识别；JSON 源码/折叠树/JSONPath/一键格式化校验；HTML 源码 + 零浏览器纯 Go 原生预览与转 Markdown。

### Phase 2：Excel / CSV 模块（第 10–17 周）
- **目标**：打造“世界上启动最快、滚动最顺滑的跨平台电子表格”。
- **交付物**：
  - 稀疏列式瓦片存储 + 120fps GPU 虚拟网格（冻结窗格、合并单元格、条件格式、数字格式、填充柄）。
  - 基于 `Excelize` + `EFP` 的 `.xlsx` 无损流式读写与并行 DAG 增量公式引擎（首批 200+ 核心函数）。
  - `mmap` GB 级 CSV 极速浏览、JSON 数组一键转表格、轻量矢量图表。

### Phase 3：Word (`.docx`) 模块（第 18–27 周）
- **目标**：将 Typora 级的极简写作体验带入 `.docx`，同时攻克专业分页排版与无损回写。
- **交付物**：
  - OOXML 保真 Round-Trip 编解码内核 + 完整样式级联引擎。
  - 流式专注模式 + 异步增量纸张分页模式（页眉页脚、页码、跨页表格、图文混排、大纲目录）。
  - 极简批注浮卡、修订审阅、Markdown / HTML ⇄ DOCX 高质量互转。

### Phase 4：PowerPoint (`.pptx`) 模块与全套融合（第 28–36 周）
- **目标**：完成 7 大格式全覆盖闭环，发布 **MyOffice v1.0**。
- **交付物**：
  - `.pptx` 母版/版式/幻灯片保真读写与矢量场景图。
  - 类 Figma 极简无限画布（缩放、自研 2D 仿射旋转、编组、智能对齐吸附线、GPU 缩略图栏）。
  - 原生双屏演讲者模式 + GPU 平滑转场动画；Markdown 一键生成极简 PPT。
  - 全平台安装包打包（`.dmg` / `.msi` / `.AppImage`）、系统文件关联与自动更新。

---

## 四、关键技术风险矩阵与应对策略

| 风险项 | 严重程度 | 应对策略 |
| :--- | :---: | :--- |
| **1. `egoist/mygo` Beta 期 API 变动或底层缺陷** | 高 | 严格通过 `internal/platform/gfx` 与 `mygoadapter` 隔离；锁定版本 Tag + 维护补丁分支并反哺上游 PR |
| **2. 依赖失控导致二进制体积突破 15 MB 红线** | 高 | CI 强制运行体积增量审计；核心高亮自研零分配状态机替代全量 `chroma`；`D2` 等重型组件坚决外置 |
| **3. OOXML 规范极其庞大（5000+ 页）** | 高 | **80/20 实用主义 + 100% 无损 Round-Trip**：95% 高频排版做到像素级精致，5% 冷门元素友好占位且保存时原样透传 XML 字节 |
| **4. 复杂 HTML 页面含 CSS Grid/Flex 或重度 JS** | 中 | 明确产品定位为“轻量静态 HTML 文档编辑与安全极速阅读”，覆盖 90% 常见文档型 HTML/CSS，复杂动态网页一键交由系统默认浏览器打开，绝不为边缘场景引入 100MB WebView |
| **5. 跨平台字体缺失引起 Word/PPT 换行偏移** | 中高 | 内置宽度度量匹配的智能字体回退表 + 支持解析 `.docx`/`.pptx` 内嵌字体子集 |
| **6. 三端复杂 IME 输入法细节差异** | 中高 | Phase 0 即建立 macOS / Windows（微软拼音/搜狗/Rime）/ Linux（Fcitx5/IBus）专项回归验证清单 |
| **7. Linux 精简环境缺失 `libpoppler-glib`** | 低中 | Linux 启动 PDF 查看时自动探测 `libpoppler-glib.so`，若缺失则引导一键下载轻量独立 PDFium 外部插件，不阻塞主程序安装与极小包体 |
