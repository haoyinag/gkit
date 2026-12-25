package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/haoyinag/gkit/internal/gitx"
	"github.com/haoyinag/gkit/internal/i18n"
	"github.com/haoyinag/gkit/internal/registry"
)

// Status implements `gkit status [status args...]`.
func Status(ctx *Context, args []string) int {
	gitArgs := append([]string{"status"}, args...)
	if err := ctx.Git.RunStreaming(gitArgs...); err != nil {
		return gitx.ExitCode(err)
	}
	return 0
}

// Branch implements `gkit branch [branch args...]`.
func Branch(ctx *Context, args []string) int {
	gitArgs := append([]string{"branch"}, args...)
	if err := ctx.Git.RunStreaming(gitArgs...); err != nil {
		return gitx.ExitCode(err)
	}
	return 0
}

// Diff implements `gkit diff [diff args...]`.
func Diff(ctx *Context, args []string) int {
	gitArgs := append([]string{"diff"}, args...)
	if err := ctx.Git.RunStreaming(gitArgs...); err != nil {
		return gitx.ExitCode(err)
	}
	return 0
}

// Stage implements `gkit stage <path...|add args...>`.
func Stage(ctx *Context, args []string) int {
	if len(args) == 0 {
		ctx.PrintUsage("stage")
		return 1
	}
	gitArgs := append([]string{"add"}, args...)
	if err := ctx.Git.RunStreaming(gitArgs...); err != nil {
		return gitx.ExitCode(err)
	}
	return 0
}

// Commit implements `gkit commit <message> [commit args...]` or `gkit commit <flags...>`.
func Commit(ctx *Context, args []string) int {
	if len(args) == 0 {
		ctx.PrintUsage("commit")
		return 1
	}
	var gitArgs []string
	if strings.HasPrefix(args[0], "-") {
		gitArgs = append([]string{"commit"}, args...)
	} else {
		gitArgs = append([]string{"commit", "-m", args[0]}, args[1:]...)
	}
	if err := ctx.Git.RunStreaming(gitArgs...); err != nil {
		return gitx.ExitCode(err)
	}
	return 0
}

// Stash implements `gkit stash [stash args...]`.
func Stash(ctx *Context, args []string) int {
	gitArgs := append([]string{"stash"}, args...)
	if err := ctx.Git.RunStreaming(gitArgs...); err != nil {
		return gitx.ExitCode(err)
	}
	return 0
}

// Last implements `gkit last [log args...]`.
func Last(ctx *Context, args []string) int {
	gitArgs := append([]string{"log", "-1", "--stat"}, args...)
	if err := ctx.Git.RunStreaming(gitArgs...); err != nil {
		return gitx.ExitCode(err)
	}
	return 0
}

// Log implements `gkit log [-a|--all|all] [author] [count]`.
// Defaults to current user's commits; pass `-a`/`--all`/`all` for all authors, or `<member> [count]` for a specific contributor.
func Log(ctx *Context, args []string) int {
	allAuthors := false
	var positional []string
	for _, arg := range args {
		switch arg {
		case "-a", "--all":
			allAuthors = true
		default:
			if strings.HasPrefix(arg, "-") {
				ctx.UI.Error("%s", i18n.Tf("Unknown flag %q for log (supported: -a, --all).", "log 未知参数 %q（支持：-a、--all）。", arg))
				return 1
			}
			positional = append(positional, arg)
		}
	}

	author := ""
	count := 10
	explicitAuthor := false

	switch len(positional) {
	case 0:
		if !allAuthors {
			author = defaultLogAuthor(ctx)
		}
	case 1:
		if strings.EqualFold(positional[0], "all") {
			allAuthors = true
		} else if n, err := parsePositiveInt(positional[0]); err == nil {
			count = n
			if !allAuthors {
				author = defaultLogAuthor(ctx)
			}
		} else {
			author = positional[0]
			explicitAuthor = true
			allAuthors = false
		}
	case 2:
		if strings.EqualFold(positional[0], "all") {
			allAuthors = true
		} else {
			author = positional[0]
			explicitAuthor = true
			allAuthors = false
		}
		n, err := parsePositiveInt(positional[1])
		if err != nil {
			ctx.UI.Info("Usage: gkit log [-a|all] [count] or gkit log <author> [count]")
			return 1
		}
		count = n
	default:
		ctx.UI.Info("Usage: gkit log [-a|all] [count] or gkit log <author> [count]")
		return 1
	}

	if !allAuthors && strings.TrimSpace(author) == "" {
		ctx.UI.Error("Default author is not configured. Pass an author, use `-a` for all authors, or set git user.name / gkit.log.author.")
		return 1
	}

	if allAuthors {
		ctx.UI.Info("%s", i18n.Tf("Showing latest %d commit(s) by all authors.", "正在查看全部成员的最近 %d 条提交。", count))
	} else if explicitAuthor {
		ctx.UI.Info("%s", i18n.Tf("Showing latest %d commit(s) by %s.", "正在查看成员 %s 的最近 %d 条提交。", count, author))
	} else {
		ctx.UI.Info("%s", i18n.Tf("Showing your latest %d commit(s) (%s). Use `gkit log -a` for all authors or `gkit log <name>` for a teammate.", "默认仅显示你的最近 %d 条提交（%s）；看全员用 `gkit log -a`，看某成员用 `gkit log <姓名>`。", count, author))
	}

	format := "%h %ad %an %s"
	colorFlag := "--no-color"
	if ctx.UI.ColorOut {
		format = "%C(yellow)%h%C(reset) %C(cyan)%ad%C(reset) %C(green)%an%C(reset) %s"
		colorFlag = "--color=always"
	}

	gitArgs := []string{
		"log",
		colorFlag,
		"--oneline",
		"--format=" + format,
		"--date=format:%m-%d %H:%M",
		"--max-count=" + strconv.Itoa(count),
	}
	if !allAuthors {
		gitArgs = append(gitArgs, "--fixed-strings", "--author="+author)
	}
	if err := ctx.Git.RunStreaming(gitArgs...); err != nil {
		return gitx.ExitCode(err)
	}
	return 0
}

