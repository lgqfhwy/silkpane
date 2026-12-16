# File regression tests

After every development task, run `make test` locally from the repository root. It runs the full suite without reusing cached test results. For a quick check of these files alone, run

```sh
GOTOOLCHAIN=auto CGO_ENABLED=0 go test -count=1 -v ./internal/ui/shell -run '^TestFileRegressions$'
```

Each file has a case in [TestFileRegressions](../internal/ui/shell/file_regression_test.go). The suite checks the selected viewer and the expected content or behavior. It saves editable files to a temporary directory, reopens them and repeats the checks. A missing file or a file without a case fails the suite.

On a Mac with a window server, also run the offscreen PDFKit window test with the native release tags.

```sh
CGO_ENABLED=0 go test -count=1 -tags mygo_noinspector,mygo_nowebview,silkpane_native_pdf,silkpane_pdfkit_test ./internal/ui/shell -run '^TestPDFKitWindow$'
```

## Adding a reported bug

1. Reduce the issue to a small synthetic example. If you need a sanitized copy, remove private content, metadata, embedded files and external links. Never commit the original user file.
2. Add it to the matching folder, or create one for a new format. Use a descriptive name such as `excel/quoted.csv`. Keep earlier examples, even for the same extension.
3. Add its relative path, expected document kind and a focused assertion to the case table. For example, the CSV case verifies that a quoted newline stays inside one cell. Add a separate UI or engine test if reproducing the bug requires more steps.
4. Reproduce the failure before the fix, then run `make test` after the fix. Include the sample, test and fix in the same pull request.

## Coverage

- Word, Excel and PowerPoint examples exercise adaptive formatting controls, table cells, formulas, delimited text and slide order. The XLSM file contains no VBA.
- Markdown checks the outline and live preview, including moving into and out of fenced code, literal code in quotes, nested formatting and reference links. Code covers language selection and UTF-16 text.
- Images exercise the preview decoder for PNG, JPEG, GIF, BMP, WebP and SVG.
- PDF checks page count, rotation, width fitting, edge alignment and zoom changes. The teal border on the full-width pages should touch both sides of the viewport. The orange band in top-edge.pdf should touch the first row when opened. In bottom-edge.pdf it should touch the last row when scrolled to the end. Both fixtures have blue just inside the orange band and space between pages. Windows lacks a PDF backend and Linux needs Poppler.
- Video checks that an MP4 opens as a lazy, read-only preview. Native codec playback requires a separate playback check.

The committed samples are synthetic. The minimal format.docx and fit-width.pdf fixtures were assembled directly from OOXML and PDF objects. The other Office files were created with python-docx, XlsxWriter and python-pptx, the PDF with ReportLab, and the bitmap and video patterns with FFmpeg. Running the suite does not require those tools.
