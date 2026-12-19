# Release notes

## 0.1.4

Manage files from the Files sidebar. Right-click a file, a folder or the space below the tree to see actions for that location.

- Enter a name and extension directly in the tree to create text files, code, spreadsheets, presentations and Word documents. Press Escape to cancel.
- Open files in another tab or application, copy absolute or workspace-relative paths, filter file names within a folder, and collapse the tree.
- Cut, copy, paste, duplicate and rename files. Moves preserve open tabs and edits. Deletion asks for confirmation and uses the system trash. Save or close modified documents before deleting their folder.

macOS builds are ad hoc signed and unnotarized. Windows and Linux builds are unsigned. Verify downloads against SHA256SUMS.

## 0.1.3

This preview fixes folder switching. Opening a different folder closes unmodified tabs outside that folder, clearing them from the tab bar and the Open Documents list. Tabs inside the new folder stay open.

- Unsaved edits stay open, including drafts and pending spreadsheet cell edits. Selecting a file in the new folder leaves those outside edits unsaved until you choose to save them.
- Selecting files and a folder together keeps the selected files open. Refreshing or reopening the current folder preserves your tabs.

### Downloads and limitations

Choose arm64 for Apple silicon or other 64-bit Arm systems and x64 for 64-bit Intel or AMD systems. Verify the archive against **SHA256SUMS** before extracting it.

macOS apps are ad hoc signed and have no Apple notarization. See the [macOS installation guide](https://github.com/lgqfhwy/silkpane#first-launch-on-macos). Windows and Linux builds are unsigned. PDF viewing is unavailable on Windows and requires Poppler GLib and Cairo on Linux. Video playback depends on system codecs.

## 0.1.2

Public preview of Silkpane for macOS, Windows and Linux on x64 and arm64 — a pure-Go desktop text editor under 20 MB with no Electron or WebView.

### What's new in 0.1.2

- Added a custom Silkpane app icon for macOS app bundles (`Silkpane.icns`) and native Windows/Linux windows.
- Pinned the Go toolchain (`go1.27.5`) in `go.mod` for reproducible source builds and refreshed the English and Chinese READMEs.

### Preview capabilities & limits

- Read Markdown, edit with live preview, follow an outline and browse source files in the same folder.
- Work with DOCX, XLSX, XLSM (no macros), CSV, TSV and PPTX files. Try complex Office files on copies.
- View PDFs on macOS and Linux (Linux requires Poppler GLib and Cairo; Windows PDF viewing is unavailable in this preview).
- Browse PNG, JPEG, BMP, static WebP, GIF (first frame) and basic SVG images, play local video and preview clips embedded in presentations.

### Signing & verification

macOS bundles for both Apple silicon (`arm64`) and Intel (`x64`) carry an ad hoc signature verified after ZIP extraction. It checks integrity but does not identify the developer or provide Apple notarization; Gatekeeper may block the first launch — see the [macOS installation guide](https://github.com/lgqfhwy/silkpane#first-launch-on-macos) before opening. Windows executables remain unsigned. Video playback depends on system codecs (AVFoundation, Media Foundation or GStreamer 1.x).

Verify your archive against **SHA256SUMS** before extracting it.

## 0.1.1

This preview fixes macOS bundle signatures for both Apple silicon (arm64) and Intel (x64). The packaging process now signs each complete app and verifies it after extracting the final ZIP.

The ad hoc signature checks integrity. It does not identify the developer or provide Apple notarization. Gatekeeper may still block the first launch. See the [macOS installation guide](https://github.com/lgqfhwy/silkpane#first-launch-on-macos) before opening.

Verify your archive against SHA256SUMS. Windows builds remain unsigned. Linux PDF viewing requires Poppler GLib and Cairo, and video playback requires system codecs.

## 0.1.0

First preview of Silkpane for macOS, Windows and Linux on x64 and Arm64.

- Read Markdown, edit with live preview and browse source files in the same folder.
- Work with DOCX, XLSX, CSV and PPTX files. Try complex Office files on copies.
- Browse images, play local video and open clips embedded in presentations.
- View PDFs on macOS and Linux. Linux requires Poppler GLib and Cairo. Windows PDF viewing is unavailable.

These are preview builds. Cross-compilation alone does not verify native operation.
The macOS app has no Developer ID signature or notarization. The Windows executable is unsigned.
Your operating system may block launch. Video depends on installed codecs.
On Linux, install GStreamer 1.x with suitable plugins for playback.

Choose arm64 for Apple silicon or 64-bit Arm, or x64 for Intel and AMD.
Verify the downloaded archive against SHA256SUMS before extracting it.
