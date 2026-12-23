# gkit

[![CI](https://github.com/haoyinag/gkit/actions/workflows/ci.yml/badge.svg)](https://github.com/haoyinag/gkit/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/haoyinag/gkit)](https://github.com/haoyinag/gkit/releases)
[![Pages](https://img.shields.io/badge/Docs-GitHub%20Pages-38bdf8.svg)](https://haoyinag.github.io/gkit/)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**English** | [简体中文](README.zh-CN.md)

> **Project Homepage**: [https://haoyinag.github.io/gkit/](https://haoyinag.github.io/gkit/)

A fast, zero-dependency, cross-platform Git workflow CLI written in Go.

`gkit` wraps your system `git` binary—reusing your existing Git config, credentials, and SSH setup—while adding branch base tracking, ref-path conflict archiving, smart upstream pushing, and low-latency shell completions across Windows, macOS, and Linux.

<p align="center">
  <img src="docs/demo.gif" alt="gkit workflow demo" width="840" />
</p>

## Why `gkit`?

- **One binary, all platforms**: Works natively in Windows CMD, PowerShell, Git Bash, macOS/Linux Bash, and Zsh.
- **No command-name collision by default**: Uses `gkit` as the primary executable and provides a built-in zero-collision 2-letter shorthand `gk` (avoiding collisions with PowerShell's `gi`, `alias g='git'`, `voidint/g`, or `Equationzhao/g`), while also letting you opt into `g` and camelCase wrappers (`gNew`, `gMerge`, `gLog`, …) via `gkit init`.
- **Branch base tracking (`branch.<name>.base`)**: Records the base branch on creation and falls back to `HEAD` reflog when missing, so `gkit merge` knows what to sync from.
- **Script-friendly output**: Machine-readable output (like `gkit base`) writes cleanly to `stdout`; progress and errors go to `stderr`; redirected output and `NO_COLOR` automatically use plain text.
- **Zero-lag completion**: Native shell completions and inline numbered menus—no `fzf` startup delay, fullscreen flicker, or terminal DSR stalls on Windows Git Bash.
- **Built-in bilingual UI (`zh` / `en`)**: Automatically follows your OS/shell locale (Chinese on Chinese Windows/macOS/Linux, English otherwise), and can be overridden anytime via `GKIT_LANG=zh` or `GKIT_LANG=en`.

---

## Installation

### One-Line Install (Recommended)

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/haoyinag/gkit/master/scripts/install.ps1 | iex
```

**macOS / Linux:**

```bash
curl -fsSL https://raw.githubusercontent.com/haoyinag/gkit/master/scripts/install.sh | sh
```

### From Source (Go 1.22+)

```bash
go install github.com/haoyinag/gkit/cmd/gkit@latest
gkit setup --with-g
```

### Prebuilt Binaries & Package Managers

- Download the archive for your OS and architecture from [GitHub Releases](https://github.com/haoyinag/gkit/releases) and place `gkit` (or `gkit.exe`) on your `PATH`.
- Windows [Scoop](https://scoop.sh/) manifest ([packaging/scoop/gkit.json](./packaging/scoop/gkit.json)):
  ```powershell
  scoop install https://raw.githubusercontent.com/haoyinag/gkit/master/packaging/scoop/gkit.json
  gkit setup --with-g
  ```
- **Homebrew (macOS / Linux)**:
  ```bash
  brew install haoyinag/tap/gkit
  gkit setup --with-g
  ```
- **Winget (Windows)**: manifest submitted to `microsoft/winget-pkgs` ([PR #515149](https://github.com/microsoft/winget-pkgs/pull/515149), source in [packaging/winget/](./packaging/winget/)).

### Upgrading

- **Built-in self-upgrade (recommended for standalone / one-line installs)**:
  ```bash
  gkit upgrade --check   # check for a newer release without modifying anything
  gkit upgrade           # download, verify SHA256, atomically replace, and refresh shell caches
  ```
  - If `gkit` was installed via **Homebrew**, **Scoop**, or **Winget**, `gkit upgrade` detects the managed path and prints the native package-manager command (`brew upgrade gkit`, `scoop update gkit`, or `winget upgrade haoyinag.gkit`) instead of overwriting it.
- **Re-running one-line install scripts** also upgrades cleanly (with SHA256 verification and automatic `gkit setup --refresh` preserving your previous shell options).
- **From source (`go install`)**: re-run `go install github.com/haoyinag/gkit/cmd/gkit@latest` and `gkit setup --refresh`.

### Uninstalling

- **Windows (PowerShell)**:
  ```powershell
  irm https://raw.githubusercontent.com/haoyinag/gkit/master/scripts/uninstall.ps1 | iex
  ```
- **macOS / Linux**:
  ```bash
  curl -fsSL https://raw.githubusercontent.com/haoyinag/gkit/master/scripts/uninstall.sh | sh
  ```
- **Package managers**: run `gkit setup --remove --all` first to cleanly remove shell profile hooks and cached init scripts, then uninstall via `brew uninstall gkit`, `scoop uninstall gkit`, or `winget uninstall haoyinag.gkit`.
- Your custom commands (`commands.json`) are **preserved by default**; pass `--purge` (macOS/Linux) or `-Purge` (Windows) to remove them as well.

---

## Shell Integration, Compatibility Layer & Completion

### One-Command Setup (Recommended)

After installing `gkit`, run a single command to configure your shell profile automatically (idempotent, no manual profile editing needed):

```bash
gkit setup --with-g
# PowerShell: also bind Tab to interactive arrow-key MenuComplete:
gkit setup --shell powershell --with-g --menu-tab
# Preview without writing to disk:
gkit setup --with-g --print
```

Then restart your terminal. `gkit setup` detects Bash, Zsh, or PowerShell automatically, generates a static cached init script (so new terminals start instantly without spawning `gkit` on every launch), and writes a fenced source block to `~/.bashrc`, `~/.zshrc`, or `$PROFILE`.

### Manual Shell Integration (Optional)

`gkit init <shell>` generates completions and optional `gXxxx` camelCase wrappers from the same command registry.

- Built-in 2-letter shorthand `gk` and camelCase wrappers (`gNew`, `gMerge`, `gLog`, …) are enabled by default; pass `--no-camel` to disable camelCase wrappers.
- Short 1-letter `g` alias is opt-in via `--with-g` so it never silently shadows an existing `g` command.

### Bash / Windows Git Bash (`~/.bashrc`)

```bash
eval "$(gkit init bash)"
# Or also enable the short `g` command:
eval "$(gkit init bash --with-g)"
```

On Windows Git Bash, multiple matches open an inline numbered menu; selecting an item only fills the command line (press Enter again to run, or empty Enter to cancel).

### Zsh (`~/.zshrc`)

```zsh
eval "$(gkit init zsh)"
# Or with short `g`:
eval "$(gkit init zsh --with-g)"
```

### PowerShell (`$PROFILE`)

```powershell
gkit init powershell | Out-String | Invoke-Expression
# Or with short `g`:
gkit init powershell --with-g | Out-String | Invoke-Expression
```

### Windows CMD

Core commands work directly (`gkit new`, `gkit change`, `gkit merge`, …), and `gkit menu` opens an interactive command picker inside CMD.

- Optional `doskey` macros:
  ```bat
  gkit init cmd --with-g > %USERPROFILE%\gkit-doskey.cmd
  call %USERPROFILE%\gkit-doskey.cmd
  ```
- Optional rich Tab completion with [Clink](https://chrisant996.github.io/clink/):
  ```bat
  gkit init clink --with-g > %LOCALAPPDATA%\clink\gkit.lua
  ```

---

## Command Reference & Argument Routing

| Subcommand | Compat Alias | Behavior | Where Extra Arguments Go |
|---|---|---|---|
| `gkit current` | `gCurrent` | Print the current branch name cleanly to `stdout`. Exits non-zero on detached HEAD. | None (`stdout` is strictly the branch name). |
| `gkit branch [args...]` | `gBranch` | List or manage branches (`git branch`). | All args pass verbatim to `git branch`. |
| `gkit base` | `gBase` | Print `branch.<current>.base`, or infer from `HEAD` reflog. Exits non-zero if unknown. | None (`stdout` is strictly the branch name). |
| `gkit latest [prefix] [flags]` | `gLatest` | Discover the latest version branches (`release/*`, `dev/v*`, etc.) via SemVer sorting, multi-track badges, and `.gkit.json`. | Optional prefix (`dev`, `release`); `-q` prints only the top branch name to `stdout`; `@latest` / `@latest:<prefix>` works in `new`, `change`, and `merge`. |
| `gkit new <branch> [base] [--offline]` | `gNew` | Confirm and create branch, record base, handle single local ref-path conflict by archiving to `archive/<old>`, optionally push. | Reads `<branch>`, optional `[base]` (supports `@latest`), and `--offline` (skips `origin` check/push). |
| `gkit change [branch]` | `gChange` | Switch local branch, track from `origin`, open interactive local picker when omitted, or delegate `-b` to `new`. | `-b` forwards remaining args to `new`. |
| `gkit local <branch>` | `gLocal` | Create and switch to a local branch from `HEAD` without querying `origin`. | Reads `<branch>` only. |
| `gkit del [branch]` | `gDel` | Delete a local branch (interactive picker if omitted, `-D` fallback) and optionally delete `origin/<branch>`. | Optional branch name; prompts before force-delete or remote deletion. |
| `gkit clean [--force\|-D]` | `gClean` | Prune `origin` and clean merged or `[gone]` local branches after confirmation. | Protects current/`main`/`master`/`develop`; `--force`/`-D` uses `-D`. |
| `gkit merge [branch] [--rebase]` | `gMerge` | Fetch `origin/<branch>` (defaults to `gkit base`) and merge or rebase `FETCH_HEAD`. | Accepts optional branch and `--rebase`; fetch/merge flags are fixed. |
| `gkit update [pull args...]` | `gUpdate` | Run `git fetch origin`, then `git pull`. | Extra args pass **only** to step 2 (`git pull`). |
| `gkit status [args...]` | `gStatus` | Show working tree status (`git status`). | All args pass verbatim to `git status`. |
| `gkit diff [args...]` | `gDiff` | Show unstaged or staged changes (`git diff`). | All args pass verbatim to `git diff`. |
| `gkit stage <path...>` | `gStage` | Stage files for the next commit (`git add`). | Requires path/args; passes verbatim to `git add`. |
| `gkit commit <msg>` | `gCommit` | Commit staged changes (`git commit -m <msg>`). | First non-flag arg is `-m <msg>`; leading flags pass verbatim. |
| `gkit save <msg> [--push]` | `gSave` | Stage all changes (`git add -A`), commit, and optionally smart-push (`--push`/`-p`). | Message + optional `--push`/`-p`. |
| `gkit stash [args...]` | `gStash` | Save or restore working tree changes (`git stash`). | All args pass verbatim to `git stash`. |
| `gkit last [args...]` | `gLast` | Show latest commit with changed file stats (`git log -1 --stat`). | Extra args append to `git log -1 --stat`. |
| `gkit log [author] [count]` | `gLog` | Show current branch commits by author name/email (default 10). Single number sets count. | Default author: `GKIT_LOG_AUTHOR` > `git config gkit.log.author` > `user.name` > `user.email`. |
| `gkit pick <args...>` | `gPick` | Wrap `git cherry-pick`. First arg `-c`/`-a`/`-q` maps to `--continue`/`--abort`/`--quit`. | Remaining args pass verbatim to `git cherry-pick`. |
| `gkit send [args...]` | `gSend` | Pass through to `git push`. | All args pass verbatim to `git push`. |
| `gkit push [args...]` | `gPush` | Smart push: uses upstream if set; sets upstream if `origin/<branch>` exists; asks before creating a new remote branch. | Passed to `git push` (with `origin <branch>` pre-filled when no upstream exists). |
| `gkit publish [args...]` | `gPublish` | Explicitly push `HEAD` to `origin` and set upstream. | Appended to `git push -u origin HEAD`. |
| `gkit force [args...]` | `gForce` | Safe force push with `--force-with-lease`. | Appended to `git push --force-with-lease`. |
| `gkit graph [count]` | `gGraph` | Compact commit graph across all refs (default 10). | First arg sets max count. |
| `gkit undo` | `gUndo` | Soft-reset last commit (`git reset --soft HEAD~1`). | None. |
| `gkit copy` | `gCopy` | Copy current branch name to system clipboard (no trailing newline). | None. |
| `gkit path` | `gPath` | Print and copy current working directory path to system clipboard (no trailing newline). | None (`stdout` is the native OS path). |
| `gkit list` | `gList` | Print all commands, aliases, argument routing, and examples. | None. |
| `gkit menu` | `gMenu` | Open interactive command menu (great for CMD). | None. |
| `gkit show [commit]` | `gShow` | Inspect a commit's changed file list and compact code diff (interactive picker when omitted). | `--files` for file list only, `--full` for complete diff, extra paths filter files. |
| `gkit upgrade [--check]` | `gUpgrade` | Check or self-upgrade `gkit` with SHA256 verification and shell cache refresh. | Managed Homebrew/Scoop/Winget installs print native upgrade commands. |
| `gkit cmd <subcmd>` | `gCmd` | Manage user-defined custom commands (`list`, `path`, `init`, `add`, `remove`). | Writes to user `commands.json` (`GKIT_CONFIG_DIR` override). |
| `gkit doctor` | `gDoctor` | Check custom command conflicts, `PATH` duplicates, plugins, and shell cache version freshness. | Exits non-zero if config errors exist. |

---

## Examples

```bash
# Create a feature branch from main, record base, and optionally push
gkit new feature/alex/billing-v2 main

# Sync current branch with its recorded base using rebase
gkit merge --rebase

# Fetch origin, then fast-forward pull only
gkit update --ff-only --verbose

# Inspect your last 5 commits on the current branch
gkit log 5

# Inspect a commit's changed files & compact code preview (or omit hash for interactive picker)
gkit show a1b2c3d
gkit show a1b2c3d --files
gkit show a1b2c3d README.md

# Inspect Maya's last 8 commits
gkit log maya 8

# Continue an in-progress cherry-pick
gkit pick -c
```

## Migration from Legacy Bash Functions

If you are migrating from personal `gNew` / `gMerge` / `gLog` Bash functions:

1. Existing `branch.<name>.base` entries in `.git/config` are read automatically—no migration needed.
2. Add `eval "$(gkit init bash)"` to `~/.bashrc` to keep using `gNew`, `gMerge`, `gChange`, `gLog`, `gPush`, etc.
3. Optional: configure a default log author if you don't want to use `git config user.name`:
   ```bash
   git config --global gkit.log.author "Alex Rivera"
   ```

## Latest Version Branch Discovery (`v0.3.0`)

In enterprise repos with dozens of personal and version branches (`release/v3.11.0`, `dev/v3.12.0`, `feature/alex/...`, `bugfix/maya/...`), `gkit latest` (`gLatest`) queries `origin` in real time without mutating local refs, applies SemVer/natural sorting, and filters out personal 3-segment branches automatically:

```bash
# Show Top 5 version branches with latest & active badges
gkit latest

# Filter by track (dev or release), or output only the top branch name for scripts
gkit latest dev
gkit latest release -q

# Branch off, switch to, or merge directly using @latest / @latest:<prefix>
gkit new feature/alex/billing-v2 @latest
gkit change @latest:release
gkit merge @latest:dev
```

Teams can commit an optional `.gkit.json` at the repo root to share custom matching rules:

```json
{
  "latest": {
    "patterns": ["release/{ver}", "dev/{ver}"],
    "exclude": ["release/archive/*"],
    "sort": "semver",
    "limit": 5
  }
}
```

## Custom Commands, Overrides & Plugins (`v0.2.0`)

Extend `gkit` without modifying Go source using user-level `commands.json` (`gkit cmd path`) or external `gkit-<name>` executables on `PATH`:

```bash
# Create a starter commands.json and add a custom command
gkit cmd init
gkit cmd add sync --summary "Pull and merge base" -- gkit update

# Override a built-in command explicitly (and bypass anytime with --builtin)
gkit cmd add status --override --summary "Short status" -- gkit --builtin status -sb
gkit --builtin status

# Inspect conflicts, discovered PATH plugins, and cache freshness
gkit doctor
gkit setup --with-g
```

- **Safety & precedence**: Protected meta-commands (`setup`, `init`, `complete`, `help`, `version`, `list`, `menu`, `cmd`, `doctor`) cannot be overridden; built-in overrides require explicit `"override": true`; auto-derived camelCase aliases colliding with common OS/shell tools (`grep`, `git`, `go`, etc.) are automatically skipped; recursive loops are stopped via `GKIT_CALL_STACK`.

## Language / 双语支持 (`zh` / `en`)

`gkit` automatically detects your OS/shell locale (`LC_ALL` / `LANG` on macOS/Linux, Windows user locale via `GetUserDefaultLocaleName`) and switches between Chinese and English with zero external dependencies.

```bash
# Override language temporarily or persistently in your shell profile:
export GKIT_LANG=zh   # 中文（英文版 macOS/Linux 可在 ~/.zshrc 中配置）
export GKIT_LANG=en   # English

# Refresh cached shell completion descriptions after changing language:
gkit setup --with-g
```

## Documentation, Governance & Community

- **Homepage**: [https://haoyinag.github.io/gkit/](https://haoyinag.github.io/gkit/) (source in [docs/index.html](./docs/index.html))
- **Architecture & Workflows**: [docs/WORKFLOW.md](./docs/WORKFLOW.md)
- **Roadmap**: [docs/ROADMAP.md](./docs/ROADMAP.md)
- **Acceptance Checklist**: [docs/ACCEPTANCE.md](./docs/ACCEPTANCE.md)
- **Changelog**: [CHANGELOG.md](./CHANGELOG.md) · **Release Guide**: [docs/RELEASING.md](./docs/RELEASING.md)
- **Security & Privacy**: [SECURITY.md](./SECURITY.md) · **Code of Conduct**: [CODE_OF_CONDUCT.md](./CODE_OF_CONDUCT.md)
- **Contributing**: [CONTRIBUTING.md](./CONTRIBUTING.md) · **Agent/Contributor Contract**: [AGENTS.md](./AGENTS.md)

## License

MIT (see [LICENSE](./LICENSE)).
