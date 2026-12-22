# Multi-Shell Real-World Acceptance Checklist

Automated CI (`go test ./...`) verifies command logic on Ubuntu, macOS, and Windows. Before publishing performance numbers or tagging a release, verify interactive terminal behavior and completion latency on real shells using this checklist.

## 1. Core Smoke Checks (Every Platform)

- [ ] `gkit version` prints version cleanly to `stdout`.
- [ ] `gkit current` prints only the current branch name on `stdout`; detached `HEAD` exits non-zero with empty `stdout`.
- [ ] `gkit base` prints recorded `branch.<name>.base` or inferred `HEAD` reflog base cleanly to `stdout`.
- [ ] `gkit path` prints native OS path and copies it to clipboard without trailing newline.
- [ ] `NO_COLOR=1 gkit list` and `gkit list | cat` emit plain text without ANSI escape codes.
- [ ] `gkit new feature/alex/smoke --offline` creates branch, records base, and skips remote push.

## 2. Shell Integration & Completion Matrix

| Environment | Setup Command | Verify Wrappers (`gk`, `g`, `gXxxx`) | Verify Case-Insensitive Completion | Measured Backfill Latency | Status |
|---|---|---|---|---|---|
| Windows PowerShell 5.1 / 7+ | `gkit setup --shell powershell --with-g` | `gk current`, `g current`, `gCurrent`, `gPath` | `gk c<Tab>`, `gNew m<Tab>` | _TBD (measure on device)_ | [ ] |
| Windows Git Bash (MSYS2) | `gkit setup --shell bash --with-g` | `gk current`, `g current`, `gCurrent`, `gPath` | `gch<Tab>` -> `gChange`; multi-match opens inline numbered menu (no `fzf`, no black screen, redraws prefix cleanly, cancel keeps original input) | _TBD (measure on device)_ | [ ] |
| Windows CMD (Native) | `gkit.exe` on `PATH` | `gkit list`, `gkit menu` | Interactive `gkit menu` works; double-clicking `gkit.exe` opens menu and pauses before exit | N/A | [ ] |
| Windows CMD + Clink | `gkit init clink --with-g > %LOCALAPPDATA%\clink\gkit.lua` | `gkit`, `gk`, `g` | `gk n<Tab>` -> `new`, branch completion | _TBD (measure on device)_ | [ ] |
| macOS Zsh | `gkit setup --shell zsh --with-g` | `gk current`, `g current`, `gCurrent`, `gPath` | `gk c<Tab>`, `gMerge <Tab>` | _TBD (measure on device)_ | [ ] |
| Linux Bash | `gkit setup --shell bash --with-g` | `gk current`, `g current`, `gCurrent`, `gPath` | `gk c<Tab>`, `gch<Tab>` | _TBD (measure on device)_ | [ ] |

## 3. Completion Latency Measurement Guide

- Measure perceived and scripted latency from pressing `Tab` (or confirming a numbered menu choice) to prompt backfill.
- Confirm:
  - Single match fills immediately without opening a menu.
  - Selecting a multi-match candidate **only fills** the command line; command executes only after pressing `Enter` again.
  - Cancelling preserves the user's original typed prefix.
  - No `fzf` process is spawned and no terminal DSR (`\e[5n`) roundtrip occurs.
