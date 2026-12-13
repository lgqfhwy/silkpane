package shell

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/lgqfhwy/silkpane/internal/core/export"
	"github.com/lgqfhwy/silkpane/internal/engine/excel"
	mdeng "github.com/lgqfhwy/silkpane/internal/engine/markdown"
	"github.com/lgqfhwy/silkpane/internal/engine/ppt"
	"github.com/lgqfhwy/silkpane/internal/engine/textdoc"
	"github.com/lgqfhwy/silkpane/internal/engine/word"
	"github.com/lgqfhwy/silkpane/internal/platform/osutil"
)

// DocKind enumerates the natively supported document types.
type DocKind uint8

const (
	KindMarkdown DocKind = iota
	KindWord
	KindExcel
	KindPPT
	KindPDF
	KindTXT
	KindJSON
	KindHTML
	KindCode
	KindImage
)

func (k DocKind) Badge() string {
	switch k {
	case KindImage:
		return "IMG"
	case KindMarkdown:
		return "MD"
	case KindWord:
		return "DOCX"
	case KindExcel:
		return "XLSX"
	case KindPPT:
		return "PPTX"
	case KindPDF:
		return "PDF"
	case KindTXT:
		return "TXT"
	case KindJSON:
		return "JSON"
	case KindCode:
		return "CODE"
	case KindHTML:
		return "HTML"
	default:
		return "FILE"
	}
}

func (k DocKind) DefaultExt() string {
	switch k {
	case KindImage:
		return ".png"
	case KindMarkdown:
		return ".md"
	case KindWord:
		return ".docx"
	case KindExcel:
		return ".xlsx"
	case KindPPT:
		return ".pptx"
	case KindPDF:
		return ".pdf"
	case KindTXT:
		return ".txt"
	case KindJSON:
		return ".json"
	case KindCode:
		return ".go"
	case KindHTML:
		return ".html"
	default:
		return ".txt"
	}
}

// DetectKind classifies a file path by extension.
func DetectKind(path string) DocKind {
	if isPicturePath(path) {
		return KindImage
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".log", ".txt":
		return KindTXT
	case ".md", ".markdown", ".mdown":
		return KindMarkdown
	case ".docx":
		return KindWord
	case ".xlsx", ".xlsm", ".csv", ".tsv":
		return KindExcel
	case ".pptx":
		return KindPPT
	case ".pdf":
		return KindPDF
	case ".json", ".jsonc", ".jsonl", ".ndjson":
		return KindJSON
	case ".html", ".htm":
		return KindHTML
	}
	if editor.LanguageFor(path) != nil {
		return KindCode
	}
	return KindTXT
}

