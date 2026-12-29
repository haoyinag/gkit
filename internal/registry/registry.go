package registry

import (
	"strings"

	"github.com/haoyinag/gkit/internal/i18n"
)

// Category groups commands for display in list/help output.
type Category string

const (
	CategoryBranch  Category = "Branch"
	CategorySync    Category = "Sync & Merge"
	CategoryHistory Category = "History & Utility"
	CategoryShell   Category = "Shell & Meta"
	CategoryCustom  Category = "Custom & Plugins"
)

// CommandSource indicates where a command definition originates.
type CommandSource string

const (
	SourceBuiltin  CommandSource = "builtin"
	SourceCustom   CommandSource = "custom"
	SourceOverride CommandSource = "override"
	SourcePlugin   CommandSource = "plugin"
)

// CategoryLabel returns the localized display title for a command category.
func CategoryLabel(cat Category) string {
	switch cat {
	case CategoryBranch:
		return i18n.T("Branch", "分支管理")
	case CategorySync:
		return i18n.T("Sync & Merge", "同步与提交")
	case CategoryHistory:
		return i18n.T("History & Utility", "历史与工具")
	case CategoryShell:
		return i18n.T("Shell & Meta", "Shell 集成与元命令")
	case CategoryCustom:
		return i18n.T("Custom & Plugins", "自定义与插件")
	default:
		return string(cat)
	}
}

// CommandSpec is the single source of truth for help, `gkit list`, shell compat aliases, and completion.
type CommandSpec struct {
	Name             string
	CamelAlias       string
	Category         Category
	Usage            string
	Summary          string
	SummaryZH        string
	ArgRouting       string
	ArgRoutingZH     string
	Example          string
	CompleteBranches bool
	Source           CommandSource
}

// LocalizedSummary returns the Chinese or English summary based on active locale.
func (s CommandSpec) LocalizedSummary() string {
	if s.SummaryZH != "" {
		return i18n.T(s.Summary, s.SummaryZH)
	}
	return s.Summary
}

// LocalizedArgRouting returns the Chinese or English argument routing note based on active locale.
func (s CommandSpec) LocalizedArgRouting() string {
	if s.ArgRoutingZH != "" {
		return i18n.T(s.ArgRouting, s.ArgRoutingZH)
	}
	return s.ArgRouting
}

