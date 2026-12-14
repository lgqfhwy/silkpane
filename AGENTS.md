# Silkpane

## GitHub workflow

- Make changes on a separate branch and open a GitHub pull request targeting `main`.
- Merge changes into `main` through the pull request. Never push directly to `main`.

## Local testing

- After the final edit of every development task, run `make test` locally from the repository root without waiting for the user to ask. This includes the full file regression suite. Keep these tests local and do not add a GitHub Actions workflow for them.
- Wait for the result. If a test fails, fix the problem and rerun the full suite. Only open or merge the pull request and report completion once the suite passes. If a blocker prevents verification, explain it to the user.

## File regressions

- For each reported file-format bug, add a small synthetic or sanitized reproducer under `testdata/` and a check for the reported behavior in `TestFileRegressions`. Confirm the check fails before the fix and passes afterward. Keep existing cases.
- Never commit original user files or private metadata. See [the fixture guide](testdata/README.md).