func defaultLogAuthor(ctx *Context) string {
	if env := strings.TrimSpace(os.Getenv("GKIT_LOG_AUTHOR")); env != "" {
		return env
	}
	if v, err := ctx.Git.ConfigGet("gkit.log.author"); err == nil && v != "" {
		return v
	}
	if v, err := ctx.Git.ConfigGet("user.name"); err == nil && v != "" {
		return v
	}
	if v, err := ctx.Git.ConfigGet("user.email"); err == nil && v != "" {
		return v
	}
	return ""
}

func parsePositiveInt(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("not digits")
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("must be positive")
	}
	return n, nil
}

// Graph implements `gkit graph [count]`.
func Graph(ctx *Context, args []string) int {
	count := 10
	if len(args) > 0 && strings.TrimSpace(args[0]) != "" {
		n, err := parsePositiveInt(strings.TrimSpace(args[0]))
		if err != nil {
			ctx.UI.Error("%s", i18n.Tf("Invalid count %q for graph (must be a positive integer).", "graph 条数参数 %q 无效（必须为正整数）。", args[0]))
			return 1
		}
		count = n
	}
	if err := ctx.Git.RunStreaming("log", "--oneline", "--graph", "--all", "-"+strconv.Itoa(count)); err != nil {
		return gitx.ExitCode(err)
	}
	return 0
}

// Copy implements `gkit copy`.
func Copy(ctx *Context, _ []string) int {
	branch, err := ctx.Git.CurrentBranch()
	if err != nil || branch == "" {
		ctx.UI.Error("Cannot determine current branch.")
		return 1
	}
	ctx.UI.Info("%s %s", i18n.T("Current branch:", "当前分支："), branch)
	if err := ctx.CopyClipboard(branch); err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to copy branch name to clipboard: %v", "复制分支名到剪贴板失败：%v", err))
		return 1
	}
	ctx.UI.OK("%s", i18n.Tf("Copied %s to clipboard.", "已复制分支名到剪贴板：%s", branch))
	return 0
}

// Path implements `gkit path`: prints the native current directory path to stdout and copies it to clipboard.
func Path(ctx *Context, _ []string) int {
	wd := ctx.Git.Dir
	if wd == "" {
		var err error
		wd, err = os.Getwd()
		if err != nil {
			ctx.UI.Error("%s", i18n.Tf("Cannot determine current directory: %v", "无法获取当前目录：%v", err))
			return 1
		}
	}
	wd = filepath.Clean(wd)
	fmt.Fprintln(ctx.UI.Out, wd)
	if err := ctx.CopyClipboard(wd); err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to copy path to clipboard: %v", "复制路径到剪贴板失败：%v", err))
		return 1
	}
	ctx.UI.OK("%s", i18n.Tf("Copied path to clipboard: %s", "已复制当前路径到剪贴板：%s", wd))
	return 0
}

