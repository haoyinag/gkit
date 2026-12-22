# AGENTS.md — Repository Guardrails for AI Coding Agents & Contributors

This document is the long-term architectural contract for `gkit` (`https://github.com/haoyinag/gkit`). Any AI agent or contributor working on this repository across any machine MUST follow these rules.

## 1. Product Identity & Hard Boundaries
- **Pure Go, zero third-party dependencies**: Standard library only (`go.mod` must remain free of external `require` modules).
- **Wrap system `git` cleanly**: Reuse the user's existing `git` binary, config, credential helpers, and SSH setup. Never collect telemetry or store credentials.
- **Zero-collision naming by default**: Primary binary is `gkit`; built-in 2-letter shorthand `gk` and camelCase wrappers (`gXxxx`) are enabled by default (`--no-camel` disables camelCase); 1-letter `g` is strictly opt-in via `--with-g`.
- **Sanitized examples everywhere**: All docs, tests, comments, and fixtures MUST use fictional identities/domains only (e.g., `alex`, `maya`, `alex@example.com`, `feature/alex/demo-v1`). Never include real personal/company data or private paths.

## 2. Single Source of Truth & Architecture
- **Command registry (`internal/registry/registry.go`)**: Every subcommand, category, camelCase alias, English/Chinese summary, and argument routing note MUST be declared once in `registry.go`. `help`, `gkit list`, `gkit menu`, `PrintUsage`, `gkit complete`, and all Shell `init` scripts derive from it.
- **OS isolation**: Platform-specific code MUST use Go build tags / filename suffixes (`*_windows.go` vs `*_other.go`). Changes touching UI, clipboard, locale, or shell setup MUST preserve cross-compilation for `windows/amd64`, `darwin/arm64`, and `linux/amd64`.

## 3. Hard-Won Invariants (Do Not Regress)
- **Clean `stdout` / `stderr` contract**: Machine-readable commands (`gkit current`, `gkit base`, `gkit path`) write strictly to `stdout`; progress, prompts, warnings, and errors go to `stderr`. Never emit ANSI escapes when `NO_COLOR` is set, `TERM=dumb`, or output is redirected.
- **Zero-lag completion hot path**: Never launch `fzf`, switch to alternate screen buffers (`\x1b[?1049h`), send terminal DSR queries (`\e[5n`), or enable mouse tracking inside shell completion hooks.
- **Bash inline menu safety**: Keep `unalias <name> 2>/dev/null || true` before Bash/Zsh wrapper function definitions; keep `$COLUMNS`-based width truncation (accounting for 2-column CJK width) in `_gkit_number_menu` so arrow-key redraws never wrap or stack lines.
- **Static cached shell startup**: `gkit setup` writes static cached scripts (`gkit-init.ps1` / `~/.config/gkit/init.<shell>`) so new terminals never spawn `gkit` on startup. On Windows, PowerShell profile writes must delegate to host `powershell` to avoid enterprise DLP encryption of unsigned-exe writes.
- **macOS compatibility**: Preserve Zsh `compinit` guard, Bash 3.2 compatibility (no `${var,,}`, guard `complete -I` with `BASH_VERSINFO >= 5`), APFS case-insensitive ref checks (`runtime.GOOS == "windows" || runtime.GOOS == "darwin"`), and UTF-8 `pbcopy`.
- **Stdin safety in composite commands**: Non-interactive Git steps preceding a `Confirm()` prompt MUST use `RunStepNoInput` / `RunStreamingNoInput` so piped stdin is not drained.

## 4. Verification & Release Commands
Before committing or releasing:
```powershell
go vet ./...
go test -v -count=1 ./...
go build ./cmd/gkit
$env:GOOS="darwin"; $env:GOARCH="arm64"; go build ./cmd/gkit
$env:GOOS="linux";  $env:GOARCH="amd64"; go build ./cmd/gkit
```
- Never run `git tag -f` to overwrite published releases; release via annotated/standard semver tags (`vX.Y.Z`) triggering `.github/workflows/release.yml` (GoReleaser).
