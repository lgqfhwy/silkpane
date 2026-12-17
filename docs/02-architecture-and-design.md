# How Silkpane opens a file

[main.go](../cmd/silkpane/main.go) creates the MyGo window, sets up menus and forwards file-open events to the [shell](../internal/ui/shell). The window shares a sidebar and title bar across tabs. Document-specific controls appear in context.

## From path to tab

1. [doc.go](../internal/ui/shell/doc.go) classifies paths by extension. The shell checks common bitmap headers when a file might otherwise open as text. Unsupported binary image extensions are kept out of editable text buffers.
2. A tab holds the path, title, document kind, edit state and the model for that format. The shell uses the kind to select rendering, save and export actions.
3. A new document starts blank. Existing Markdown starts in reading view. The live editor and source view share the buffer, so changing views preserves undo history.
4. Closing a tab releases its resources, including large-file mappings and video players. An export that needs a mapping beyond the tab lifetime opens its own.

## Engines and boundaries

| Source | Responsibility |
| --- | --- |
| [Markdown](../internal/engine/markdown) and [live preview](../internal/ui/shell/markdown_live.go) | Headings, conversion, source ranges and cursor-sensitive rendering. |
| [Text](../internal/engine/textdoc) and [highlighting](../internal/core/highlight) | Encoding, language selection, code outline, indexed line access and search. |
| [Word](../internal/engine/word) | Paragraphs, runs, tables, images and document parts. |
| [Excel](../internal/engine/excel) | Cell storage, references, formula dependencies, styles and sheet structure. |
| [PowerPoint](../internal/engine/ppt) | Slide geometry, text ranges, edit operations and XML updates. |
| [PDF viewer](../internal/engine/pdfview) and [PDFKit host](../internal/ui/shell/pdf_host_darwin.go) | Platform-specific display. The macOS release selects the native host at build time. |
| [PDF export](../internal/core/export) | Write PDF output independently of the platform viewer. |

## Editing Office packages

DOCX, XLSX and PPTX are ZIP packages. [The package layer](../internal/core/ooxml/package.go) reads named parts, tracks replacements and deletions and writes the result. Each editor owns its XML interpretation. A preserved ZIP part does not guarantee that every feature inside an edited part survives a round trip.

For an import or save change, open a synthetic fixture, exercise the edit, save to a temporary path and reopen it. Check the affected property and any neighboring content that must survive. Follow the [regression guide](../testdata/README.md).

## Media lifetime

Bitmap decoding is bounded and serialized across tabs and Markdown previews. Markdown resolves local media within the workspace. A [slide video](../internal/ui/shell/slide_video.go) opens from a snapshot of the presentation package. Extraction runs off the UI thread and the player binds on the UI thread. Each deck retains at most one clip preview. No external video URL is needed.