// Commands defines all subcommands in canonical order.
var Commands = []CommandSpec{
	{
		Name:         "current",
		CamelAlias:   "gCurrent",
		Category:     CategoryBranch,
		Usage:        "gkit current",
		Summary:      "Print the current branch name cleanly to stdout",
		SummaryZH:    "输出当前分支名（纯净 stdout，便于脚本复用）",
		ArgRouting:   "No arguments; stdout outputs only the branch name.",
		ArgRoutingZH: "无参数；stdout 仅输出分支名。",
		Example:      "gkit current",
	},
	{
		Name:         "branch",
		CamelAlias:   "gBranch",
		Category:     CategoryBranch,
		Usage:        "gkit branch [branch args...]",
		Summary:      "List or manage branches (wraps git branch)",
		SummaryZH:    "查看或管理分支（透传 git branch）",
		ArgRouting:   "All arguments pass verbatim to git branch.",
		ArgRoutingZH: "所有参数原样透传给 git branch。",
		Example:      "gkit branch -vv",
	},
	{
		Name:             "base",
		CamelAlias:       "gBase",
		Category:         CategoryBranch,
		Usage:            "gkit base [--set <branch>]",
		Summary:          "Print or record the exact base branch of HEAD (no unsafe HEAD reflog guessing)",
		SummaryZH:        "查询或记录当前分支的精确基线分支（支持 --set，不做不可靠的 HEAD reflog 猜测）",
		ArgRouting:       "No args prints only the base branch to stdout; --set <branch> validates and records branch.<cur>.base.",
		ArgRoutingZH:     "无参数时仅向 stdout 输出基线分支名；--set <分支> 校验并写入 branch.<当前分支>.base。",
		Example:          "gkit base --set release/v1.0",
		CompleteBranches: true,
	},
	{
		Name:         "latest",
		CamelAlias:   "gLatest",
		Category:     CategoryBranch,
		Usage:        "gkit latest [prefix] [-q|--name] [-n N|--all] [--local] [--fetch] [--by semver|time] [--pattern P]",
		Summary:      "Discover the latest version/release branches (semver-sorted, supports .gkit.json)",
		SummaryZH:    "查询最新版本分支（语义版本排序，支持 release/dev 过滤与 .gkit.json）",
		ArgRouting:   "Optional prefix (e.g. dev, release); -q prints only the top branch name to stdout.",
		ArgRoutingZH: "可选轨道前缀（如 dev、release）；-q 仅输出最新分支名到 stdout。",
		Example:      "gkit latest dev",
	},
	{
		Name:             "new",
		CamelAlias:       "gNew",
		Category:         CategoryBranch,
		Usage:            "gkit new <new-branch> [base] [--offline]",
		Summary:          "Create and switch to a branch, record base, handle ref-path conflict, optionally push",
		SummaryZH:        "创建并切换分支、记录基线、处理路径冲突并可选推送",
		ArgRouting:       "Reads <new-branch>, optional [base], and --offline (skips origin check/push); git options are not forwarded.",
		ArgRoutingZH:     "读取 <新分支>、可选 [基线分支] 与 --offline（跳过远端检查与推送）；不透传 git 参数。",
		Example:          "gkit new feature/alex/task-v1 main",
		CompleteBranches: true,
	},
	{
		Name:             "change",
		CamelAlias:       "gChange",
		Category:         CategoryBranch,
		Usage:            "gkit change [branch] | gkit change -b <new-branch> [base]",
		Summary:          "Switch local branch, track from origin, open interactive picker, or delegate -b to new",
		SummaryZH:        "切换本地/远端分支，无参打开交互选择器，-b 转交 new 创建",
		ArgRouting:       "No args opens local branch picker; -b forwards remaining args to new.",
		ArgRoutingZH:     "无参打开本地分支选择器；-b 将后续参数转交给 new。",
		Example:          "gkit change feature/alex/task-v1",
		CompleteBranches: true,
	},
	{
		Name:         "local",
		CamelAlias:   "gLocal",
		Category:     CategoryBranch,
		Usage:        "gkit local <new-branch>",
		Summary:      "Create and switch to a local branch from current HEAD without touching origin",
		SummaryZH:    "基于当前 HEAD 创建并切换本地分支（不触碰远端）",
		ArgRouting:   "Reads only <new-branch> and passes it to git checkout -b.",
		ArgRoutingZH: "仅读取 <新分支> 并执行 git checkout -b。",
		Example:      "gkit local experiment/quick-check",
	},
	{
		Name:             "del",
		CamelAlias:       "gDel",
		Category:         CategoryBranch,
		Usage:            "gkit del [branch]",
		Summary:          "Delete a local branch (with picker & -D fallback) and optionally delete origin/<branch>",
		SummaryZH:        "删除本地分支（无参可交互选择、支持 -D 兜底）并可选删远端分支",
		ArgRouting:       "No args opens local branch picker; asks before force-delete or remote deletion.",
		ArgRoutingZH:     "无参打开分支选择器；强删或删除远端分支前均二次确认。",
		Example:          "gkit del feature/alex/old-task",
		CompleteBranches: true,
	},
	{
		Name:         "clean",
		CamelAlias:   "gClean",
		Category:     CategoryBranch,
		Usage:        "gkit clean [--force|-D]",
		Summary:      "Prune origin and safely delete merged or [gone] local branches after confirmation",
		SummaryZH:    "修剪远端引用并确认清理已合入或远端已删（[gone]）的本地分支",
		ArgRouting:   "Protects current/main/master/develop; pass --force/-D to force-delete squash-merged [gone] branches.",
		ArgRoutingZH: "默认保护当前分支及 main/master/develop；加 --force/-D 可强删 squash 合入的 [gone] 分支。",
		Example:      "gkit clean",
	},
	{
		Name:         "copy",
		CamelAlias:   "gCopy",
		Category:     CategoryBranch,
		Usage:        "gkit copy",
		Summary:      "Copy the current branch name to the system clipboard",
		SummaryZH:    "复制当前分支名到系统剪贴板",
		ArgRouting:   "No arguments; copies current branch without trailing newline.",
		ArgRoutingZH: "无参数；复制分支名且不带尾部换行。",
		Example:      "gkit copy",
	},
	{
		Name:         "path",
		CamelAlias:   "gPath",
		Category:     CategoryHistory,
		Usage:        "gkit path",
		Summary:      "Print and copy the current working directory path to the system clipboard",
		SummaryZH:    "输出当前工作目录原生路径并复制到剪贴板",
		ArgRouting:   "No arguments; stdout outputs native OS path and copies it without trailing newline.",
		ArgRoutingZH: "无参数；stdout 输出原生路径且复制时不带尾部换行。",
		Example:      "gkit path",
	},
	{
		Name:             "merge",
		CamelAlias:       "gMerge",
		Category:         CategorySync,
		Usage:            "gkit merge [branch] [--rebase]",
		Summary:          "Fetch origin branch (defaults to base) and merge or rebase FETCH_HEAD",
		SummaryZH:        "拉取远端分支（默认取基线分支）并执行 merge 或 --rebase",
		ArgRouting:       "Accepts optional branch and --rebase; fetch/merge flags are fixed.",
		ArgRoutingZH:     "支持可选分支名与 --rebase；拉取与合并参数固定。",
		Example:          "gkit merge --rebase",
		CompleteBranches: true,
	},
	{
		Name:         "update",
		CamelAlias:   "gUpdate",
		Category:     CategorySync,
		Usage:        "gkit update [pull args...]",
		Summary:      "Run git fetch origin first, then git pull with extra args",
		SummaryZH:    "先执行 git fetch origin，再拉取当前分支更新",
		ArgRouting:   "Extra arguments are forwarded ONLY to step 2 (git pull); step 1 is fixed git fetch origin.",
		ArgRoutingZH: "附加参数仅透传给第 2 步 git pull；第 1 步固定执行 git fetch origin。",
		Example:      "gkit update --ff-only --verbose",
	},
	{
		Name:         "pick",
		CamelAlias:   "gPick",
		Category:     CategorySync,
		Usage:        "gkit pick <commit|args...> | -c | -a | -q",
		Summary:      "Wrap git cherry-pick with -c/--continue, -a/--abort, -q/--quit shortcuts",
		SummaryZH:    "封装 git cherry-pick，支持 -c/-a/-q 快捷续行/中止/退出",
		ArgRouting:   "First arg -c/-a/-q maps to --continue/--abort/--quit; all other args pass verbatim to git cherry-pick.",
		ArgRoutingZH: "首参 -c/-a/-q 映射为 --continue/--abort/--quit；其余参数原样透传给 git cherry-pick。",
		Example:      "gkit pick -x a1b2c3d",
	},
	{
		Name:         "send",
		CamelAlias:   "gSend",
		Category:     CategorySync,
		Usage:        "gkit send [push args...]",
		Summary:      "Pass arguments verbatim to git push",
		SummaryZH:    "将参数原样透传给 git push",
		ArgRouting:   "All arguments pass verbatim to git push.",
		ArgRoutingZH: "所有参数原样透传给 git push。",
		Example:      "gkit send --dry-run",
	},
	{
		Name:         "push",
		CamelAlias:   "gPush",
		Category:     CategorySync,
		Usage:        "gkit push [push args...]",
		Summary:      "Smart push; sets upstream automatically or asks before creating a new origin branch",
		SummaryZH:    "智能推送：自动关联已有上游，或确认后新建远端分支",
		ArgRouting:   "Args pass to git push; when no upstream exists, origin and current branch are pre-filled.",
		ArgRoutingZH: "附加参数传给 git push；无上游时自动补全 origin 与当前分支。",
		Example:      "gkit push --dry-run",
	},
	{
		Name:         "publish",
		CamelAlias:   "gPublish",
		Category:     CategorySync,
		Usage:        "gkit publish [push args...]",
		Summary:      "Explicitly push HEAD to origin and set upstream",
		SummaryZH:    "显式推送 HEAD 到 origin 并设置上游跟踪",
		ArgRouting:   "Extra arguments append to git push -u origin HEAD.",
		ArgRoutingZH: "附加参数追加到 git push -u origin HEAD。",
		Example:      "gkit publish --dry-run",
	},
	{
		Name:         "force",
		CamelAlias:   "gForce",
		Category:     CategorySync,
		Usage:        "gkit force [-y|--yes] [push args...]",
		Summary:      "Push with --force-with-lease safety (always confirms branch; warns on protected branches)",
		SummaryZH:    "安全强推（--force-with-lease，默认二次确认当前分支，主干/版本分支强警告）",
		ArgRouting:   "Prompts before pushing unless -y/--yes is passed; remaining args append to git push --force-with-lease.",
		ArgRoutingZH: "默认确认当前分支名（传 -y/--yes 跳过）；其余参数追加到 git push --force-with-lease。",
		Example:      "gkit force",
	},
	{
		Name:         "status",
		CamelAlias:   "gStatus",
		Category:     CategoryHistory,
		Usage:        "gkit status [status args...]",
		Summary:      "Show working tree status (wraps git status)",
		SummaryZH:    "查看工作区状态（透传 git status）",
		ArgRouting:   "All arguments pass verbatim to git status.",
		ArgRoutingZH: "所有参数原样透传给 git status。",
		Example:      "gkit status -sb",
	},
	{
		Name:         "diff",
		CamelAlias:   "gDiff",
		Category:     CategoryHistory,
		Usage:        "gkit diff [diff args...]",
		Summary:      "Show unstaged or staged changes (wraps git diff)",
		SummaryZH:    "查看工作区或暂存区差异（透传 git diff）",
		ArgRouting:   "All arguments pass verbatim to git diff.",
		ArgRoutingZH: "所有参数原样透传给 git diff。",
		Example:      "gkit diff --stat",
	},
	{
		Name:         "stage",
		CamelAlias:   "gStage",
		Category:     CategorySync,
		Usage:        "gkit stage <path...|add args...>",
		Summary:      "Stage files for the next commit (wraps git add)",
		SummaryZH:    "暂存文件变更（透传 git add）",
		ArgRouting:   "Requires at least one path or flag; passes arguments verbatim to git add.",
		ArgRoutingZH: "至少需要一个路径或参数；原样透传给 git add。",
		Example:      "gkit stage .",
	},
	{
		Name:         "commit",
		CamelAlias:   "gCommit",
		Category:     CategorySync,
		Usage:        "gkit commit <message> [commit args...] | gkit commit <flags...>",
		Summary:      "Commit staged changes (shorthand for git commit -m <message>)",
		SummaryZH:    "提交已暂存变更（等价 git commit -m <消息>）",
		ArgRouting:   "First non-flag arg is passed as -m <message>; leading flags pass verbatim to git commit.",
		ArgRoutingZH: "首参非 - 时自动映射为 -m <消息>；- 开头参数原样透传给 git commit。",
		Example:      "gkit commit \"feat: add status shortcut\"",
	},
	{
		Name:         "save",
		CamelAlias:   "gSave",
		Category:     CategorySync,
		Usage:        "gkit save <message> [--push|-p]",
		Summary:      "Stage all changes, commit with message, and optionally smart-push",
		SummaryZH:    "一键暂存全部变更并提交，可选 --push/-p 顺带智能推送",
		ArgRouting:   "Runs git add -A + git commit -m <message>; pass --push/-p to also run gkit push.",
		ArgRoutingZH: "依次执行 git add -A 与 git commit -m <消息>；加 --push/-p 衔接智能推送。",
		Example:      "gkit save \"feat: add branch cleanup\" --push",
	},
	{
		Name:         "stash",
		CamelAlias:   "gStash",
		Category:     CategorySync,
		Usage:        "gkit stash [stash args...]",
		Summary:      "Save or restore working tree changes (wraps git stash)",
		SummaryZH:    "贮藏或恢复工作区变更（透传 git stash）",
		ArgRouting:   "All arguments pass verbatim to git stash.",
		ArgRoutingZH: "所有参数原样透传给 git stash。",
		Example:      "gkit stash list",
	},
	{
		Name:         "last",
		CamelAlias:   "gLast",
		Category:     CategoryHistory,
		Usage:        "gkit last [log args...]",
		Summary:      "Show the latest commit with changed file stats (git log -1 --stat)",
		SummaryZH:    "查看最近一次提交及文件改动统计（git log -1 --stat）",
		ArgRouting:   "Extra arguments append to git log -1 --stat.",
		ArgRoutingZH: "附加参数追加到 git log -1 --stat。",
		Example:      "gkit last",
	},
	{
		Name:         "log",
		CamelAlias:   "gLog",
		Category:     CategoryHistory,
		Usage:        "gkit log [-a|--all|all] [author] [count]",
		Summary:      "Show commits (defaults to your own; use -a/all for everyone or <name> for a teammate)",
		SummaryZH:    "查看当前分支提交记录（默认看自己；-a/all 看全员，<姓名> 看指定成员）",
		ArgRouting:   "Defaults to your commits; pass -a/all [count] for all authors, or <author> [count] for one teammate.",
		ArgRoutingZH: "默认过滤自己提交；-a 或 all [条数] 查看全员，<成员> [条数] 查看指定成员。",
		Example:      "gkit log -a 15",
	},
	{
		Name:         "show",
		CamelAlias:   "gShow",
		Category:     CategoryHistory,
		Usage:        "gkit show [commit] [--files|--full] [-n count] [-- <path...>]",
		Summary:      "Inspect a commit's changed file list and compact code diff (interactive picker if omitted)",
		SummaryZH:    "查看某次提交的文件清单与代码改动概览（无参交互点选提交）",
		ArgRouting:   "No commit opens recent commit picker; --files shows only file list, --full shows complete diff, extra paths filter files.",
		ArgRoutingZH: "不传 commit 打开最近提交选择器；--files 仅看文件清单，--full 看完整 diff，附加路径仅看指定文件。",
		Example:      "gkit show a1b2c3d",
	},
	{
		Name:         "graph",
		CamelAlias:   "gGraph",
		Category:     CategoryHistory,
		Usage:        "gkit graph [count]",
		Summary:      "Show compact commit graph across all refs (default 10)",
		SummaryZH:    "以紧凑分支图查看全引用提交历史（默认 10 条）",
		ArgRouting:   "First argument sets max count (default 10).",
		ArgRoutingZH: "首参指定展示条数（默认 10）。",
		Example:      "gkit graph 15",
	},
	{
		Name:         "undo",
		CamelAlias:   "gUndo",
		Category:     CategoryHistory,
		Usage:        "gkit undo",
		Summary:      "Soft-reset the last commit while keeping staged changes (git reset --soft HEAD~1)",
		SummaryZH:    "软回退最近一次提交并保留暂存区改动（HEAD~1）",
		ArgRouting:   "No arguments.",
		ArgRoutingZH: "无参数。",
		Example:      "gkit undo",
	},
	{
		Name:         "list",
		CamelAlias:   "gList",
		Category:     CategoryHistory,
		Usage:        "gkit list [-v|--verbose] [--all] [filter]",
		Summary:      "Display compact command catalog (use -v for full usage/examples or pass a keyword/category)",
		SummaryZH:    "展示精简命令目录（-v 看完整用法示例，支持按分类或关键词过滤）",
		ArgRouting:   "No args shows compact catalog; -v expands usage/args/examples; optional filter matches category, name, or summary.",
		ArgRoutingZH: "无参展示紧凑目录；-v 展开用法与示例；可选参数按分类/命令名/摘要过滤。",
		Example:      "gkit list branch",
	},
	{
		Name:         "menu",
		CamelAlias:   "gMenu",
		Category:     CategoryShell,
		Usage:        "gkit menu",
		Summary:      "Open interactive command menu (useful in CMD or any terminal)",
		SummaryZH:    "打开交互式命令菜单（适合 CMD 或任意终端）",
		ArgRouting:   "No arguments; lets you pick a command interactively.",
		ArgRoutingZH: "无参数；交互选择并执行命令。",
		Example:      "gkit menu",
	},
	{
		Name:         "setup",
		CamelAlias:   "",
		Category:     CategoryShell,
		Usage:        "gkit setup [--shell bash|zsh|powershell|pwsh] [--with-g] [--no-camel] [--no-menu-tab] [--refresh] [--remove] [--all] [--print]",
		Summary:      "Configure, refresh, or remove shell profile integration and cached init scripts",
		SummaryZH:    "一键配置、刷新或移除 Shell 初始化缓存脚本（支持 pwsh / --refresh / --remove）",
		ArgRouting:   "Writes or removes the cached init script and profile hook (--refresh keeps previous flags; --remove cleans integration while preserving commands.json).",
		ArgRoutingZH: "写入或移除静态初始化脚本与配置钩子（--refresh 保留历史选项刷新缓存；--remove 清理集成且保留 commands.json）。",
		Example:      "gkit setup --with-g",
	},
	{
		Name:         "upgrade",
		CamelAlias:   "gUpgrade",
		Category:     CategoryShell,
		Usage:        "gkit upgrade [--check] [--version vX.Y.Z] [--force]",
		Summary:      "Check or self-upgrade gkit with SHA256 verification and automatic shell cache refresh",
		SummaryZH:    "检查或自更新 gkit（含 SHA256 校验、包管理器识别与自动刷新 Shell 缓存）",
		ArgRouting:   "--check inspects latest version only; package-manager installs print the native upgrade command instead of overwriting.",
		ArgRoutingZH: "--check 仅检查新版；由 Homebrew/Scoop/Winget 托管安装时提示对应包管理器升级命令，不越权覆写。",
		Example:      "gkit upgrade --check",
	},
	{
		Name:         "init",
		CamelAlias:   "",
		Category:     CategoryShell,
		Usage:        "gkit init <bash|zsh|powershell|cmd|clink> [--with-g] [--no-camel] [--no-menu-tab]",
		Summary:      "Print shell integration script for completions and optional g / gXxxx compat layer",
		SummaryZH:    "输出指定 Shell 的补全与 gk / g / gXxxx 兼容层脚本",
		ArgRouting:   "Outputs shell code to stdout for eval/Invoke-Expression.",
		ArgRoutingZH: "向 stdout 输出 Shell 初始化代码供 eval / Invoke-Expression 使用。",
		Example:      "gkit init bash --with-g",
	},
	{
		Name:         "complete",
		CamelAlias:   "",
		Category:     CategoryShell,
		Usage:        "gkit complete [--camel] [--branches] [prefix]",
		Summary:      "Output case-insensitive completion candidates (one per line)",
		SummaryZH:    "输出大小写不敏感的补全候选（每行一条）",
		ArgRouting:   "Used by shell completion hooks and scripts.",
		ArgRoutingZH: "供各 Shell 补全钩子或外部脚本调用。",
		Example:      "gkit complete --camel gbr",
	},
	{
		Name:         "cmd",
		CamelAlias:   "gCmd",
		Category:     CategoryShell,
		Usage:        "gkit cmd <list|path|init|add|remove> [args...]",
		Summary:      "Manage user-defined custom commands in commands.json",
		SummaryZH:    "管理 commands.json 中的用户自定义命令",
		ArgRouting:   "Subcommands: list, path, init, add <name> [--override] [--alias X] [--summary S] [--shell] -- <cmd...>, remove <name>.",
		ArgRoutingZH: "子命令：list、path、init、add <名> [--override] [--alias 别名] [--summary 说明] [--shell] -- <命令...>、remove <名>。",
		Example:      "gkit cmd add sync -- gkit update",
	},
	{
		Name:         "doctor",
		CamelAlias:   "gDoctor",
		Category:     CategoryShell,
		Usage:        "gkit doctor",
		Summary:      "Check custom command conflicts, discovered plugins, and shell cache freshness",
		SummaryZH:    "体检自定义命令冲突、PATH 插件与 Shell 静态缓存状态",
		ArgRouting:   "No arguments; exits non-zero if configuration errors are found.",
		ArgRoutingZH: "无参数；若存在配置错误则返回非零退出码。",
		Example:      "gkit doctor",
	},
	{
		Name:         "version",
		CamelAlias:   "",
		Category:     CategoryShell,
		Usage:        "gkit version",
		Summary:      "Print gkit version",
		SummaryZH:    "输出 gkit 版本号",
		ArgRouting:   "No arguments.",
		ArgRoutingZH: "无参数。",
		Example:      "gkit version",
	},
}

