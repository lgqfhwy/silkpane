# Preparing a preview release

Release packages come from the commit that changes [VERSION](../VERSION) on main. Normal feature merges leave it alone. The [packaging workflow](../.github/workflows/release.yml) also supports a manual run on main to recover from a failed build. It never publishes a release or runs the regression suite.

## Before merging

1. Start a separate branch from the latest main. Set VERSION to a new numeric version such as `0.1.2`. Add a matching first section to [CHANGELOG.md](../CHANGELOG.md) with an English summary, requirements and known limitations.
2. Use Go 1.27.5, Make and Python 3.9 or later on macOS. Linux supports `make cross` for raw executables. Creating release packages requires the macOS tools `codesign`, `ditto`, `iconutil` and `sips`. Run `go mod download` and `make package`. Check the size table and inspect the six archives under `dist/v<VERSION>/`. The same Makefile options apply on the runner. The version directory also contains SHA256SUMS and the draft text in notes.md.
3. Run `make test` locally after the final edit. Resolve failures before opening the release PR against main. Merge only through that PR.

## After merging

- The packaging job builds x64 and arm64 for each platform. Both the executable and its archive must be strictly below 20,000,000 bytes. Each archive includes the MIT license and dependency notices. The macOS ZIP contains an ad hoc signed .app bundle, the Windows ZIP a portable .exe, and the Linux tarball an executable named silkpane.
- The macOS runner signs both complete app bundles without a certificate. It extracts each ZIP, verifies the signature with `codesign --verify --strict --all-architectures` and measures the signed executable before generating the checksums.
- A separate job verifies SHA-256 checksums and creates a **draft prerelease** targeting the exact workflow commit. Only this job can write releases. An existing release or tag blocks reuse. If an upload is interrupted, inspect the draft and its target before taking any further action.
- Download the assets from the draft. Verify all six checksums and compare the executable sizes with the notes. Smoke-test fresh extractions on each supported system, including opening and saving a copy, playback, and platform-specific PDF behavior. Document any unverified platforms.
- The preview does not use Developer ID signing, notarization or Windows Authenticode. Review distribution requirements before a wider rollout. Recheck sizes and regenerate checksums after any signing step.
- Publishing and changing repository visibility are separate, manual decisions. Confirm the source revision, release notes, licenses, credits and public history before either step. A prerelease should be linked directly or through the releases list.
