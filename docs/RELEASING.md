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
   - **Scoop**: Update `packaging/scoop/gkit.json` with the new `version`, Windows archive URLs, and SHA256 hashes from `checksums.txt`.
   - **Homebrew Formula**: Update `packaging/homebrew/gkit.rb` (macOS + Linux `arm64`/`amd64` URLs and SHA256 hashes), then copy it to `Formula/gkit.rb` in the external `haoyinag/homebrew-tap` repository so users can run `brew install haoyinag/tap/gkit`.
   - **Winget**: Copy/update `packaging/winget/manifests/h/haoyinag/gkit/<version>/` (version, locale, installer YAML + uppercase SHA256 hashes), validate with `winget validate --manifest packaging/winget/manifests/h/haoyinag/gkit/<version>`, and submit a PR to `microsoft/winget-pkgs` for `winget install haoyinag.gkit`.
   - Verify the GitHub Pages site ([https://haoyinag.github.io/gkit/](https://haoyinag.github.io/gkit/)) if `docs/` was updated.