// BuiltinCommands holds an immutable copy of all built-in command specs.
var BuiltinCommands []CommandSpec

func init() {
	BuiltinCommands = make([]CommandSpec, len(Commands))
	for i := range Commands {
		Commands[i].Source = SourceBuiltin
		BuiltinCommands[i] = Commands[i]
	}
}

// ReservedMetaNames cannot be overridden by custom commands or plugins to guarantee recovery.
var ReservedMetaNames = map[string]bool{
	"setup":    true,
	"init":     true,
	"complete": true,
	"version":  true,
	"help":     true,
	"list":     true,
	"menu":     true,
	"doctor":   true,
	"cmd":      true,
	"upgrade":  true,
}

// SystemReservedAliases are common OS/shell commands that must not be shadowed on case-insensitive systems.
var SystemReservedAliases = map[string]bool{
	"git":     true,
	"grep":    true,
	"go":      true,
	"gcc":     true,
	"g++":     true,
	"gpg":     true,
	"gzip":    true,
	"gunzip":  true,
	"gdb":     true,
	"gawk":    true,
	"get":     true,
	"groups":  true,
	"gpasswd": true,
	"gmake":   true,
	"gprof":   true,
	"gs":      true,
	"gv":      true,
	"gkit":    true,
	"gk":      true,
	"g":       true,
}

