# Changelog

All notable changes to `gkit` will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.4.4] - 2026-12-29

### Added
- **Interactive keyboard & mouse picker for `gkit menu` (`SelectOptions`)**: Native TTY menus now support `↑`/`↓`/`Tab`/`Shift+Tab`, live substring filtering, mouse wheel scrolling, and direct mouse click selection across Windows Console (`ReadConsoleInputW`) and macOS/Linux (SGR 1006 mouse + `stty raw`), with guaranteed terminal restoration via `defer` and automatic line-mode fallback for non-TTY/piped environments.
- **`gkit base --set <branch>`**: Validates and records `branch.<current>.base` explicitly (normalizing `origin/` prefixes and rejecting invalid or self-referential branch names).

### Changed
- **Modern arrow-key Tab menus across all shells**:
  - **Git Bash / Bash 5+**: Inline completion menu now highlights the first match by default (`selected=0`), supports `Tab`/`Shift+Tab` alongside `↑`/`↓`, and removes the numbered prompt UI.
  - **Windows PowerShell 5.1 / 7 (`pwsh`)**: `PSReadLine MenuComplete` is now enabled by default in `gkit setup` / `gkit init powershell` (use `--no-menu-tab` to opt out).
  - **macOS Zsh**: Loads `zsh/complist`, enables `AUTO_MENU`, sets `menu select=1`, and binds `Shift+Tab` to `reverse-menu-complete`.
  - **CMD + Clink**: Added command descriptions, camelCase branch matchers, and `clink-select-complete` setup guidance.
- **Strict exact-source `gkit base` / `gBase`**: Removed unsafe `HEAD` reflog (`checkout: moving from ...`) fallback guessing so `gMerge` never merges an unrelated previously-checked-out branch when tracking a remote branch or branching from a commit SHA; added strict `branch.<current>.base` format validation.

### Fixed
- **`gkit log` / `gLog` outside Git repositories**: Now checks `IsWorkTree()` upfront and surfaces real `git log` `stderr` via `CaptureWithStderr` instead of exiting silently.
- **Localized `i18n.Tf` placeholder ordering**: Fixed swapped format arguments in Chinese/English messages across `inspect.go`, `custom_cmds.go`, and `custom/config.go`.
- **Landing page sync (`docs/index.html`)**: Updated version badge to `v0.4.4`.

## [0.4.3] - 2026-12-25

### Fixed
- **Cross-machine `gkit log` / `gLog` author matching**: Default `gLog` now OR-matches both `user.name` and `user.email` (deduplicated, while still honoring `GKIT_LOG_AUTHOR` and `gkit.log.author` overrides) with `--regexp-ignore-case` and `--no-pager`, preventing empty output on machines whose local `user.name` differs from historical commit display names sharing the same `user.email`.
- **Clear empty-result hint on `gLog`**: Prints a localized `stderr` guidance hint (suggesting `gLog -a` or configuring `gkit.log.author`) when 0 commits match instead of failing silently.

## [0.4.2] - 2026-12-25

### Fixed
- **Accurate `gkit base` / `gBase` branch-origin resolution**: `ResolveBase` now inspects the current branch's own reflog (`refs/heads/<current>`) for the oldest `branch: Created from <ref>` entry (stripping `origin/`/`refs/remotes/origin/`/`refs/heads/` and skipping `HEAD` or raw commit SHAs) before falling back to `HEAD` reflog, preventing unrelated previously-checked-out branches from being misreported as the base branch.
- **Safety & semantic guards across workflow commands**:
  - `gkit force` (`gForce`): Always prompts for confirmation displaying the current branch name (with a strong warning on protected branches) unless `-y`/`--yes` is passed; expanded protected branch detection to cover `dev/*`, `release/*`, and `releases/*`.
  - `gkit undo` (`gUndo`): Blocks undoing a root commit and warns/confirms before undoing an already-pushed commit or merge commit.
  - `gkit new` (`gNew`), `gkit change` (`gChange`), `gkit merge` (`gMerge`): Normalized `origin/` prefixes; `gkit new` fetches fresh `origin/<base>` when an explicit base exists on `origin`; `gkit merge` removes unrelated `--prune`, rejects unknown flags, and supports local-only branch fallback.
  - `gkit local` (`gLocal`): Validates branch ref names and records `branch.<name>.base`.
  - `gkit clean` (`gClean`): Rejects unknown flags and displays which target branch `[merged]` is evaluated against.
  - `gkit save` (`gSave`) & `gkit graph` (`gGraph`): Reject unknown flags / non-positive counts instead of silently misinterpreting them.
