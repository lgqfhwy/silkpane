# File formats and controls

Open a folder to keep documents and their media together. Drag a file into the window or use the File menu to open it directly. In the shortcuts below, use Command on macOS and Control on Windows or Linux.

## Markdown

Existing files open in reading view. Select and copy text or follow links without entering edit mode. Hover over the title bar and click the pencil to edit. Use the book to return to reading. New blank documents start in edit mode. Each tab keeps its own view until closed.

Use Cmd/Ctrl + / while editing to switch between live preview and source. Move into a code block to see its fences. Click a language label to edit the opening fence. **Copy** copies the code without the fences. An unfinished block stays visible. Inline code, emphasis and links reveal their markers near the cursor.

Put a local image or video on its own line, for example:

```md
![Mountain lake](Images/Moraine.jpg)

![Island flyover](Films/Bled.mp4)
```

Paths are relative to the document and must stay inside the workspace, or the document directory if no workspace is open. Remote images show their alternative text. Click an image to open a separate tab. The Markdown thumbnail cache has a 64 MiB budget.

## Text and code

Plain text, log files, JSON, HTML, source and configuration files use the Code editor. A new tab starts as Untitled.txt. The file name and script header help identify the language. JSONL and NDJSON use JSON highlighting. Use Cmd/Ctrl + K and **Change Language Mode…** to override the choice. **Auto Detect** restores automatic selection.

At 10 MiB, Code switches to a read-only index with search and line navigation. This threshold does not apply to a spreadsheet just because its source is CSV.

## Office documents

- **Word** — Edit paragraphs and table cells. Select text to change its formatting. Check the result after reopening, especially for imported layouts and fonts.
- **Excel** — Open XLSX, XLSM, CSV or TSV. Use XLSX for multiple sheets and formatting. Formulas cover a subset of spreadsheet operations. Macros do not run. Check supported behavior with the [spreadsheet fixtures](../testdata/excel).
- **PowerPoint** — Double-click text in a shape or table. Use Insert → + Text to add a box. Select a range to style it with Cmd/Ctrl + B, I or U. Enter creates a paragraph and Shift + Enter inserts a line break. Save without leaving the editor with Cmd/Ctrl + S. Click outside, choose Done or press Cmd/Ctrl + Enter to finish. Esc discards unsaved changes from the current edit.

The editors handle a subset of Office features. Keep an original copy and check any document that depends on exact pagination, charts, formulas or custom fonts in its original application.

## Images and video

Double-click an image to switch between fitting the window and actual pixels. Use Cmd/Ctrl + 9 to fit or Cmd/Ctrl + 0 for actual pixels. Scroll or pinch to zoom and drag to pan. Arrow keys follow the sidebar order. Right-click to toggle the transparency grid. The title menu switches an SVG between source and preview, including unsaved edits.

Bitmap limits are 32 MiB, 25 million pixels and 8,192 pixels per side. SVG preview accepts up to 1 MiB. Use PNG, JPEG, BMP, static WebP, the first frame of a GIF or basic SVG.

Use Space to pause, the arrow keys to seek five seconds, and F or a double-click for full screen. Esc exits full screen. Move the pointer for volume, position and playback speed (0.5× to 2×). Switching tabs pauses playback. For a presentation, click the play button on a poster to open a preview tab and use Back or Esc to return. Each embedded clip is limited to 64 MiB after decompression.

Try H.264 video with AAC audio in MP4. Decoders come from AVFoundation, Media Foundation or GStreamer. If playback fails, use the default player option. The .ts and .mts extensions are reserved for TypeScript.

## PDF

The macOS release uses PDFKit. Linux loads Poppler GLib, Cairo and GObject. Windows does not yet have a PDF viewer. Exporting a PDF and viewing one use separate code paths. The [PDF fixtures](../testdata/pdf) exercise page edges, zoom, rotation and fitting.
