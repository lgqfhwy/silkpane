# Measuring size and responsiveness

## Release budget

Every target has two independent limits. The executable and its downloadable archive must each be **less than 20,000,000 bytes**. The six targets are macOS, Windows and Linux, each on amd64 and arm64. The file names use x64 for amd64. The limit excludes the source checkout, sample files and operating system libraries.

Use Go 1.27.5 for the release build. Run `make cross` to check executables and, on macOS, `make package` to sign the app bundles and generate archives and a size table. Use byte counts for decisions. A rounded display of 20.0 MB can be below or above the limit.

The [Makefile](../Makefile) strips symbols and paths, disables CGO and excludes MyGo's inspector and web view. It sets compiler, linker and runtime options per target. Intel macOS and x64 Windows have the least room for growth. Recheck all targets when updating Go, build tags or dependencies. Compiler debug flags and experiments may change between versions.

## Local measurements

- Run `make test` for correctness, then `make bench` to collect benchmark timings and allocations. Keep the same machine, toolchain, input and build flags when comparing revisions.
- Record the commit, CPU, OS, screen scale, file dimensions and whether the filesystem cache was warm. Compare repeated runs. A benchmark of an isolated layout pass cannot establish a window's frame rate.
- For interactive work, measure launch to first visible content separately from decoding, indexing and scrolling. Exercise large files while switching tabs and closing the window.
- For release size changes, inspect the uncompressed binary before investigating compression. Compare module lists with `go version -m FILE`. For symbol analysis, make a separate unstripped diagnostic build.

## Regression risks

The text index trades editing for bounded display work on large files. Spreadsheet recalculation depends on the affected dependency graph. Media memory depends on decoded pixels and decompressed bytes. Test each with representative inputs. Cross-compiling verifies that a target builds. Native testing is still needed for font metrics, file dialogs, GPU output, video codecs and PDF backends.