// TabDoc holds the live state of one open document tab.
type TabDoc struct {
	ID                         int
	Kind                       DocKind
	Title, Path                string
	Dirty                      bool
	Encoding                   string
	tools, findOpen, findFocus bool
	navVersion                 uint64

	picture  *pictureView
	mdImages *markdownImages

	// Text editor state
	structureReady       bool
	structureVersion     uint64
	Editor               *editor.State
	pageScroll           ui.ScrollState
	headings             []mdeng.Heading
	statsVersion         uint64
	wordCountLabel       string
	statValues           [4]string
	largeReader          *bufio.Reader
	largeCount           mdeng.WordCounter
	MDMode               int // 0 = Typora Live, 1 = Source, 2 = Split Preview
	FocusMode            bool
	SoftWrap             bool
	LargeText            *textdoc.LargeTextIndex
	LargeScroll          ui.ScrollState
	lines, mono, logView bool
	hit, matchCount      int
	logLine              string
	logExpanded          bool
	FindQuery            string
	FindHits             []int
	logSearch            string
	jumpToLine           bool

	// Code view state
	CodeLang string

	codeDirtyV uint64

	// JSON view state
	jsonPath          string
	jsonLimit         int
	jsonLine, jsonCol int
	jsonData          string
	jsonTruncated     bool
	jsonRows          []treeRow
	jsonTabular       bool
	JSONViewMode      int // 0 = Source, 1 = Tree View
	JSONQuery         string
	JSONQueryOut      string
	JSONTree          *textdoc.JSONNode
	JSONValid         bool
	JSONErrMsg        string

	// Word state
	WordDoc     *word.Document
	WordRT      *richtext.Document
	WordScroll  ui.ScrollState
	wordPages   wordPagination
	wordURL     string
	focusEditor bool

	// Excel state
	Workbook                   *excel.Workbook
	SheetIdx                   int
	SelAnchorRow, SelAnchorCol int
	xl                         excelViewState
	SelRow                     int
	SelCol                     int
	EditingCell                bool
	CellInput                  string
	GridScroll                 ui.ScrollState

	// PPT state
	Deck                     *ppt.Deck
	SlideIdx                 int
	ShowSlides               bool
	hideSlides               bool
	inspector                bool
	SelShapeID               int
	SelTableRow, SelTableCol int
	history                  ppt.DeckUndoStack
	gesture                  *pptGesture
	inline                   *pptInline
	picker                   string
	ActiveGuides             []ppt.Guide
	Presenting               bool
	hintUntil                time.Time
	SlideImages              map[string]*ui.Bitmap

	// PDF state
	pageOffsets  []float32
	PDFDoc       fallbackPDFHandle
	PDFNative    *nativePDFDoc
	PDFZoom      float64
	PDFScroll    ui.ScrollState
	PDFPass      string
	PDFCurPage   int
	PDFFindQuery string
	PDFFindFocus bool
}

func (d *TabDoc) filename() string {
	if d.Title != "" {
		return d.Title
	}
	if d.Path != "" {
		return filepath.Base(d.Path)
	}
	return "Untitled" + d.Kind.DefaultExt()
}

func (d *TabDoc) DisplayTitle() string {
	if d.Dirty {
		return d.filename() + " •"
	}
	return d.filename()
}

func (d *TabDoc) releaseImages() {
	if d.mdImages != nil {
		d.mdImages.cancel()
		d.mdImages = nil
		// Block content closures reference the document image cache.
		d.Editor.SetBlocks(nil)
	}
	if d.picture != nil {
		d.picture.release()
	}
}

func (d *TabDoc) Close() {
	d.releaseImages()
	d.picture = nil
	if d.LargeText != nil {
		d.largeReader = nil
		_ = d.LargeText.Close()
		d.LargeText = nil
	}
	if d.PDFNative != nil {
		d.PDFNative.Close()
		d.PDFNative = nil
	}
	closeFallbackPDF(d)
}

// updateWordCount caches the display strings alongside the text revision.
// Mapped documents are immutable. Read a bounded amount per visible frame so
// hovering a multi-GB log never requires a whole-file string or a blocking scan.
func (d *TabDoc) updateWordCount() bool {
	var version uint64
	switch {
	case d.Editor != nil:
		version = d.Editor.Buffer.Version()
	case d.WordRT != nil:
		version = d.WordRT.Version()
	}
	if d.wordCountLabel != "" && d.statsVersion == version && d.largeReader == nil {
		return true
	}
	var s mdeng.Stats
	switch {
	case d.Editor != nil:
		s = mdeng.ComputeStats(d.Editor.Buffer.String())
	case d.LargeText != nil:
		if d.largeReader == nil {
			d.largeReader = bufio.NewReader(d.LargeText.Reader())
			d.wordCountLabel = "Counting…"
			d.statValues = [4]string{"…", "…", "…", "…"}
		}
		for range 128 << 10 {
			r, _, err := d.largeReader.ReadRune()
			if err != nil {
				d.largeReader = nil
				break
			}
			d.largeCount.AddRune(r)
		}
		if d.largeReader != nil {
			return false
		}
		s = d.largeCount.Stats()
	case d.WordRT != nil:
		s = mdeng.ComputeStats(d.WordRT.Text().PlainText())
	default:
		s = mdeng.ComputeStats(d.WordDoc.Text.PlainText())
	}
	d.statsVersion = version
	d.statValues = [4]string{formatCount(s.Words), formatCount(s.Chars), formatCount(s.Lines), "~" + formatCount((s.Words+199)/200) + " min"}
	d.wordCountLabel = d.statValues[0] + " Words"
	if s.Words == 1 {
		d.wordCountLabel = "1 Word"
	}
	return true
}

