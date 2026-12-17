# Release notes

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
