package shell

import (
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
	"github.com/lgqfhwy/silkpane/internal/core/highlight"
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
	KindCode
	KindImage
	KindVideo
)

func (k DocKind) Badge() string {
	switch k {
	case KindVideo:
		return "VIDEO"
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
	case KindCode:
		return "CODE"
	default:
		return "FILE"
	}
}

func (k DocKind) DefaultExt() string {
	switch k {
	case KindVideo:
		return ".mp4"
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
	default:
		return ".txt"
	}
}

// DetectKind classifies a file path by extension.
func DetectKind(path string) DocKind {
	if isVideoPath(path) {
		return KindVideo
	}
	if isPicturePath(path) {
		return KindImage
	}
	switch strings.ToLower(filepath.Ext(path)) {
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
	}
	return KindCode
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
	video    *videoView
	mdImages *markdownImages

	// Text editor state
	editorVersion   uint64
	Editor          *editor.State
	pageScroll      ui.ScrollState
	headings        []mdeng.Heading
	statsVersion    uint64
	wordCountLabel  string
	statValues      [4]string
	MDMode          int
	mdPosition      markdownPosition
	FocusMode       bool
	LargeText       *textdoc.LargeTextIndex
	LargeScroll     ui.ScrollState
	largeSyntax     highlight.Language
	hit, matchCount int
	expandedLine    string
	lineExpanded    bool
	FindQuery       string
	FindHits        []int
	lastSearch      string
	jumpToLine      bool

	// Code view state
	CodeLang       string
	positionOffset int
	positionLabel  string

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
	pageOffsets              []float32
	PDFDoc                   fallbackPDFHandle
	PDFNative                *nativePDFDoc
	PDFZoom                  float64
	pdfManual                bool
	pdfWidest, pdfLayoutZoom float64
	pdfHeight                float32
	PDFScroll                ui.ScrollState
	PDFPass                  string
	PDFCurPage               int
	PDFFindQuery             string
	PDFFindFocus             bool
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

func (d *TabDoc) isEdited() bool {
	return d.Dirty || d.inline != nil && d.inline.changed
}

func (d *TabDoc) DisplayTitle() string {
	if d.isEdited() {
		return d.filename() + " •"
	}
	return d.filename()
}

func (d *TabDoc) releaseImages() {
	if d.mdImages != nil {
		d.mdImages.close()
		d.mdImages = nil
		// Block content closures reference the document image cache.
		d.Editor.SetBlocks(nil)
	}
	if d.picture != nil {
		d.picture.release()
	}
}

func (d *TabDoc) Close() {
	if d.video != nil {
		d.video.close()
		d.video = nil
	}
	d.releaseImages()
	d.picture = nil
	if d.LargeText != nil {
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
func (d *TabDoc) updateWordCount() {
	var version uint64
	switch {
	case d.Editor != nil:
		version = d.Editor.Buffer.Version()
	case d.WordRT != nil:
		version = d.WordRT.Version()
	}
	if d.wordCountLabel != "" && d.statsVersion == version {
		return
	}
	var s mdeng.Stats
	switch {
	case d.Editor != nil:
		s = mdeng.ComputeStats(d.Editor.Buffer.String())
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
}

func formatCount(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func (d *TabDoc) initText(text string) {
	d.Editor = &editor.State{
		Buffer:        editor.NewBuffer(text),
		RenderFindBar: renderEditorFind,
	}
	if d.Kind == KindMarkdown {
		d.Editor.SoftWrap = true
		d.Editor.Buffer.SetLanguage(editor.LanguageForText(d.filename(), text))
		return
	}
	d.Editor.Label = "Source code"
	d.Editor.Font = ui.Font{Size: 14}
	d.Editor.LineHeight = 1.6
	d.Editor.LineNumbers = editor.LineNumbersOn
	d.Editor.Indent = editor.IndentDetect
	d.Editor.Bindings = []editor.Binding{{Mods: ui.Cmd, Key: ui.KeyG, Command: editor.GoToLine}}
	d.setLanguage(codeLanguage(d.filename(), text))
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
		PDFZoom:  1,
	}

	switch kind {
	case KindVideo:
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("expected a video file")
		}
		doc.video = &videoView{}
	case KindImage:
		if _, err := os.Stat(path); err != nil {
			return nil, err
		}
		doc.picture = &pictureView{fit: true}
	case KindMarkdown, KindCode:
		if kind == KindCode {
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
				doc.detectLanguage()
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
		doc.initText(txt)
		if kind == KindMarkdown {
			doc.setMarkdownReading(true)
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
		if supportsNativePDFHost && (useNativePDF || nativePDFOnly) {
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
		PDFZoom:  1,
	}
	switch kind {
	case KindMarkdown, KindCode:
		doc.initText("")
	case KindWord:
		doc.WordDoc = word.NewDocument()
		doc.WordRT = richtext.NewDocument(doc.WordDoc.Text)
	case KindExcel:
		doc.Workbook = excel.NewWorkbook()
	case KindPPT:
		doc.Deck = ppt.NewBlankDeck()
	}
	return doc
}

// NewSampleTab creates a clean, ready-to-edit document for any format.
func NewSampleTab(id int, kind DocKind) *TabDoc {
	doc := &TabDoc{
		ID:       id,
		Kind:     kind,
		Encoding: "UTF-8",
		PDFZoom:  1,
	}
	switch kind {
	case KindMarkdown:
		doc.Title = "Welcome.md"
		doc.initText(sampleMarkdown())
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
		doc.initText("package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello, world!\")\n}\n")
	}
	return doc
}

func (d *TabDoc) canSave() bool {
	return d != nil && d.Kind != KindPDF && d.Kind != KindVideo && d.LargeText == nil && (d.Kind != KindImage || d.Editor != nil)
}

func (d *TabDoc) canExport() bool {
	return d != nil && d.Kind != KindPDF && d.Kind != KindImage && d.Kind != KindVideo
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
	case KindCode, KindImage: // Only an SVG with its source editor can reach here.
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
		changedPath := d.Path != path
		d.Path, d.Title, d.Dirty = path, filepath.Base(path), false
		if d.picture != nil && pictureExt(path) != "svg" {
			d.picture.release()
			d.Kind, d.picture = KindCode, nil
		}
		if changedPath && d.Kind == KindCode {
			d.detectLanguage()
		}
		return nil
	case KindMarkdown:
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
		d.commitInline()
		if err := d.Deck.SavePPTX(path); err != nil {
			return err
		}
		d.Path = path
		d.Title = filepath.Base(path)
		d.Dirty = false
		return nil

	case KindPDF:
		return fmt.Errorf("PDF is open in read-only viewer mode")
	case KindVideo:
		return fmt.Errorf("video previews are read-only")
	}
	return nil
}

// ExportPDF exports the active document to a vector PDF file.
func (d *TabDoc) ExportPDF(outPath string) error {
	switch d.Kind {
	case KindMarkdown:
		blocks := mdeng.ToExportBlocks(d.Editor.Buffer.String())
		return export.ExportDocumentPDF(outPath, d.Title, blocks)
	case KindCode:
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

func sampleMarkdown() string {
	return `# Silkpane

> The fastest, cleanest, zero-bloat cross-platform office suite — built in pure Go on **egoist/mygo**.

## Typora-Style Seamless Writing

Move your cursor into formatted text or a code block to edit its Markdown. Move out to see the preview again.

- [x] Native Metal / Direct3D 11 / Vulkan **120 fps** GPU rendering
- [x] Read office documents and browse source code in **37 languages**
- [x] **0 MB** OS-native PDF viewing (CoreGraphics / WinRT / Poppler)
- [ ] Use the pencil to edit and the book to return to reading

## Benchmark Comparison

| Engine | Cold Start | Idle CPU | Binary Size |
| --- | --- | --- | --- |
| Silkpane (MyGo Native) | < 80 ms | 0.0% | < 15 MB |
| Electron Office Suites | 3.0–5.0 s | 2–8% | 300+ MB |
| Legacy C++ Suites | 1.5–4.0 s | 1–5% | 1+ GB |

## Keyboard Shortcuts

- ` + "`" + ui.ShortcutText(ui.Cmd, ui.KeyO) + "`" + ` / ` + "`" + ui.ShortcutText(ui.Cmd, ui.KeyS) + "`" + ` — Open / Save local file (or drag & drop any file onto this window)
- ` + "`" + ui.ShortcutText(ui.Cmd|ui.Shift, ui.KeyL) + "`" + ` — Toggle the Files sidebar
- ` + "`" + ui.ShortcutText(ui.Cmd, ui.KeySlash) + "`" + ` — Switch between Live and Source while editing
`
}

// Check for edits without copying or parsing the buffer on each frame.
func (d *TabDoc) refreshEditor() {
	if d.Editor == nil {
		return
	}
	if v := d.Editor.Buffer.Version(); v != d.editorVersion {
		d.editorVersion = v
		d.positionLabel = ""
		d.Dirty = d.Editor.Buffer.Modified()
		d.headings = nil
	}
}
