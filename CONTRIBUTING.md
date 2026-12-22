# Contributing to gkit

Thank you for your interest in contributing to **gkit**!

## Development Setup

- Go 1.22+
- System `git` available in `PATH`
- Zero third-party Go dependencies (standard library only)

```bash
git clone https://github.com/haoyinag/gkit.git
cd gkit
go test -v ./...
go vet ./...
```

## Architecture Guidelines

- **Single source of truth**: Every command is declared once in `internal/registry/registry.go`. Help output, `gkit list`, shell compatibility wrappers (`gXxxx`), and completion candidates all derive from this registry.
- **Clean stdout / stderr separation**: Machine-readable output (such as `gkit base`) must write exclusively to `stdout`. Progress, warnings, confirmations, and errors belong on `stderr`.
- **Respect `NO_COLOR` and non-TTY**: Never emit ANSI escape codes when `NO_COLOR` is set, `TERM=dumb`, or the output stream is redirected.
- **Fast completion**: Never invoke external TUI tools (such as `fzf`), alternate screen buffers, or terminal DSR queries inside shell completion hooks.
- **Sanitized examples**: Use fictional names, emails, branches, and remote URLs (e.g., `alex`, `maya`, `alex@example.com`, `feature/alex/demo-v1`) in all documentation and tests.

## Pull Request Checklist

1. Add or update integration tests in `internal/cli/cli_test.go` using temporary local Git repositories.
2. Run `go test ./...` and `go vet ./...`.
3. Update `README.md` if command behavior, flags, or shell integration changed.
