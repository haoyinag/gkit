package registry

import "strings"

// Category groups commands for display in list/help output.
type Category string

const (
	CategoryBranch  Category = "Branch"
	CategorySync    Category = "Sync & Merge"
	CategoryHistory Category = "History & Utility"
	CategoryShell   Category = "Shell & Meta"
)

// CommandSpec is the single source of truth for help, `gkit list`, shell compat aliases, and completion.
type CommandSpec struct {
	Name             string
	CamelAlias       string
	Category         Category
	Usage            string
	Summary          string
	ArgRouting       string
	Example          string
	CompleteBranches bool
}

// Commands defines all subcommands in canonical order.
var Commands = []CommandSpec{
	{
		Name:       "current",
		CamelAlias: "gCurrent",
		Category:   CategoryBranch,
		Usage:      "gkit current",
		Summary:    "Print the current branch name cleanly to stdout",
		ArgRouting: "No arguments; stdout outputs only the branch name.",
		Example:    "gkit current",
	},
	{
		Name:       "base",
		CamelAlias: "gBase",
		Category:   CategoryBranch,
		Usage:      "gkit base",
		Summary:    "Print the recorded or inferred base branch of HEAD",
		ArgRouting: "No arguments; stdout outputs only the branch name.",
		Example:    "gkit base",
	},
	{
		Name:             "new",
		CamelAlias:       "gNew",
		Category:         CategoryBranch,
		Usage:            "gkit new <new-branch> [base] [--offline]",
		Summary:          "Create and switch to a branch, record base, handle ref-path conflict, optionally push",
		ArgRouting:       "Reads <new-branch>, optional [base], and --offline (skips origin check/push); git options are not forwarded.",
		Example:          "gkit new feature/alex/task-v1 main",
		CompleteBranches: true,
	},
	{
		Name:             "change",
		CamelAlias:       "gChange",
		Category:         CategoryBranch,
		Usage:            "gkit change [branch] | gkit change -b <new-branch> [base]",
		Summary:          "Switch local branch, track from origin, open interactive picker, or delegate -b to new",
		ArgRouting:       "No args opens local branch picker; -b forwards remaining args to new.",
		Example:          "gkit change feature/alex/task-v1",
		CompleteBranches: true,
	},
	{
		Name:       "local",
		CamelAlias: "gLocal",
		Category:   CategoryBranch,
		Usage:      "gkit local <new-branch>",
		Summary:    "Create and switch to a local branch from current HEAD without touching origin",
		ArgRouting: "Reads only <new-branch> and passes it to git checkout -b.",
		Example:    "gkit local experiment/quick-check",
	},
	{
		Name:       "copy",
		CamelAlias: "gCopy",
		Category:   CategoryBranch,
		Usage:      "gkit copy",
		Summary:    "Copy the current branch name to the system clipboard",
		ArgRouting: "No arguments; copies current branch without trailing newline.",
		Example:    "gkit copy",
	},
	{
		Name:       "path",
		CamelAlias: "gPath",
		Category:   CategoryHistory,
		Usage:      "gkit path",
		Summary:    "Print and copy the current working directory path to the system clipboard",
		ArgRouting: "No arguments; stdout outputs native OS path and copies it without trailing newline.",
		Example:    "gkit path",
	},
	{
		Name:             "merge",
		CamelAlias:       "gMerge",
		Category:         CategorySync,
		Usage:            "gkit merge [branch] [--rebase]",
		Summary:          "Fetch origin branch (defaults to base) and merge or rebase FETCH_HEAD",
		ArgRouting:       "Accepts optional branch and --rebase; fetch/merge flags are fixed.",
		Example:          "gkit merge --rebase",
		CompleteBranches: true,
	},
	{
		Name:       "update",
		CamelAlias: "gUpdate",
		Category:   CategorySync,
		Usage:      "gkit update [pull args...]",
		Summary:    "Run git fetch origin first, then git pull with extra args",
		ArgRouting: "Extra arguments are forwarded ONLY to step 2 (git pull); step 1 is fixed git fetch origin.",
		Example:    "gkit update --ff-only --verbose",
	},
	{
		Name:       "pick",
		CamelAlias: "gPick",
		Category:   CategorySync,
		Usage:      "gkit pick <commit|args...> | -c | -a | -q",
		Summary:    "Wrap git cherry-pick with -c/--continue, -a/--abort, -q/--quit shortcuts",
		ArgRouting: "First arg -c/-a/-q maps to --continue/--abort/--quit; all other args pass verbatim to git cherry-pick.",
		Example:    "gkit pick -x a1b2c3d",
	},
	{
		Name:       "send",
		CamelAlias: "gSend",
		Category:   CategorySync,
		Usage:      "gkit send [push args...]",
		Summary:    "Pass arguments verbatim to git push",
		ArgRouting: "All arguments pass verbatim to git push.",
		Example:    "gkit send --dry-run",
	},
	{
		Name:       "push",
		CamelAlias: "gPush",
		Category:   CategorySync,
		Usage:      "gkit push [push args...]",
		Summary:    "Smart push; sets upstream automatically or asks before creating a new origin branch",
		ArgRouting: "Args pass to git push; when no upstream exists, origin and current branch are pre-filled.",
		Example:    "gkit push --dry-run",
	},
	{
		Name:       "publish",
		CamelAlias: "gPublish",
		Category:   CategorySync,
		Usage:      "gkit publish [push args...]",
		Summary:    "Explicitly push HEAD to origin and set upstream",
		ArgRouting: "Extra arguments append to git push -u origin HEAD.",
		Example:    "gkit publish --dry-run",
	},
	{
		Name:       "force",
		CamelAlias: "gForce",
		Category:   CategorySync,
		Usage:      "gkit force [push args...]",
		Summary:    "Push with --force-with-lease safety",
		ArgRouting: "Extra arguments append to git push --force-with-lease.",
		Example:    "gkit force",
	},
	{
		Name:       "log",
		CamelAlias: "gLog",
		Category:   CategoryHistory,
		Usage:      "gkit log [author] [count]",
		Summary:    "Show current branch commits matching author name/email (default 10)",
		ArgRouting: "Single numeric arg sets count for default author; otherwise [author] [count].",
		Example:    "gkit log alex 5",
	},
	{
		Name:       "graph",
		CamelAlias: "gGraph",
		Category:   CategoryHistory,
		Usage:      "gkit graph [count]",
		Summary:    "Show compact commit graph across all refs (default 10)",
		ArgRouting: "First argument sets max count (default 10).",
		Example:    "gkit graph 15",
	},
	{
		Name:       "undo",
		CamelAlias: "gUndo",
		Category:   CategoryHistory,
		Usage:      "gkit undo",
		Summary:    "Soft-reset the last commit while keeping staged changes (git reset --soft HEAD~1)",
		ArgRouting: "No arguments.",
		Example:    "gkit undo",
	},
	{
		Name:       "list",
		CamelAlias: "gList",
		Category:   CategoryHistory,
		Usage:      "gkit list",
		Summary:    "Display command catalog, compat aliases, argument routing, and examples",
		ArgRouting: "No arguments.",
		Example:    "gkit list",
	},
	{
		Name:       "menu",
		CamelAlias: "gMenu",
		Category:   CategoryShell,
		Usage:      "gkit menu",
		Summary:    "Open interactive command menu (useful in CMD or any terminal)",
		ArgRouting: "No arguments; lets you pick a command interactively.",
		Example:    "gkit menu",
	},
	{
		Name:       "setup",
		CamelAlias: "",
		Category:   CategoryShell,
		Usage:      "gkit setup [--shell bash|zsh|powershell] [--with-g] [--no-camel] [--print]",
		Summary:    "Auto-configure shell profile with a cached init script (or preview with --print)",
		ArgRouting: "Writes a static cached init script and a zero-spawn fenced hook to the shell profile (DLP-safe on Windows PowerShell).",
		Example:    "gkit setup --with-g",
	},
	{
		Name:       "init",
		CamelAlias: "",
		Category:   CategoryShell,
		Usage:      "gkit init <bash|zsh|powershell|cmd|clink> [--with-g] [--no-camel]",
		Summary:    "Print shell integration script for completions and optional g / gXxxx compat layer",
		ArgRouting: "Outputs shell code to stdout for eval/Invoke-Expression.",
		Example:    "gkit init bash --with-g",
	},
	{
		Name:       "complete",
		CamelAlias: "",
		Category:   CategoryShell,
		Usage:      "gkit complete [--camel] [--branches] [prefix]",
		Summary:    "Output case-insensitive completion candidates (one per line)",
		ArgRouting: "Used by shell completion hooks and scripts.",
		Example:    "gkit complete --camel gbr",
	},
	{
		Name:       "version",
		CamelAlias: "",
		Category:   CategoryShell,
		Usage:      "gkit version",
		Summary:    "Print gkit version",
		ArgRouting: "No arguments.",
		Example:    "gkit version",
	},
}

// Find looks up a command by canonical name or camelCase alias (case-insensitive).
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
	return []Category{CategoryBranch, CategorySync, CategoryHistory, CategoryShell}
}