// ResetCustom restores Commands back to BuiltinCommands only.
func ResetCustom() {
	Commands = make([]CommandSpec, len(BuiltinCommands))
	copy(Commands, BuiltinCommands)
}

// ApplyCustom merges validated custom overrides, custom commands, and plugins into Commands.
func ApplyCustom(extras []CommandSpec) {
	merged := make([]CommandSpec, len(BuiltinCommands))
	copy(merged, BuiltinCommands)

	indexByName := make(map[string]int, len(merged))
	for i, c := range merged {
		indexByName[strings.ToLower(c.Name)] = i
	}

	for _, ext := range extras {
		lower := strings.ToLower(ext.Name)
		if idx, exists := indexByName[lower]; exists && ext.Source == SourceOverride {
			// Preserve category/example defaults if override left them blank.
			orig := merged[idx]
			if ext.Category == "" {
				ext.Category = orig.Category
			}
			if ext.Usage == "" {
				ext.Usage = orig.Usage
			}
			if ext.Example == "" {
				ext.Example = orig.Example
			}
			merged[idx] = ext
			continue
		}
		if _, exists := indexByName[lower]; exists {
			continue
		}
		indexByName[lower] = len(merged)
		merged = append(merged, ext)
	}
	Commands = merged
}

// FindBuiltin looks up a built-in command by canonical name or camelCase alias (case-insensitive).
func FindBuiltin(name string) (CommandSpec, bool) {
	lower := strings.ToLower(name)
	for _, c := range BuiltinCommands {
		if strings.ToLower(c.Name) == lower || (c.CamelAlias != "" && strings.ToLower(c.CamelAlias) == lower) {
			return c, true
		}
	}
	return CommandSpec{}, false
}

// Find looks up an active command by canonical name or camelCase alias (case-insensitive).
func Find(name string) (CommandSpec, bool) {
	lower := strings.ToLower(name)
	for _, c := range Commands {
		if strings.ToLower(c.Name) == lower || (c.CamelAlias != "" && strings.ToLower(c.CamelAlias) == lower) {
			return c, true
		}
	}
	return CommandSpec{}, false
}

// Categories returns categories in display order.
func Categories() []Category {
	return []Category{CategoryBranch, CategorySync, CategoryHistory, CategoryShell, CategoryCustom}
}
