# gkit

[![CI](https://github.com/haoyinag/gkit/actions/workflows/ci.yml/badge.svg)](https://github.com/haoyinag/gkit/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/haoyinag/gkit)](https://github.com/haoyinag/gkit/releases)
[![Pages](https://img.shields.io/badge/Docs-GitHub%20Pages-38bdf8.svg)](https://haoyinag.github.io/gkit/)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

[English](README.md) | **简体中文**

> **项目官网**：[https://haoyinag.github.io/gkit/](https://haoyinag.github.io/gkit/)

一个基于 Go 编写的、**零外部依赖、跨平台、低延迟**的 Git 工作流命令行工具。

`gkit` 直接封装你本机已有的 `git` 命令——完整复用你现有的 Git 配置、凭证助手与 SSH 密钥——同时补齐了**分支基线追踪、引用路径冲突自动归档、智能上游推送、以及全平台零延迟 Shell 补全**能力，支持 Windows、macOS 与 Linux。

<p align="center">
  <img src="docs/demo.gif" alt="gkit 工作流演示" width="840" />
</p>

## 为什么选择 `gkit`？

- **单二进制、全平台一致体验**：原生支持 Windows CMD、PowerShell、Git Bash、macOS/Linux Bash 与 Zsh。
- **默认零命令名冲突**：主程序为 `gkit`，默认提供零冲突两字母缩写 `gk`（避免与 PowerShell 的 `gi`、`alias g='git'`、`voidint/g` 或 `Equationzhao/g` 冲突）；同时可通过 `gkit init` / `gkit setup` 按需启用 `g` 及小驼峰兼容命令（`gNew`、`gMerge`、`gLog` 等）。
- **分支基线追踪（`branch.<name>.base`）**：创建分支时自动记录基线分支，缺失时自动从 `HEAD` reflog 推断，让 `gkit merge` 始终知道该从哪个基线同步。
- **脚本友好输出契约**：机器可读命令（如 `gkit current`、`gkit base`、`gkit path`）仅向 `stdout` 输出纯净结果；进度、提示、确认与错误统一走 `stderr`；重定向输出或设置 `NO_COLOR` 时自动切换纯文本。
- **零延迟原地补全**：采用原生 Shell 补全与原地编号/方向键菜单——不启动 `fzf`、不切备用屏闪屏，也不会在 Windows Git Bash 下触发终端 DSR 查询卡顿。
- **内置零依赖中英双语（`zh` / `en`）**：自动识别操作系统与 Shell 语言环境（中文系统默认中文，其余默认英文），随时可通过 `GKIT_LANG=zh` 或 `GKIT_LANG=en` 手动切换。

---

## 安装

### 一键安装（推荐）

**Windows（PowerShell）：**

```powershell
irm https://raw.githubusercontent.com/haoyinag/gkit/master/scripts/install.ps1 | iex
```

**macOS / Linux：**

```bash
curl -fsSL https://raw.githubusercontent.com/haoyinag/gkit/master/scripts/install.sh | sh
```

### 从源码安装（Go 1.22+）

```bash
go install github.com/haoyinag/gkit/cmd/gkit@latest
gkit setup --with-g
```

### 预编译二进制包与包管理器

- 前往 [GitHub Releases](https://github.com/haoyinag/gkit/releases) 下载对应操作系统和架构的压缩包，将 `gkit`（或 `gkit.exe`）放入 `PATH` 目录即可。
- Windows [Scoop](https://scoop.sh/) 清单（[packaging/scoop/gkit.json](./packaging/scoop/gkit.json)）：
  ```powershell
  scoop install https://raw.githubusercontent.com/haoyinag/gkit/master/packaging/scoop/gkit.json
  gkit setup --with-g
  ```
- **Homebrew（macOS / Linux）**：
  ```bash
  brew install haoyinag/tap/gkit
  gkit setup --with-g
  ```
- **Winget（Windows）**：官方清单已提交至 `microsoft/winget-pkgs`（[PR #515149](https://github.com/microsoft/winget-pkgs/pull/515149)，源码见 [packaging/winget/](./packaging/winget/)）。

### 升级

- **内建自更新（独立安装 / 一键脚本安装推荐）**：
  ```bash
  gkit upgrade --check   # 仅检查是否有新版本，不做任何修改
  gkit upgrade           # 自动下载、SHA256 校验、原子替换并刷新已配置的 Shell 缓存
  ```
  - 若检测到当前二进制由 **Homebrew**、**Scoop** 或 **Winget** 托管安装，`gkit upgrade` 不会越权覆写，而是直接提示对应的包管理器升级命令（`brew upgrade gkit` / `scoop update gkit` / `winget upgrade haoyinag.gkit`）。
- **重跑一键安装脚本**：同样支持平滑升级（自动 SHA256 校验，并通过 `gkit setup --refresh` 保留你原有的 `--with-g` / `--menu-tab` / `--no-camel` 选项）。
- **源码安装（`go install`）**：重新执行 `go install github.com/haoyinag/gkit/cmd/gkit@latest`，再执行 `gkit setup --refresh` 刷新缓存。

### 卸载

- **Windows（PowerShell）**：
  ```powershell
  irm https://raw.githubusercontent.com/haoyinag/gkit/master/scripts/uninstall.ps1 | iex
  ```
- **macOS / Linux**：
  ```bash
  curl -fsSL https://raw.githubusercontent.com/haoyinag/gkit/master/scripts/uninstall.sh | sh
  ```
- **包管理器渠道**：建议先执行 `gkit setup --remove --all` 清理所有 Shell 配置文件围栏块与静态缓存脚本，再执行 `brew uninstall gkit` / `scoop uninstall gkit` / `winget uninstall haoyinag.gkit`。
- 卸载过程**默认保留**用户自定义命令 `commands.json`；如需彻底清除配置目录，可传入 `--purge`（macOS/Linux）或 `-Purge`（Windows）。

---

## Shell 集成、兼容层与补全

### 一键配置（推荐）

安装完 `gkit` 后，只需执行一条命令即可自动完成 Shell 配置（幂等安全，无需手动编辑配置文件）：

```bash
gkit setup --with-g
# PowerShell 可额外开启 Tab 方向键交互式菜单补全：
gkit setup --shell powershell --with-g --menu-tab
# 仅预览将要写入的内容（不修改磁盘）：
gkit setup --with-g --print
```

完成后重启终端即可生效。`gkit setup` 会自动识别 Bash、Zsh 或 PowerShell，生成静态缓存初始化脚本（新终端启动时零进程拉起、毫秒级就绪），并在 `~/.bashrc`、`~/.zshrc` 或 `$PROFILE` 中写入受围栏保护的引入片段。

### 手动集成（可选）

`gkit init <shell>` 基于同一份命令注册表生成补全脚本及 `gXxxx` 小驼峰兼容包装器：

- 默认启用两字母缩写 `gk` 与小驼峰命令（`gNew`、`gMerge`、`gLog` 等）；传入 `--no-camel` 可关闭小驼峰命令。
- 单字母 `g` 需显式通过 `--with-g` 启用，绝不会静默覆盖你原有的 `g` 命令。

### Bash / Windows Git Bash（`~/.bashrc`）

```bash
eval "$(gkit init bash)"
# 如需同时启用单字母 `g`：
eval "$(gkit init bash --with-g)"
```

在 Windows Git Bash 下，多个候选项会弹出原地编号/方向键菜单；选中某项后仅回填命令行（再次按回车执行，空回车取消）。

### Zsh（`~/.zshrc`）

```zsh
eval "$(gkit init zsh)"
# 如需同时启用单字母 `g`：
eval "$(gkit init zsh --with-g)"
```

### PowerShell（`$PROFILE`）

```powershell
gkit init powershell | Out-String | Invoke-Expression
# 如需同时启用单字母 `g`：
gkit init powershell --with-g | Out-String | Invoke-Expression
```

### Windows CMD

所有核心命令均可直接运行（`gkit new`、`gkit change`、`gkit merge` 等），输入 `gkit menu` 可在 CMD 中打开交互式命令选择器。

- 可选 `doskey` 宏定义：
  ```bat
  gkit init cmd --with-g > %USERPROFILE%\gkit-doskey.cmd
  call %USERPROFILE%\gkit-doskey.cmd
  ```
- 可选搭配 [Clink](https://chrisant996.github.io/clink/) 获得完整 Tab 补全：
  ```bat
  gkit init clink --with-g > %LOCALAPPDATA%\clink\gkit.lua
  ```

---

## 命令速查与参数流向

| 子命令 | 小驼峰别名 | 功能说明 | 附加参数流向 |
|---|---|---|---|
| `gkit current` | `gCurrent` | 输出当前分支名到 `stdout`；处于 detached HEAD 时返回非零退出码。 | 无参数（`stdout` 仅输出分支名）。 |
| `gkit branch [args...]` | `gBranch` | 查看或管理分支（透传 `git branch`）。 | 所有参数原样透传给 `git branch`。 |
| `gkit base` | `gBase` | 输出 `branch.<current>.base`，缺失时从 `HEAD` reflog 推断；未知时返回非零退出码。 | 无参数（`stdout` 仅输出基线分支名）。 |
| `gkit latest [prefix] [flags]` | `gLatest` | 实时探测并按语义版本号排序查询最新版本分支（`release/*`、`dev/v*` 等），支持多轨道标记与仓库级 `.gkit.json`。 | 可选轨道前缀（如 `dev`、`release`）；`-q` 仅输出最新分支名到 `stdout`；`new`/`change`/`merge` 支持 `@latest` 与 `@latest:<prefix>`。 |
| `gkit new <branch> [base] [--offline]` | `gNew` | 确认并创建分支、记录基线、自动归档单条本地引用路径冲突至 `archive/<old>`，并可选推送。 | 仅读取 `<branch>`、可选 `[base]`（支持 `@latest`）与 `--offline`（跳过 `origin` 检查与推送）。 |
| `gkit change [branch]` | `gChange` | 切换本地分支、自动跟踪 `origin` 远端分支、无参打开本地分支交互选择器，或将 `-b` 转交 `new`。 | `-b` 将后续参数转交给 `new`。 |
| `gkit local <branch>` | `gLocal` | 基于当前 `HEAD` 创建并切换本地分支，不访问 `origin`。 | 仅读取 `<branch>`。 |
| `gkit del [branch]` | `gDel` | 删除本地分支（无参打开选择器，支持 `-D` 强删兜底），并可选删除 `origin/<branch>`。 | 分支名可选；强删或删远端分支前均会二次确认。 |
| `gkit clean [--force\|-D]` | `gClean` | 修剪 `origin` 引用并在确认后批量清理已合入或远端已删（`[gone]`）的本地分支。 | 自动保护当前分支及 `main`/`master`/`develop`；`--force`/`-D` 启用强删。 |
| `gkit merge [branch] [--rebase]` | `gMerge` | 拉取 `origin/<branch>`（默认取 `gkit base`）并合并或变基 `FETCH_HEAD`。 | 支持可选分支名与 `--rebase`；拉取与合并参数固定。 |
| `gkit update [pull args...]` | `gUpdate` | 先执行 `git fetch origin`，再执行 `git pull`。 | 附加参数**仅**透传给第 2 步 `git pull`。 |
| `gkit status [args...]` | `gStatus` | 查看工作区状态（透传 `git status`）。 | 所有参数原样透传给 `git status`。 |
| `gkit diff [args...]` | `gDiff` | 查看工作区或暂存区差异（透传 `git diff`）。 | 所有参数原样透传给 `git diff`。 |
| `gkit stage <path...>` | `gStage` | 暂存文件变更（透传 `git add`）。 | 至少需要一个路径或参数；原样透传给 `git add`。 |
| `gkit commit <msg>` | `gCommit` | 提交已暂存变更（等价 `git commit -m <msg>`）。 | 首参非 `-` 时映射为 `-m <msg>`；`-` 开头参数原样透传。 |
| `gkit save <msg> [--push\|-p]` | `gSave` | 一键暂存全部变更（`git add -A`）、提交，并可选 `--push`/`-p` 衔接智能推送。 | 提交说明 + 可选 `--push`/`-p`。 |
| `gkit stash [args...]` | `gStash` | 贮藏或恢复工作区变更（透传 `git stash`）。 | 所有参数原样透传给 `git stash`。 |
| `gkit last [args...]` | `gLast` | 查看最近一次提交及文件改动统计（`git log -1 --stat`）。 | 附加参数追加到 `git log -1 --stat`。 |
| `gkit log [author] [count]` | `gLog` | 按作者查看当前分支提交记录（默认 10 条）；单个数字参数表示默认作者条数。 | 默认作者优先级：`GKIT_LOG_AUTHOR` > `git config gkit.log.author` > `user.name` > `user.email`。 |
| `gkit pick <args...>` | `gPick` | 封装 `git cherry-pick`；首参 `-c`/`-a`/`-q` 快捷映射为 `--continue`/`--abort`/`--quit`。 | 其余参数原样透传给 `git cherry-pick`。 |
| `gkit send [args...]` | `gSend` | 原样透传给 `git push`。 | 所有参数原样透传给 `git push`。 |
| `gkit push [args...]` | `gPush` | 智能推送：已有上游直接推；若存在 `origin/<branch>` 自动关联上游；无远端分支时确认后再新建。 | 透传给 `git push`（无上游时自动补全 `origin <branch>`）。 |
| `gkit publish [args...]` | `gPublish` | 显式推送 `HEAD` 到 `origin` 并设置上游跟踪。 | 附加参数追加到 `git push -u origin HEAD`。 |
| `gkit force [args...]` | `gForce` | 使用 `--force-with-lease` 执行安全强推。 | 附加参数追加到 `git push --force-with-lease`。 |
| `gkit graph [count]` | `gGraph` | 以紧凑分支图查看全引用提交历史（默认 10 条）。 | 首参指定展示条数。 |
| `gkit undo` | `gUndo` | 软回退最近一次提交并保留暂存区改动（`git reset --soft HEAD~1`）。 | 无参数。 |
| `gkit copy` | `gCopy` | 复制当前分支名到系统剪贴板（不带尾部换行）。 | 无参数。 |
| `gkit path` | `gPath` | 输出当前工作目录原生路径并复制到系统剪贴板（不带尾部换行）。 | 无参数（`stdout` 输出原生 OS 路径）。 |
| `gkit list` | `gList` | 展示全部命令目录、兼容别名、参数流向与使用示例。 | 无参数。 |
| `gkit menu` | `gMenu` | 打开交互式命令菜单（适合 CMD 或任意终端）。 | 无参数。 |
| `gkit show [commit]` | `gShow` | 查看某次提交的变更文件清单与代码改动概览（无参交互点选提交）。 | `--files` 仅看文件清单，`--full` 看完整 diff，附加路径仅看指定文件。 |
| `gkit upgrade [--check]` | `gUpgrade` | 检查或自更新 `gkit`（含 SHA256 校验与自动刷新 Shell 缓存）。 | 包管理器托管安装时自动提示对应原生升级命令。 |
| `gkit cmd <subcmd>` | `gCmd` | 管理用户自定义命令（`list`、`path`、`init`、`add`、`remove`）。 | 读写用户级 `commands.json`（支持 `GKIT_CONFIG_DIR` 覆盖）。 |
| `gkit doctor` | `gDoctor` | 体检自定义命令冲突、`PATH` 多版本副本、插件与 Shell 静态缓存版本新鲜度。 | 若存在配置错误返回非零退出码。 |

---

## 常用示例

```bash
# 基于 main 创建特性分支，自动记录基线并可选推送
gkit new feature/alex/billing-v2 main

# 使用 rebase 将当前分支与记录的基线分支同步
gkit merge --rebase

# 先 fetch origin，再仅以 fast-forward 方式 pull
gkit update --ff-only --verbose

# 查看自己在当前分支的最近 5 条提交
gkit log 5

# 查看某次提交的文件清单与代码改动概览（不传 hash 则弹出交互式提交选择器）
gkit show a1b2c3d
gkit show a1b2c3d --files
gkit show a1b2c3d README.md

# 查看 maya 在当前分支的最近 8 条提交
gkit log maya 8

# 继续进行中的 cherry-pick
gkit pick -c
```

## 从旧版 Bash 函数平滑迁移

如果你此前在个人 `~/.bashrc` 中使用过 `gNew` / `gMerge` / `gLog` 等自定义函数：

1. `.git/config` 中已有的 `branch.<name>.base` 记录会被自动读取，无需任何数据迁移。
2. 在 `~/.bashrc` 中添加 `eval "$(gkit init bash)"`（或直接运行 `gkit setup`），即可无缝沿用 `gNew`、`gMerge`、`gChange`、`gLog`、`gPush` 等命令。
3. 可选：如果不希望默认使用 `git config user.name` 作为 `gkit log` 的作者过滤条件，可单独配置：
   ```bash
   git config --global gkit.log.author "Alex Rivera"
   ```

## 版本分支自动发现与 `@latest` 联动（`v0.3.0`）

在拥有大量个人分支与版本分支（如 `release/v3.11.0`、`dev/v3.12.0`、`feature/alex/...`、`bugfix/maya/...`）的企业团队仓库中，`gkit latest`（`gLatest`）通过 `git ls-remote` 实时无副作用探测远端分支，按自然版本号（SemVer）排序并自动过滤个人/临时分支：

```bash
# 展示 Top 5 版本分支（含最新版本、多轨道最新与最近活跃提示）
gkit latest

# 按轨道过滤（dev / release），或加 -q 仅输出最新分支名供脚本复用
gkit latest dev
gkit latest release -q

# 直接在 new / change / merge 中使用 @latest 或 @latest:<prefix>
gkit new feature/alex/billing-v2 @latest
gkit change @latest:release
gkit merge @latest:dev
```

团队可在仓库根目录提交可选的 `.gkit.json` 共享匹配规则：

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

## 自定义命令、受控覆盖与插件扩展（`v0.2.0`）

无需修改 Go 源码，即可通过用户级 `commands.json`（可用 `gkit cmd path` 查看路径）或 `PATH` 中的外部可执行文件 `gkit-<name>` 扩展 `gkit`：

```bash
# 初始化 starter commands.json 并添加自定义命令
gkit cmd init
gkit cmd add sync --summary "拉取并同步基线分支" -- gkit update

# 显式覆盖内置命令（随时可通过 --builtin 临时绕过）
gkit cmd add status --override --summary "精简状态" -- gkit --builtin status -sb
gkit --builtin status

# 体检配置冲突、已发现的 PATH 插件与 Shell 缓存新鲜度
gkit doctor
gkit setup --with-g
```

- **安全与优先级机制**：受保护的元命令（`setup`、`init`、`complete`、`help`、`version`、`list`、`menu`、`cmd`、`doctor`）禁止覆盖；覆盖内置命令必须显式声明 `"override": true`；自动生成的别名若与常见系统/Shell 命令（如 `grep`、`git`、`go` 等）冲突会自动跳过；通过 `GKIT_CALL_STACK` 阻止递归死循环。

## 语言设置 / Bilingual UI（`zh` / `en`）

`gkit` 会自动检测操作系统与 Shell 语言（macOS/Linux 读取 `LC_ALL` / `LANG`，Windows 调用 `GetUserDefaultLocaleName`），零依赖自动切换中英文界面。

```bash
# 临时或写入 Shell 配置文件持久覆盖语言：
export GKIT_LANG=zh   # 中文（英文系统 macOS/Linux 可写入 ~/.zshrc）
export GKIT_LANG=en   # English

# 切换语言后重新生成静态缓存，以刷新补全描述语言：
gkit setup --with-g
```

## 文档、治理与社区

- **项目官网**：[https://haoyinag.github.io/gkit/](https://haoyinag.github.io/gkit/)（源码见 [docs/index.html](./docs/index.html)）
- **架构与工作流说明**：[docs/WORKFLOW.md](./docs/WORKFLOW.md)
- **演进路线图**：[docs/ROADMAP.md](./docs/ROADMAP.md)
- **验收清单**：[docs/ACCEPTANCE.md](./docs/ACCEPTANCE.md)
- **变更日志**：[CHANGELOG.md](./CHANGELOG.md) · **发版指南**：[docs/RELEASING.md](./docs/RELEASING.md)
- **安全与隐私策略**：[SECURITY.md](./SECURITY.md) · **社区行为准则**：[CODE_OF_CONDUCT.md](./CODE_OF_CONDUCT.md)
- **贡献指南**：[CONTRIBUTING.md](./CONTRIBUTING.md) · **Agent 与协作者规范**：[AGENTS.md](./AGENTS.md)

## 开源协议

MIT 协议（详见 [LICENSE](./LICENSE)）。
