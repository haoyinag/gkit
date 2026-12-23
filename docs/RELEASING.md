# Release Guide / 发版指南

This document describes the standard release checklist for `gkit` maintainers.

## Versioning

`gkit` follows [Semantic Versioning](https://semver.org/):
- `vX.Y.Z` for stable releases
- Never force-overwrite (`git tag -f`) an already published tag.

## Pre-Release Checklist

1. **Update `CHANGELOG.md`**:
   - Move/document all changes under the new version heading (`## [X.Y.Z] - YYYY-MM-DD`).
   - Verify both `README.md` and `README.zh-CN.md` reflect any new commands, flags, or installation changes.
2. **Run Full Verification Suite**:
   ```powershell
   go vet ./...
   go test -v -count=1 ./...
   go build ./cmd/gkit
   $env:GOOS="darwin"; $env:GOARCH="arm64"; go build ./cmd/gkit
   $env:GOOS="linux";  $env:GOARCH="amd64"; go build ./cmd/gkit
   ```
3. **Commit Release Prep**:
   - Commit `CHANGELOG.md` and any doc updates on `master` and push to `origin`.
   - Wait for `.github/workflows/ci.yml` to pass on all three OS runners (`ubuntu-latest`, `macos-latest`, `windows-latest`).

## Publishing a Release

1. Create and push an annotated tag:
   ```bash
   git tag -a vX.Y.Z -m "Release vX.Y.Z"
   git push origin vX.Y.Z
   ```
2. `.github/workflows/release.yml` runs GoReleaser automatically and publishes archives + `checksums.txt` to [GitHub Releases](https://github.com/haoyinag/gkit/releases).
3. **Post-Release Package Manifests**:
   - Update `packaging/scoop/gkit.json` with the new `version`, archive URLs, and SHA256 hashes from the published `checksums.txt`.
   - Verify the GitHub Pages site ([https://haoyinag.github.io/gkit/](https://haoyinag.github.io/gkit/)) if `docs/` was updated.