- **Resilient macOS/Linux installer (`scripts/install.sh`)**: Added `curl --retry 3 --retry-delay 2` for transient 5xx/503 responses and explicit failing-URL diagnostics.
- **Landing page sync (`docs/index.html`)**: Updated displayed version badge and command summary table to `v0.4.2`.

### Changed
- **Flexible `gkit log` / `gLog` author modes**: Defaults to the current Git user (`GKIT_LOG_AUTHOR` > `gkit.log.author` > `user.name` > `user.email`) with a clear `stderr` filter hint; supports `-a`/`--all`/`all` for all authors and `<member> [count]` for a specific member.

## [0.4.1] - 2026-12-23

### Fixed
- **Windows DLP-safe `.ps1` cache reading**: Delegated reading PowerShell cache metadata (`gkit-init.ps1`) in `ReadCacheMeta` to the host `powershell`/`pwsh` process (matching the host-delegated write path), preventing enterprise DLP transparent encryption from causing `gkit setup --refresh` to drop `gXxxx`/`--with-g`/`--menu-tab` options or `gkit doctor` to misreport `stale`.
- **Safe fallback for unreadable cache headers**: `ParseCacheMeta` now preserves `WithCamel=true` when cache content is unreadable instead of disabling camelCase aliases.

## [0.4.0] - 2026-12-23

### Added
- **Commit inspector (`gkit show` / `gShow`)**:
  - Displays commit metadata, changed file list with status (`A`/`M`/`D`/`R`) and line counts, plus a compact `-U2` code preview with smart truncation and lockfile/minified diff omission.
  - Supports `--files`/`--stat` (file list only), `--full` (complete diff), per-file path filtering (`gkit show <hash> <file>`), interactive recent-commit picker when omitted, and proper merge commit (`-m --first-parent`) handling.
- **Built-in self-upgrade (`gkit upgrade` / `gUpgrade`)**:
  - Checks latest releases via redirect-first resolution (rate-limit resilient), verifies SHA256 against `checksums.txt`, performs atomic binary replacement with Windows `.old` rollback/cleanup, detects package-manager installs (Homebrew/Scoop/Winget) to avoid overwriting managed binaries, and auto-refreshes shell caches.
- **Cross-platform uninstall & shell lifecycle**:
  - Added `gkit setup --remove [--all]` and `gkit setup --refresh` (preserving saved `# gkit-meta` flags across upgrades), PowerShell 7 (`pwsh`) `$PROFILE` support, `scripts/uninstall.sh`, and `scripts/uninstall.ps1` (preserving `commands.json` by default unless `--purge`/`-Purge`).
  - Enhanced `gkit doctor` to detect stale shell cache versions against `gkit` binary version and flag duplicate `gkit` copies on `PATH`.

### Changed
- **Compact `gkit list` UX**: Defaults to a clean single-line-per-command catalog (hiding internal `complete` glue); supports `-v`/`--verbose` for full usage/examples, `--all`, and keyword/category filtering (`gkit list branch`).
- **`gkit cmd` auto-refresh**: `cmd init`/`add`/`remove` now automatically refresh installed shell caches.
- **macOS full-shell UX parity**:
  - Fixed Zsh case-insensitive camelCase command completion (`gl<Tab>` -> `gLog`/`gLast`/`gList`/`gLocal`/`gLatest`) with localized descriptions via `_gkit_zsh_command`, `menu select`, and `compinit -i`.
  - Enabled case-insensitive Tab completion for macOS Bash 3.2+, extended inline color menus to interactive Bash 5+ TTYs, synced `~/.bash_profile` on macOS Bash setup/remove, and added idempotent `~/.local/bin` PATH guards in cached Bash/Zsh scripts.