// List implements `gkit list [-v|--verbose] [--all] [filter]` using the shared command registry.
func List(ctx *Context, args []string) int {
	verbose := false
	showAll := false
	filter := ""

	for _, arg := range args {
		switch arg {
		case "-v", "--verbose":
			verbose = true
			showAll = true
		case "--all", "-a":
			showAll = true
		default:
			if strings.HasPrefix(arg, "-") {
				ctx.UI.Error("%s", i18n.Tf("Unknown flag %q for list (supported: -v/--verbose, --all).", "list 未知参数 %q（支持：-v/--verbose、--all）。", arg))
				return 1
			}
			if filter == "" {
				filter = strings.TrimSpace(arg)
			}
		}
	}

	heading, cmdColor, dim, reset := "", "", "", ""
	if ctx.UI.ColorOut {
		heading = "\x1b[1;36m"
		cmdColor = "\x1b[1;33m"
		dim = "\x1b[2m"
		reset = "\x1b[0m"
	}

	fmt.Fprintf(ctx.UI.Out, "%s%s%s\n", heading, i18n.T("gkit — Cross-platform Git Workflow CLI", "gkit — 跨平台 Git 工作流 CLI"), reset)
	usageLbl := i18n.T("Usage:  ", "用法：")
	argsLbl := i18n.T("Args:   ", "参数：")
	exLbl := i18n.T("Example:", "示例：")

	lowerFilter := strings.ToLower(filter)
	matchedTotal := 0

	for _, cat := range registry.Categories() {
		catMatched := lowerFilter != "" && (strings.Contains(strings.ToLower(string(cat)), lowerFilter) ||
			strings.Contains(strings.ToLower(registry.CategoryLabel(cat)), lowerFilter))

		var catSpecs []registry.CommandSpec
		for _, spec := range registry.Commands {
			if spec.Category != cat {
				continue
			}
			// Hide internal shell-completion glue command in compact mode unless --all/-v or explicitly filtered.
			if !showAll && lowerFilter == "" && spec.Name == "complete" {
				continue
			}
			if lowerFilter != "" && !catMatched {
				haystack := strings.ToLower(spec.Name + " " + spec.CamelAlias + " " + spec.Summary + " " + spec.SummaryZH + " " + string(spec.Source))
				if !strings.Contains(haystack, lowerFilter) {
					continue
				}
			}
			catSpecs = append(catSpecs, spec)
		}
		if len(catSpecs) == 0 {
			continue
		}
		matchedTotal += len(catSpecs)
		fmt.Fprintf(ctx.UI.Out, "\n%s%s%s\n", heading, registry.CategoryLabel(cat), reset)
		for _, spec := range catSpecs {
			aliasPart := ""
			if spec.CamelAlias != "" {
				aliasPart = fmt.Sprintf(" (%s)", spec.CamelAlias)
			}
			sourceBadge := ""
			switch spec.Source {
			case registry.SourceCustom:
				sourceBadge = " [custom]"
			case registry.SourceOverride:
				sourceBadge = " [override]"
			case registry.SourcePlugin:
				sourceBadge = " [plugin]"
			}
			fmt.Fprintf(ctx.UI.Out, "  %s%-24s%s %s%s\n", cmdColor, spec.Name+aliasPart, reset, spec.LocalizedSummary(), sourceBadge)
			if verbose {
				fmt.Fprintf(ctx.UI.Out, "    %s%s%s %s\n", dim, usageLbl, reset, spec.Usage)
				fmt.Fprintf(ctx.UI.Out, "    %s%s%s %s\n", dim, argsLbl, reset, spec.LocalizedArgRouting())
				fmt.Fprintf(ctx.UI.Out, "    %s%s%s %s\n", dim, exLbl, reset, spec.Example)
			}
		}
	}

	if matchedTotal == 0 {
		ctx.UI.Warn("%s", i18n.Tf("No commands matched %q. Run `gkit list` to see all commands.", "未找到匹配 %q 的命令，运行 `gkit list` 查看全部命令。", filter))
		return 1
	}

	if !verbose {
		fmt.Fprintf(ctx.UI.Out, "\n%s%s%s\n", dim,
			i18n.T("Tip: `gkit list -v` for usage & examples | `gkit list <keyword>` to filter | `gkit help <cmd>` for details.",
				"提示：`gkit list -v` 查看完整用法与示例 | `gkit list <关键词>` 按分类或名称过滤 | `gkit help <命令>` 查单条详情。"),
			reset)
	}
	return 0
}
