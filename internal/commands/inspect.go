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

// Log implements `gkit log [author] [count]`.
func Log(ctx *Context, args []string) int {
	author := defaultLogAuthor(ctx)
	count := 10

	switch len(args) {
	case 0:
		// use defaults
	case 1:
		if n, err := parsePositiveInt(args[0]); err == nil {
			count = n
		} else {
			author = args[0]
		}
	case 2:
		author = args[0]
		n, err := parsePositiveInt(args[1])
		if err != nil {
			ctx.UI.Info("Usage: gkit log [count] or gkit log <author> [count]")
			return 1
		}
		count = n
	default:
		ctx.UI.Info("Usage: gkit log [count] or gkit log <author> [count]")
		return 1
	}

	if strings.TrimSpace(author) == "" {
		ctx.UI.Error("Default author is not configured. Pass an author or set git user.name / gkit.log.author.")
		return 1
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
		"--fixed-strings",
		"--author=" + author,
		"--format=" + format,
		"--date=format:%m-%d %H:%M",
		"--max-count=" + strconv.Itoa(count),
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
	count := "10"
	if len(args) > 0 && strings.TrimSpace(args[0]) != "" {
		count = args[0]
	}
	if err := ctx.Git.RunStreaming("log", "--oneline", "--graph", "--all", "-"+count); err != nil {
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

// List implements `gkit list` using the shared command registry.
func List(ctx *Context, _ []string) int {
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

	for _, cat := range registry.Categories() {
		var catSpecs []registry.CommandSpec
		for _, spec := range registry.Commands {
			if spec.Category == cat {
				catSpecs = append(catSpecs, spec)
			}
		}
		if len(catSpecs) == 0 {
			continue
		}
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
			fmt.Fprintf(ctx.UI.Out, "  %s%-28s%s %s%s\n", cmdColor, spec.Name+aliasPart, reset, spec.LocalizedSummary(), sourceBadge)
			fmt.Fprintf(ctx.UI.Out, "    %s%s%s %s\n", dim, usageLbl, reset, spec.Usage)
			fmt.Fprintf(ctx.UI.Out, "    %s%s%s %s\n", dim, argsLbl, reset, spec.LocalizedArgRouting())
			fmt.Fprintf(ctx.UI.Out, "    %s%s%s %s\n", dim, exLbl, reset, spec.Example)
		}
	}
	return 0
}
