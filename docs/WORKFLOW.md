# gkit Architecture & Workflow Guide

This document describes the end-to-end architecture, onboarding flow, core Git command decision trees, and planned optimizations for **gkit**.

---

## 1. System Architecture & Single Source of Truth

All help text, `gkit list`, `gkit menu`, shell compatibility wrappers (`gNew`, `gMerge`, …), and completion candidates are generated from a single command registry (`internal/registry/registry.go`). `gkit` delegates Git operations to the system `git` binary, inheriting existing user config, credentials, and SSH setup.

```mermaid
flowchart LR
    User["User / Shell (CMD, PowerShell, Git Bash, Bash, Zsh)"] --> Entry["gkit CLI / Optional g or gXxxx wrapper"]
    Entry --> Registry["Single Registry (internal/registry)"]
    Registry --> Help["help / gkit list / gkit menu"]
    Registry --> ShellGen["gkit init & gkit setup (internal/shell)"]
    Registry --> Dispatch["Command Dispatcher (internal/cli)"]
    Dispatch --> Cmds["Workflow Handlers (internal/commands)"]
    Cmds --> UI["UI & Prompting (stderr, NO_COLOR, Win VT)"]
    Cmds --> GitX["System Git Runner (internal/gitx)"]
    GitX --> SysGit["System git + User Config / SSH / Credentials"]
```

---

## 2. Onboarding & Shell Initialization Flow

`gkit` separates binary installation from shell activation, using `gkit setup` to idempotently write a fenced initialization block into the detected shell profile.

```mermaid
flowchart TD
    Install["Install gkit binary onto PATH"] --> Mode{"Target Shell"}
    Mode -->|Bash / Zsh / PowerShell| Setup["Run: gkit setup --with-g"]
    Setup --> Detect["Detect Shell & Real Profile Path (incl. OneDrive $PROFILE)"]
    Detect --> Upsert["Idempotently upsert fenced init block"]
    Upsert --> Reload["Restart terminal or reload profile"]
    Reload --> Active["gkit, g, gXxxx & low-latency Tab completion active"]

    Mode -->|Windows CMD| CmdCore["Use gkit subcommands & gkit menu directly"]
    CmdCore --> ClinkOpt{"Want CMD Tab completion?"}
    ClinkOpt -->|Yes| Clink["gkit init clink --with-g > %LOCALAPPDATA%\\clink\\gkit.lua"]
    ClinkOpt -->|No| DoneCMD["Ready to use"]
```

> **Note on upgrades**: Bash, Zsh, and PowerShell evaluate `gkit init <shell>` dynamically at shell startup, so upgrading the `gkit` binary automatically updates aliases and completions. Static exports (`gkit init cmd` / `gkit init clink`) should be regenerated after adding new commands.

---

## 3. Core Workflow: `gkit new` (Ref-Path Conflict Archiving & Rollback)

`gkit new <new-branch> [base]` protects against local duplicates, Windows case-insensitive collisions, remote collisions, and Git ref-path prefix conflicts (such as `feature/alex` vs `feature/alex/task-v1`).

```mermaid
flowchart TD
    Start["gkit new new-branch [base]"] --> Validate["Validate ref format & resolve base"]
    Validate --> Scan["Scan local refs/heads (case-insensitive on Windows)"]
    Scan --> Exact{"Exact local match?"}
    Exact -->|Yes| FailExist["Error & exit 1"]
    Exact -->|No| Conflict{"Ref-path conflicts count"}
    Conflict -->|"> 1"| FailMulti["List all conflicts & exit 1"]
    Conflict -->|"0 or 1"| Remote["Check origin via git ls-remote"]
    Remote --> RemoteExist{"Exists on origin?"}
    RemoteExist -->|Yes| FailRemote["Error & exit 1"]
    RemoteExist -->|"Query error"| FailQuery["Exit with git error code"]
    RemoteExist -->|"No (exit 2)"| HasOne{"1 local ref-path conflict?"}

    HasOne -->|Yes| ConfirmArch{"Confirm archive old -> archive/old?"}
    ConfirmArch -->|No| Cancel["Info: Cancelled & exit 0"]
    ConfirmArch -->|Yes| Rename["git branch -m old archive/old"]
    Rename --> CreateArch["git checkout -b branch startPoint"]
    CreateArch -->|Failed| Rollback["Rollback archive/old -> old & exit 1"]
    CreateArch -->|Success| RecordBase["git config --local branch.new-branch.base base"]

    HasOne -->|No| ConfirmNew{"Confirm branch creation?"}
    ConfirmNew -->|No| Cancel
    ConfirmNew -->|Yes| CreateNew["git checkout -b branch base"]
    CreateNew -->|Success| RecordBase

    RecordBase --> ConfirmPush{"Confirm push to origin & set upstream?"}
    ConfirmPush -->|Yes| Push["git push -u origin branch"]
    ConfirmPush -->|No| Hint["Print manual push hint & exit 0"]
```

