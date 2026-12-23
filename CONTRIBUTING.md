# Contributing to gkit

Thank you for your interest in contributing to **gkit**! Please review our [Code of Conduct](CODE_OF_CONDUCT.md) and [AGENTS.md](AGENTS.md) before getting started.

## Development Setup

- Go 1.22+
- System `git` available in `PATH`
- Zero third-party Go dependencies (standard library only — `go.mod` must remain free of external `require` modules)

```bash
git clone https://github.com/haoyinag/gkit.git
cd gkit
go vet ./...
go test -v -count=1 ./...
```

## Workflow & Commit Conventions

1. **Fork & Branch**: Fork the repository and create a feature or fix branch from `master` (e.g. `feat/branch-rename` or `fix/zsh-completion`).
2. **Conventional Commits**: Use clear, conventional commit prefixes so GoReleaser generates clean release notes:
   - `feat:` — new command or user-facing feature
   - `fix:` — bug fix
   - `docs:` — documentation or README updates
   - `test:` — test additions or fixes
   - `refactor:` / `chore:` — internal cleanup, CI, or tooling
3. **Keep PRs Focused**: One logical change per Pull Request. Fill out `.github/pull_request_template.md` when opening a PR.

## Architecture Guidelines

- **Single source of truth**: Every command is declared once in `internal/registry/registry.go`. Help output, `gkit list`, `gkit menu`, shell compatibility wrappers (`gXxxx`), and completion candidates all derive from this registry.
- **OS isolation**: Put OS-specific code behind Go build tags / filename suffixes (`*_windows.go` vs `*_other.go`) and keep cross-compilation passing for `windows/amd64`, `darwin/arm64`, and `linux/amd64`.
- **Clean `stdout` / `stderr` separation**: Machine-readable output (such as `gkit current`, `gkit base`, `gkit path`) must write exclusively to `stdout`. Progress, warnings, confirmations, and errors belong on `stderr`.
- **Respect `NO_COLOR` and non-TTY**: Never emit ANSI escape codes when `NO_COLOR` is set, `TERM=dumb`, or the output stream is redirected.
- **Fast completion**: Never invoke external TUI tools (such as `fzf`), alternate screen buffers, or terminal DSR queries inside shell completion hooks.
- **Sanitized examples**: Use fictional names, emails, branches, and remote URLs (e.g., `alex`, `maya`, `alex@example.com`, `feature/alex/demo-v1`) in all documentation and tests.

## Pull Request Checklist

1. Add or update integration tests in `internal/cli/cli_test.go` using temporary local Git repositories.
2. Run verification & cross-compilation:
   ```powershell
   go vet ./...
   go test -v -count=1 ./...
   go build ./cmd/gkit
   $env:GOOS="darwin"; $env:GOARCH="arm64"; go build ./cmd/gkit
   $env:GOOS="linux";  $env:GOARCH="amd64"; go build ./cmd/gkit
   ```
3. Update both [README.md](README.md) and [README.zh-CN.md](README.zh-CN.md) (and localized strings in `internal/registry/registry.go`) if command behavior, flags, or shell integration changed.

For maintainer release steps, see [docs/RELEASING.md](docs/RELEASING.md).
