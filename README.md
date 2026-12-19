# Silkpane

**A text editor under 20 MB for the rest of your folder.**

Write Markdown and code. Check a spreadsheet, zoom in on a photo, or play a video from a PowerPoint slide without leaving the window.

Built in pure Go (`CGO_ENABLED=0`) with [MyGo](https://github.com/egoist/mygo) — no Electron, no WebView. One ~14–15 MB native executable (~6 MB download) for macOS, Windows and Linux.

[Download a release](https://github.com/lgqfhwy/silkpane/releases) · [Try the sample files](#try-the-sample-files) · [Build from source](#build-from-source) · [简体中文](README.zh-CN.md)

[![Silkpane opening Markdown, Word, Excel, PDF, Python, JSON, JPEG, PowerPoint and MP4 files from one folder on macOS](docs/media/silkpane-demo.gif)](docs/media/silkpane-demo.mp4?raw=true)

**One folder, nine file types.** [Watch the 25-second demo on macOS (1080p MP4)](docs/media/silkpane-demo.mp4?raw=true) · [Media credits](docs/media/credits.md)

## Try the sample files

The sample workspace lives in [`test_file/`](test_file/) inside this repository (not bundled in the release downloads).

- Open [Showcase.pptx](test_file/Showcase.pptx), jump to slide 10 and click the play button over Lake Bled. Press Esc to return to the slide. The clip is embedded, so it works offline right away.
- Open [Studio.xlsx](test_file/Studio.xlsx). On the **Cut** sheet, change E5 from 4 to 3 — the sequence gains a second. Undo the edit to restore the original cut.
- To view the full-resolution photographs and clips referenced in [Silkpane.md](test_file/Silkpane.md), run `python3 scripts/fetch-showcase-media.py` from the repository root (see [Daylight credits](test_file/Credits.md)).

## Manage files

Right-click a folder or the space below the tree and choose **New File…**. Type a full name such as `main.py`, `LICENSE`, `report.docx`, `budget.xlsx` or `slides.pptx`. Press Enter to create it or Esc to cancel. **Find in Folder…** filters file names within that folder.

Right-click a file to open it in a new tab or another app, duplicate it, or copy its path relative to the workspace. Cut and paste moves files within the workspace on the same volume. With the file tree focused, press **⌘Z** on macOS or **Ctrl+Z** elsewhere to undo the last rename or move. Deletion uses the system trash.

## What you can open

| Files | What you can do |
| --- | --- |
| Markdown | Read, follow an outline, edit with live preview, switch to source and play local media. Existing files open in reading view — hover over the title bar and click the pencil to edit, or the book to return. |
| Text, code, logs, JSON and HTML | Highlight syntax, find and replace, jump to a line and change language mode. Files of 10 MiB or more open read-only. |
| Word (.docx) | Edit text and tables, format selections and export to PDF. |
| Excel (.xlsx, .xlsm), CSV and TSV | Edit cells, work across sheets and recalculate supported formulas. Silkpane does not run macros. |
| PowerPoint (.pptx) | Edit text and shapes, present slides and preview embedded video. |
| PDF | Read and zoom on macOS and Linux. Windows PDF viewing is unavailable in this preview. |
| PNG, JPEG, BMP, static WebP, GIF and SVG | Zoom, pan and browse nearby images. GIF shows the first frame. Basic SVG includes source editing. |
| Local video | Play, seek, change speed and enter full screen. Codec support depends on your system. |

Office support is partial. Use a copy when trying a complex document, especially one with macros, charts or custom formatting. See the [format guide](docs/01-research-report.md) for controls and limits.

## Install the preview

Choose **arm64** for Apple silicon or a 64-bit Arm device. Choose **x64** for a 64-bit Intel or AMD processor. Each release executable and each download is under 20,000,000 bytes. System libraries and sample documents are separate.

| System | Package | Requirements |
| --- | --- | --- |
| macOS | Extract the ZIP and move Silkpane.app to Applications. | PDFKit and AVFoundation. See [first launch](#first-launch-on-macos) for Gatekeeper warnings. |
| Windows | Extract the ZIP and run Silkpane.exe. | Media Foundation for video. The executable is unsigned and Windows may display a warning. |
| Linux | Extract the tar.gz and run `./silkpane` from the extracted directory. | A graphical desktop, Poppler GLib and Cairo for PDFs, GStreamer 1.x and codecs for video. |

Check your download against **SHA256SUMS** on the release page. Use `shasum -a 256 FILE` on macOS, `sha256sum FILE` on Linux or `Get-FileHash FILE` in PowerShell.

### First launch on macOS

Starting with v0.1.1, Silkpane uses an ad hoc signature to check the integrity of the app bundle. It does not verify the publisher. This preview has no Developer ID signature or Apple notarization.

1. Download the matching ZIP from [Silkpane Releases](https://github.com/lgqfhwy/silkpane/releases). Verify the checksum, unzip it and drag **Silkpane.app** to **Applications**.
2. Double-click **Silkpane**. If macOS cannot verify the developer, dismiss the alert.
3. Only if you trust the source and the checksum matches, open **System Settings → Privacy & Security**. Find Silkpane, click **Open Anyway** if available and confirm **Open**. This exception applies to this app only.

If the checksum differs or macOS reports damage or malware, stop and do not open the app. See [Apple’s guide to opening apps safely](https://support.apple.com/en-us/102445).

## Build from source

Use Go 1.27.5 (`toolchain` is pinned in [go.mod](go.mod)) and Make on macOS or Linux for compact release builds:

```sh
make build
./silkpane README.md
```

For a quick local build without release size flags, `go build ./cmd/silkpane` also works. Run `make test` locally after changes. See the [regression guide](testdata/README.md), [architecture](docs/02-architecture-and-design.md), [performance notes](docs/03-performance-roadmap-and-risks.md) and [release guide](docs/releases.md).

## Feedback and bug reports

Found a file that renders or saves unexpectedly? [Open an issue](https://github.com/lgqfhwy/silkpane/issues) with your OS, architecture and a small synthetic or sanitized sample. **Never attach original private documents** — see the [regression fixture guide](testdata/README.md) for how samples are reduced and tested.

## License and credits

Silkpane code is available under the [MIT License](LICENSE). The desktop UI uses [MyGo](https://github.com/egoist/mygo). See [third-party components](docs/04-opensource-components.md) for dependency notices.

The example photographs and films, including copies embedded in documents, retain their own licenses. [Daylight credits](test_file/Credits.md) lists the creators, sources, licenses and edits.