- **Hardened installers (`scripts/install.sh` & `scripts/install.ps1`)**: Added SHA256 `checksums.txt` verification, redirect-first latest resolution, Windows atomic replace with rollback, and `setup --refresh` on upgrades.

## [0.3.0] - 2026-12-23

### Added
- **Version branch discovery (`gkit latest` / `gLatest`)**:
  - Real-time, zero-side-effect remote probing via `git ls-remote --heads` (with `--local`/`--offline` fallback and optional `--fetch`), pure Go SemVer/natural version sorting (`v3.12.0 > v3.9.0`, stable > `rc` > `beta` > `alpha`, `hotfix`/`sp` > stable), and strict 2-segment version matching to exclude personal branches (`feature/*`, `bugfix/*`, `dev/<user>/<task>`, `backup/*`, etc.).
  - Multi-track display (`release` vs `dev` latest badges), most-recently-active divergence warning, track prefix filtering (`gkit latest dev`, `gkit latest release`), `--by semver|time`, `-n`/`--all`, and clean single-line script mode (`-q`/`--name`).
  - Optional repository-level `.gkit.json` (`latest.patterns` with `{ver}` placeholder, `exclude`, `remote`, `sort`, `limit`) and `git config gkit.latest.*` overrides.
- **Workflow ref expansion (`@latest` and `@latest:<prefix>`)**:
  - Supported in `gkit new <branch> @latest`, `gkit change @latest:release`, and `gkit merge @latest:dev` (automatically fetches remote-only base branches and records `branch.<name>.base`).

## [0.2.1] - 2026-12-23

### Added
- **Bilingual README (`README.md` + `README.zh-CN.md`)**: Default English homepage README with a top language switcher linking to the complete Simplified Chinese README.
- **Open-source community & governance files**:
  - Added `.github/pull_request_template.md`, `CODE_OF_CONDUCT.md` (Contributor Covenant v2.1), `docs/RELEASING.md`, `.editorconfig`, and `.github/dependabot.yml`.
  - Upgraded GitHub Issue templates to bilingual structured YAML Issue Forms (`.github/ISSUE_TEMPLATE/bug_report.yml`, `feature_request.yml`) with `config.yml` routing security reports and Discussions.

### Changed
- **Go version & CI hardening**: Aligned `go.mod` to `go 1.22` (matching README/CONTRIBUTING and CI Go 1.24), added minimal `permissions`, zero third-party dependency check, Linux `gofmt` check, Unix `-race` tests, and 3-OS cross-compilation job in `.github/workflows/ci.yml`.
- **Release packaging**: Included `README.zh-CN.md` and `CHANGELOG.md` in `.goreleaser.yaml` archives, expanded `CONTRIBUTING.md`, and updated `packaging/scoop/gkit.json` to `0.2.0` checksums.

## [0.2.0] - 2026-12-22

### Added
- **User-defined custom commands & explicit overrides (Phase 1)**:
  - Zero-dependency user-level `commands.json` (`%APPDATA%\gkit\commands.json` on Windows, `~/.config/gkit/commands.json` on macOS/Linux, overridable via `GKIT_CONFIG_DIR`) supporting `exec`, sequential `steps`, `shell`, optional `confirm`, and UTF-8 BOM stripping.
  - Explicit `"override": true` guard for replacing built-in workflow commands, paired with `gkit --builtin <cmd>` escape hatch.
  - Hard-reserved meta-command protection (`setup`, `init`, `complete`, `help`, `version`, `list`, `menu`, `cmd`, `doctor`), case-insensitive alias deduplication, OS/shell command collision blacklist (e.g. `grep`/`git`/`go`), recursion loop guard (`GKIT_CALL_STACK`), and graceful degradation on corrupt configs.