func formatCount(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func newTextEditor(filename, text string) *editor.State {
	buf := editor.NewBuffer(text)
	if lang := editor.LanguageForText(filename, text); lang != nil {
		buf.SetLanguage(lang)
	}
	return &editor.State{
		Buffer:        buf,
		RenderFindBar: renderEditorFind,
		SoftWrap:      true,
	}
}

// OpenDocument loads a supported document without touching unrelated engines.
func OpenDocument(id int, path string, onPDFReady func()) (*TabDoc, error) {
	return openDocument(id, path, onPDFReady, false)
}

func openDocument(id int, path string, onPDFReady func(), useNativePDF bool) (*TabDoc, error) {
	kind := DetectKind(path)
	doc := &TabDoc{
		ID:       id,
		Kind:     kind,
		Title:    filepath.Base(path),
		Path:     path,
		Encoding: "UTF-8",
		SoftWrap: true,
		PDFZoom:  1.25,
	}

	switch kind {
	case KindImage:
		if _, err := os.Stat(path); err != nil {
			return nil, err
		}
		doc.picture = &pictureView{fit: true}
	case KindMarkdown, KindTXT, KindCode, KindHTML, KindJSON:
		if kind != KindMarkdown && kind != KindJSON {
			doc.logView = strings.EqualFold(filepath.Ext(path), ".log")
			if doc.logView {
				doc.lines, doc.mono, doc.SoftWrap = true, true, false
			}
			info, err := os.Stat(path)
			if err != nil {
				return nil, err
			}
			if info.Size() >= textdoc.LargeFileThreshold {
				// A large download with a missing extension can be a photo.
				// Check the signature before mapping and indexing it as text.
				f, err := os.Open(path)
				if err != nil {
					return nil, err
				}
				var header [12]byte
				n, _ := f.Read(header[:])
				f.Close()
				if pictureHeader(header[:n]) {
					doc.Kind, doc.picture = KindImage, &pictureView{fit: true}
					break
				}
				idx, err := textdoc.OpenLargeText(path)
				if err != nil {
					return nil, err
				}
				doc.LargeText = idx
				doc.Encoding = idx.Encoding()
				if lang := editor.LanguageFor(path); lang != nil && kind != KindTXT {
					doc.CodeLang = lang.Name
				}
				break
			}
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if pictureHeader(raw) {
			doc.Kind, doc.picture = KindImage, &pictureView{fit: true}
			break
		}
		txt, enc := textdoc.DetectAndDecode(raw)
		doc.Encoding = enc
		doc.Editor = newTextEditor(path, txt)
		switch kind {
		case KindJSON:
			doc.JSONValid = true
		case KindTXT, KindCode, KindHTML:
			if !doc.logView && (kind == KindHTML || kind == KindCode || doc.Editor.Buffer.Language() != nil) {
				doc.configureCode()
			}
		}

	case KindWord:
		wd, err := word.OpenDOCX(path)
		if err != nil {
			return nil, err
		}
		doc.WordDoc = wd
		doc.WordRT = richtext.NewDocument(wd.Text)
		doc.WordRT.SetSelection(0, 0)

	case KindExcel:
		ext := strings.ToLower(filepath.Ext(path))
		var wb *excel.Workbook
		var err error
		if ext == ".csv" || ext == ".tsv" {
			wb, err = excel.OpenCSV(path)
		} else {
			wb, err = excel.OpenXLSX(path)
		}
		if err != nil {
			return nil, err
		}
		doc.Workbook = wb

	case KindPPT:
		dk, err := ppt.OpenPPTX(path)
		if err != nil {
			return nil, err
		}
		doc.Deck = dk

	case KindPDF:
		if useNativePDF && supportsNativePDFHost {
			if nd, err := openNativePDFDoc(path); err == nil && nd != nil {
				doc.PDFNative = nd
				break
			}
		}
		if err := openFallbackPDF(doc, path, onPDFReady); err != nil {
			return nil, err
		}
	}
	return doc, nil
}

// NewBlankTab creates a completely empty, unmodified document for any editable format.
func NewBlankTab(id int, kind DocKind) *TabDoc {
	doc := &TabDoc{
		ID:       id,
		Kind:     kind,
		Title:    "Untitled" + kind.DefaultExt(),
		Encoding: "UTF-8",
		SoftWrap: true,
		PDFZoom:  1.25,
	}
	switch kind {
	case KindMarkdown:
		doc.Editor = newTextEditor(doc.Title, "")
	case KindWord:
		doc.WordDoc = word.NewDocument()
		doc.WordRT = richtext.NewDocument(doc.WordDoc.Text)
	case KindExcel:
		doc.Workbook = excel.NewWorkbook()
	case KindPPT:
		doc.Deck = ppt.NewBlankDeck()
	case KindCode:
		doc.Editor = newTextEditor(doc.Title, "")
		doc.configureCode()
	case KindTXT:
		doc.Editor = newTextEditor(doc.Title, "")
	case KindJSON:
		doc.Editor = newTextEditor(doc.Title, "")
		doc.JSONValid = true
	case KindHTML:
		doc.Editor = newTextEditor(doc.Title, "")
		doc.configureCode()
	}
	return doc
}

// NewSampleTab creates a clean, ready-to-edit document for any format.
func NewSampleTab(id int, kind DocKind) *TabDoc {
	doc := &TabDoc{
		ID:       id,
		Kind:     kind,
		Encoding: "UTF-8",
		SoftWrap: true,
		PDFZoom:  1.25,
	}
	switch kind {
	case KindMarkdown:
		doc.Title = "Welcome.md"
		doc.Editor = newTextEditor("Welcome.md", sampleMarkdown)
	case KindWord:
		doc.Title = "Proposal.docx"
		doc.WordDoc = word.NewSampleDocument()
		doc.WordRT = richtext.NewDocument(doc.WordDoc.Text)
	case KindExcel:
		doc.Title = "Financials.xlsx"
		doc.Workbook = excel.NewSampleWorkbook()
	case KindPPT:
		doc.Title = "Keynote.pptx"
		doc.Deck = ppt.NewSampleDeck()
	case KindCode:
		doc.Title = "hello.go"
		doc.Editor = newTextEditor(doc.Title, "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello, world!\")\n}\n")
		doc.configureCode()
	case KindTXT:
		doc.Title = "Notes.txt"
		doc.Editor = newTextEditor("Notes.txt", "Silkpane Plain Text — Zero distractions, instant open for GB-scale logs.\n\nPress ⌘K to open the Command Palette, or ⌘⇧L to toggle the sidebar.\n")
	case KindJSON:
		doc.Title = "config.json"
		doc.Editor = newTextEditor("config.json", sampleJSON)
		doc.JSONValid = true
	case KindHTML:
		doc.Title = "article.html"
		doc.Editor = newTextEditor("article.html", sampleHTML)
		doc.configureCode()
	}
	return doc
}

func (d *TabDoc) canSave() bool {
	return d != nil && d.Kind != KindPDF && d.LargeText == nil && (d.Kind != KindImage || d.Editor != nil)
}

func (d *TabDoc) canExport() bool {
	return d != nil && d.Kind != KindPDF && d.Kind != KindImage
}

// Save writes the active document atomically to path.
func (d *TabDoc) Save(path string) error {
	if d.Kind == KindImage && d.Editor == nil {
		return fmt.Errorf("image previews cannot overwrite files")
	}
	if path == "" {
		return fmt.Errorf("empty save path")
	}
	switch d.Kind {
	case KindCode, KindHTML, KindImage: // Only an SVG with its source editor can reach here.
		if d.Editor == nil {
			return fmt.Errorf("read-only large file mode")
		}
		mode := os.FileMode(0o644)
		target := path
		if info, err := os.Stat(path); err == nil {
			if path == d.Path && !d.Editor.Buffer.Modified() {
				d.Dirty = false
				return nil
			}
			mode = info.Mode().Perm()
			// Keep a script's symlink and executable permissions on atomic replacement.
			target, err = filepath.EvalSymlinks(path)
			if err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		var buf bytes.Buffer
		if _, err := d.Editor.Buffer.WriteTo(&buf); err != nil {
			return err
		}
		data, err := textdoc.Encode(buf.Bytes(), d.Encoding)
		if err != nil {
			return err
		}
		if err := osutil.WriteFileAtomic(target, data, mode); err != nil {
			return err
		}
		d.Editor.Buffer.MarkSaved()
		d.Path, d.Title, d.Dirty = path, filepath.Base(path), false
		if d.picture != nil && pictureExt(path) != "svg" {
			d.picture.release()
			d.Kind, d.picture = KindCode, nil
		}
		return nil
	case KindMarkdown, KindTXT, KindJSON:
		if d.Editor == nil {
			return fmt.Errorf("read-only large file mode")
		}
		var buf bytes.Buffer
		if _, err := d.Editor.Buffer.WriteTo(&buf); err != nil {
			return err
		}
		data, err := textdoc.Encode(buf.Bytes(), d.Encoding)
		if err != nil {
			return err
		}
		if err := osutil.WriteFileAtomic(path, data, 0o644); err != nil {
			return err
		}
		d.Editor.Buffer.MarkSaved()
		d.Path = path
		d.Title = filepath.Base(path)
		d.Dirty = false
		return nil

	case KindWord:
		if d.WordRT != nil {
			d.WordDoc.Text = d.WordRT.Text()
		}
		if err := d.WordDoc.SaveDOCX(path); err != nil {
			return err
		}
		d.Path = path
		d.Title = filepath.Base(path)
		d.Dirty = false
		return nil

	case KindExcel:
		d.finishCell(true)
		ext := strings.ToLower(filepath.Ext(path))
		var err error
		if ext == ".csv" || ext == ".tsv" {
			err = d.Workbook.SaveCSV(d.SheetIdx, path)
		} else {
			err = d.Workbook.SaveXLSX(path)
		}
		if err != nil {
			return err
		}
		d.Path = path
		d.Title = filepath.Base(path)
		d.Dirty = false
		return nil

	case KindPPT:
		d.finishInline(true)
		if err := d.Deck.SavePPTX(path); err != nil {
			return err
		}
		d.Path = path
		d.Title = filepath.Base(path)
		d.Dirty = false
		return nil

	case KindPDF:
		return fmt.Errorf("PDF is open in read-only viewer mode")
	}
	return nil
}

// ExportPDF exports the active document to a vector PDF file.
func (d *TabDoc) ExportPDF(outPath string) error {
	switch d.Kind {
	case KindMarkdown:
		blocks := mdeng.ToExportBlocks(d.Editor.Buffer.String())
		return export.ExportDocumentPDF(outPath, d.Title, blocks)
	case KindCode, KindHTML:
		if d.Editor != nil {
			snap := d.Editor.Buffer.Snapshot()
			return export.ExportCodePDF(outPath, snap.LineCount(), snap.Line)
		}
		// The export may outlive its tab. Own the mapping for its duration.
		idx, err := textdoc.OpenLargeText(d.Path)
		if err != nil {
			return err
		}
		defer idx.Close()
		return export.ExportCodePDF(outPath, idx.LineCount(), idx.Line)
	case KindTXT, KindJSON:
		src := ""
		if d.Editor != nil {
			src = d.Editor.Buffer.String()
		}
		return export.ExportDocumentPDF(outPath, d.Title, []export.Block{{Text: src, Code: d.Kind == KindJSON}})
	case KindWord:
		if d.WordRT != nil {
			d.WordDoc.Text = d.WordRT.Text()
		}
		return d.WordDoc.ExportPDF(outPath)
	case KindExcel:
		return d.Workbook.ExportPDF(d.SheetIdx, outPath)
	case KindPPT:
		return d.Deck.ExportPDF(outPath)
	default:
		return fmt.Errorf("export not supported for %s", d.Kind.Badge())
	}
}

const sampleMarkdown = `# Silkpane

> The fastest, cleanest, zero-bloat cross-platform office suite — built in pure Go on **egoist/mygo**.

## Typora-Style Seamless Writing

Write naturally without toolbars getting in your way. Move your cursor off any line to see Markdown syntax fade away; place your cursor back on the line to edit raw source immediately.

- [x] Native Metal / Direct3D 11 / Vulkan **120 fps** GPU rendering
- [x] Read office documents and browse source code in **37 languages**
- [x] **0 MB** OS-native PDF viewing (CoreGraphics / WinRT / Poppler)
- [ ] Press ` + "`⌘K`" + ` to open the Command Palette or ` + "`⌘⇧L`" + ` to reveal Files

## Benchmark Comparison

| Engine | Cold Start | Idle CPU | Binary Size |
| --- | --- | --- | --- |
| Silkpane (MyGo Native) | < 80 ms | 0.0% | < 15 MB |
| Electron Office Suites | 3.0–5.0 s | 2–8% | 300+ MB |
| Legacy C++ Suites | 1.5–4.0 s | 1–5% | 1+ GB |

## Keyboard Shortcuts

- ` + "`⌘K`" + ` — Command Palette (search files, convert formats, export PDF)
- ` + "`⌘O`" + ` / ` + "`⌘S`" + ` — Open / Save local file (or drag & drop any file onto this window)
- ` + "`⌘⇧L`" + ` — Toggle the Files sidebar
- ` + "`⌘/`" + ` — Switch Live / Source / Split mode
`

const sampleJSON = `[
  {
    "format": "Word (.docx)",
    "engine": "Pure Go OOXML Round-Trip",
    "speedMs": 35,
    "status": "ready"
  },
  {
    "format": "Excel (.xlsx / .csv)",
    "engine": "Sparse Columnar Tiles + Parallel DAG",
    "speedMs": 14,
    "status": "ready"
  },
  {
    "format": "PowerPoint (.pptx)",
    "engine": "16:9 Vector Scene Graph + Smart Guides",
    "speedMs": 22,
    "status": "ready"
  },
  {
    "format": "PDF (.pdf)",
    "engine": "OS Native CoreGraphics / WinRT / Poppler (0 MB)",
    "speedMs": 28,
    "status": "ready"
  }
]`

const sampleHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Reading list</title>
</head>
<body>
  <h1>Reading list</h1>
  <p>Bring a <strong>favorite passage</strong> to our next meeting.</p>
</body>
</html>`

func (d *TabDoc) refreshStructure() {
	if d.Editor == nil {
		return
	}
	v := d.Editor.Buffer.Version()
	if d.structureReady && v == d.structureVersion {
		return
	}
	switch d.Kind {
	case KindMarkdown:
		// Rebuild lazily when the outline is visible.
		d.headings = nil
	case KindJSON:
		src := d.Editor.Buffer.String()
		d.rebuildJSON(src)
		if !d.structureReady && d.JSONViewMode == 0 {
			d.focusEditor = true
		}
	default:
		return
	}
	d.structureReady, d.structureVersion = true, v
	if v > 0 && d.Editor.Buffer.Modified() {
		d.Dirty = true
	}
}
