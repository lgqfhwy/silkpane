# Silkpane

**A text editor under 20 MB for the rest of your folder.**

Write Markdown and code. Check a spreadsheet, zoom in on a photo, or play a video from a PowerPoint slide without leaving the window.

[Download a release](https://github.com/lgqfhwy/silkpane/releases) · [Try the sample files](test_file/Credits.md) · [Build from source](#build-from-source) · [简体中文](README.zh-CN.md)

[![Silkpane opening Markdown, Word, Excel, PDF, Python, JSON, JPEG, PowerPoint and MP4 files from one folder on macOS](docs/media/silkpane-demo.gif)](docs/media/silkpane-demo.mp4?raw=true)

**One folder, nine file types.** [Watch the 25-second demo on macOS (1080p MP4)](docs/media/silkpane-demo.mp4?raw=true) · [Media credits](docs/media/credits.md)

## Try the sample files

Open [Showcase.pptx](test_file/Showcase.pptx), jump to slide 10 and click the play button over Lake Bled. Press Esc to return to the slide. The clip is embedded, so you can try this offline.

For another example, open [Studio.xlsx](test_file/Studio.xlsx). On the **Cut** sheet, change E5 from 4 to 3. The sequence gains a second. Undo the edit to restore the original cut.

## What you can open

| Files | What you can do |
| --- | --- |
| Markdown | Read, edit with live preview, switch to source, follow an outline and play local media. |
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

Use Go 1.27.5 and Make on macOS or Linux. Release builds use Go compiler options specific to that toolchain.

```sh
make build
./silkpane README.md
```

Run `make test` locally after changes. See the [regression guide](testdata/README.md), [architecture](docs/02-architecture-and-design.md), [performance notes](docs/03-performance-roadmap-and-risks.md) and [release guide](docs/releases.md).

## License and credits

Silkpane code is available under the [MIT License](LICENSE). The desktop UI uses [MyGo](https://github.com/egoist/mygo). See [third-party components](docs/04-opensource-components.md) for dependency notices.

The example photographs and films, including copies embedded in documents, retain their own licenses. [Daylight credits](test_file/Credits.md) lists the creators, sources, licenses and edits.