- **External `PATH` plugins & management tooling (Phase 2)**:
  - Automatic discovery of executable `gkit-<name>` plugins on `PATH` / `GKIT_PLUGIN_DIR` with lowest precedence so plugins never hijack built-in or user-configured commands.
  - New `gkit cmd` (`gCmd`) subcommand (`list`, `path`, `init`, `add`, `remove`) and `gkit doctor` (`gDoctor`) diagnostics (config conflicts, plugin visibility, and shell cache freshness).
  - Full integration into `gkit list` (`[custom]`/`[override]`/`[plugin]` badges) and all Shell init scripts with newline/quote sanitization.
- **Open-source ecosystem**:
  - Static bilingual GitHub Pages landing site (`docs/index.html`) + `.github/workflows/pages.yml`.
  - `CHANGELOG.md`, `SECURITY.md`, `AGENTS.md`, `docs/ROADMAP.md`, GitHub issue templates, and Windows Scoop manifest (`packaging/scoop/gkit.json`).

## [0.1.2] - 2026-12-22

### Added
- **Built-in zero-dependency bilingual UI (`zh` / `en`)**: Auto-detects OS and shell locale (`GKIT_LANG` > `LC_ALL`/`LC_MESSAGES`/`LANG` > Windows `GetUserDefaultLocaleName` > `en` fallback).
- Localized all 32 command summaries, argument routing notes, interactive prompts, usage hints, and shell completion descriptions from `internal/registry/registry.go`.
- Added CJK double-width truncation guard in Bash inline arrow-key menu to prevent line wrapping and stacking.
- Added `TestI18nChineseAndEnglish` integration coverage and bilingual usage docs in `README.md`.

## [0.1.1] - 2026-12-22

### Added
- **Composite Git workflow commands**:
  - `del` (`gDel`): Safely delete a local branch (supports `-D` force delete and `--remote` origin cleanup).
  - `clean` (`gClean`): Batch-prune merged or remote-gone local branches after confirmation.
  - `save` (`gSave`): One-step `git add -A` + `git commit -m <msg>` with optional `--push`.
- Non-interactive streaming helpers (`RunStreamingNoInput` / `RunStepNoInput`) so piped stdin confirmations are never drained by preceding Git steps.

## [0.1.0] - 2026-12-22

### Added
- Pure Go, zero-dependency cross-platform Git workflow CLI (`windows`, `darwin`, `linux` on `amd64` and `arm64`).
- Core branch, sync, inspection, and shell commands driven by a single registry (`internal/registry/registry.go`):
  - Branch: `current`, `base`, `new` (case-collision checks, single ref-path conflict archiving to `archive/<old>` with rollback, `--offline`), `change` (built-in numbered/filter picker), `local`, `copy`.
  - Sync: `merge` (auto base resolution, `--rebase`), `update`, `pick` (`-c/-a/-q`), `send`, `push`, `publish`, `force` (`--force-with-lease` with confirmation).
  - Daily & inspect: `status`, `branch`, `diff`, `stage`, `commit`, `stash`, `last`, `log`, `graph`, `undo`, `path`, `list`, `menu`.
  - Integration: `setup`, `init` (`bash`/`zsh`/`powershell`/`cmd`/`clink`), `complete`, `version`.
- Zero-collision 2-letter shorthand `gk` and camelCase wrappers (`gNew`, `gMerge`, `gLog`, …) enabled by default, with opt-in `--with-g` and PowerShell `--menu-tab`.
- Static cached shell init scripts (`gkit-init.ps1`, `~/.config/gkit/init.<shell>`) for instant terminal startup and zero process spawn.
- Inline colored Bash completion menu with `↑/↓` arrow-key highlight redraw (no `fzf`, no alternate screen, no DSR) and automatic `unalias` protection.
- Windows native VT color enablement, standalone console double-click menu guard, and DLP-safe PowerShell profile writes.
- macOS hardening: Zsh `compinit` guard + `menu select`, APFS case-insensitive ref checks, Bash 3.2 compatibility, and UTF-8 `pbcopy`.
- One-line installers (`scripts/install.ps1`, `scripts/install.sh`), GoReleaser configuration, and multi-OS CI workflow.
