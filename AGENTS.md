# Silkpane

## GitHub workflow

- Make changes on a separate branch and open a GitHub pull request targeting `main`.
- Merge changes into `main` through the pull request. Never push directly to `main`.

## File regressions

- Run `make test` for every change. Fix failures before merging.
- For each reported file-format bug, add a small synthetic or sanitized reproducer under `testdata/` and a check for the reported behavior in `TestFileRegressions`. Confirm the check fails before the fix and passes afterward. Keep existing cases.
- Never commit original user files or private metadata. See [the fixture guide](testdata/README.md).