---

## 4. Sync & Push Decision Flows (`gkit merge` & `gkit push`)

### 4.1 `gkit merge [branch] [--rebase]`

```mermaid
flowchart TD
    MStart["gkit merge [branch] [--rebase]"] --> HasArg{"Branch argument provided?"}
    HasArg -->|Yes| Target["Use specified branch"]
    HasArg -->|No| BaseCfg{"Read branch.current.base"}
    BaseCfg -->|Found| Target
    BaseCfg -->|Missing| Reflog{"Infer oldest checkout from HEAD reflog"}
    Reflog -->|Found| Target
    Reflog -->|Missing| MFail["Error: cannot determine base & exit 1"]
    Target --> Fetch["git fetch origin --prune --force target"]
    Fetch -->|Failed| FetchFail["Stop & return git exit code"]
    Fetch -->|Success| Mode{"--rebase flag?"}
    Mode -->|Yes| Rebase["git rebase FETCH_HEAD"]
    Mode -->|No| Merge["git merge FETCH_HEAD"]
```

### 4.2 `gkit push [args...]`

```mermaid
flowchart TD
    PStart["gkit push [args...]"] --> Cur["Resolve current branch"]
    Cur -->|Detached / Error| PFail["Error & exit 1"]
    Cur -->|Valid| Up{"Has @{upstream}?"}
    Up -->|Yes| SimplePush["git push [args...]"]
    Up -->|No| CheckOrigin["git ls-remote origin refs/heads/branch"]
    CheckOrigin -->|Exists| SetUpPush["git push --set-upstream origin branch [args...]"]
    CheckOrigin -->|Absent| ConfirmCreate{"Confirm creating origin/branch?"}
    ConfirmCreate -->|No| PCancel["Info: Cancelled & exit 1"]
    ConfirmCreate -->|Yes| SetUpPush
    CheckOrigin -->|Error| PQueryFail["Return git error code"]
```

---

## 5. Objective Assessment & Optimization Roadmap

### What Works Well
- **Clean stdout / stderr separation**: `gkit current` and `gkit base` are safe for shell composition (`$(gkit base)`), while diagnostics respect `NO_COLOR`, non-TTY pipes, and Windows VT mode.
- **Zero-dependency Go binary**: Fast cross-compilation, tiny footprint, predictable Git flag passthrough.
- **Low-latency completion**: Native shell completion + inline numbered menu on Windows Git Bash avoids `fzf` startup lag, fullscreen flicker, and terminal DSR hangs.

### Optimization Status

| Priority | Area | Resolution | Status |
|---|---|---|---|
| **P0** | One-line installation | Added `scripts/install.ps1` (Windows) and `scripts/install.sh` (macOS/Linux) to download release binaries, update `PATH`, and run `gkit setup` in one command. | Implemented |
| **P0** | Enterprise DLP compatibility | Added `gkit setup --print` preview mode and delegated Windows PowerShell `$PROFILE` writes to the host `powershell` process (`UpsertProfileForShell`). | Implemented |
| **P1** | Pure-local repos in `gkit new` | Added `--offline` flag and automatic missing-`origin` detection with a clear tip to use `gkit local` or `--offline`. | Implemented |
| **P1** | Double-click UX on Windows | Added standalone console detection (`GetConsoleProcessList`): double-clicking `gkit.exe` opens `gkit menu` and pauses before exit. | Implemented |
| **P2** | Real-shell completion benchmarks | Added repeatable manual checklist in [docs/ACCEPTANCE.md](./ACCEPTANCE.md) for Git Bash, PowerShell, CMD+Clink, macOS Zsh, and Linux Bash. | Checklist ready (device timings TBD) |
