package commands

import (
	"fmt"
	"strings"

	"github.com/haoyinag/gkit/internal/i18n"
)

// ResolveBase determines the exact base branch for HEAD:
//  1. branch.<current>.base in git config (validated strictly)
//  2. oldest "branch: Created from <ref>" entry in refs/heads/<current> reflog,
//     ONLY when <ref> is an explicit branch name (never HEAD, raw commit SHA, or self).
//
// Guessing from HEAD reflog ("checkout: moving from ...") is intentionally forbidden
// because gkit merge consumes ResolveBase directly.
func ResolveBase(ctx *Context) (string, error) {
	current, err := ctx.Git.CurrentBranch()
	if err != nil || current == "" {
		return "", fmt.Errorf("cannot determine current branch (detached HEAD or not a git repository)")
	}

	if recorded, err := ctx.Git.ConfigGet("branch." + current + ".base"); err == nil && strings.TrimSpace(recorded) != "" {
		normalized := normalizeBaseRef(recorded)
		if err := validateBaseBranch(ctx, current, normalized); err != nil {
			return "", fmt.Errorf("invalid branch.%s.base %q: %w", current, recorded, err)
		}
		return normalized, nil
	}

	if branchEntries, err := ctx.Git.BranchReflogSubjects(current); err == nil {
		const createdPrefix = "branch: Created from "
		var createdFrom string
		// Reflog is newest-first; keep overwriting so the oldest creation entry wins.
		for _, entry := range branchEntries {
			if strings.HasPrefix(entry, createdPrefix) {
				ref := strings.TrimSpace(strings.TrimPrefix(entry, createdPrefix))
				if ref != "" {
					createdFrom = ref
				}
			}
		}
		if createdFrom != "" && !strings.EqualFold(createdFrom, "HEAD") && !isHexCommitSHA(createdFrom) {
			normalized := normalizeBaseRef(createdFrom)
			if err := validateBaseBranch(ctx, current, normalized); err == nil {
				return normalized, nil
			}
		}
	}

	return "", fmt.Errorf("cannot determine exact base branch for %q (no branch.%s.base recorded and no explicit branch start-point in reflog)", current, current)
}

func validateBaseBranch(ctx *Context, current, base string) error {
	if base == "" {
		return fmt.Errorf("base branch is empty")
	}
	if base == current {
		return fmt.Errorf("base branch cannot equal current branch %q", current)
	}
	if strings.HasPrefix(base, "-") || strings.EqualFold(base, "HEAD") {
		return fmt.Errorf("unsafe base branch name %q", base)
	}
	if err := ctx.Git.Quiet("check-ref-format", "refs/heads/"+base); err != nil {
		return fmt.Errorf("invalid git branch name %q", base)
	}
	return nil
}

func normalizeBaseRef(ref string) string {
	s := strings.TrimSpace(ref)
	for _, prefix := range []string{"refs/remotes/origin/", "remotes/origin/", "origin/", "refs/heads/"} {
		if strings.HasPrefix(s, prefix) {
			return strings.TrimPrefix(s, prefix)
		}
	}
	return s
}

func isHexCommitSHA(s string) bool {
	if len(s) < 7 || len(s) > 40 {
		return false
	}
	for _, r := range s {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}

// Base implements `gkit base [--set <branch>]`.
// With no arguments, outputs only the base branch name on stdout.
func Base(ctx *Context, args []string) int {
	if len(args) > 0 {
		var setTarget string
		switch {
		case args[0] == "--set" || args[0] == "-s":
			if len(args) != 2 {
				ctx.UI.Error("%s", i18n.T("Usage: gkit base --set <branch>", "用法：gkit base --set <基线分支>"))
				return 1
			}
			setTarget = args[1]
		case strings.HasPrefix(args[0], "--set=") && len(args) == 1:
			setTarget = strings.TrimPrefix(args[0], "--set=")
		default:
			ctx.UI.Error("%s", i18n.Tf("Unknown argument %q for base (supported: --set <branch>).", "base 未知参数 %q（支持：--set <基线分支>）。", args[0]))
			return 1
		}

		current, err := ctx.Git.CurrentBranch()
		if err != nil || current == "" {
			ctx.UI.Error("%s", i18n.T("Cannot determine current branch (detached HEAD or not a git repository).", "无法获取当前分支（处于 detached HEAD 或非 Git 仓库）。"))
			return 1
		}
		normalized := normalizeBaseRef(setTarget)
		if err := validateBaseBranch(ctx, current, normalized); err != nil {
			ctx.UI.Error("%s", i18n.Tf("Invalid base branch %q: %v", "无效的基线分支 %q：%v", setTarget, err))
			return 1
		}
		if err := ctx.Git.ConfigSetLocal("branch."+current+".base", normalized); err != nil {
			ctx.UI.Error("%s", i18n.Tf("Failed to record branch.%s.base: %v", "写入 branch.%s.base 失败：%v", current, err))
			return 1
		}
		ctx.UI.OK("%s", i18n.Tf("Recorded base branch for %s: %s", "已记录当前分支 %s 的基线分支：%s", current, normalized))
		return 0
	}

	base, err := ResolveBase(ctx)
	if err != nil {
		ctx.UI.Error("%s.", err.Error())
		if current, cErr := ctx.Git.CurrentBranch(); cErr == nil && current != "" {
			ctx.UI.Info("%s", i18n.Tf("Set it explicitly with: gkit base --set <branch>  (or: git config --local branch.%s.base <branch>)", "请显式设置基线分支：gkit base --set <分支名>（或 git config --local branch.%s.base <分支名>）", current))
		}
		return 1
	}
	fmt.Fprintln(ctx.UI.Out, base)
	return 0
}

// Current implements `gkit current`. Outputs only the current branch name on stdout.
func Current(ctx *Context, _ []string) int {
	branch, err := ctx.Git.CurrentBranch()
	if err != nil || branch == "" {
		ctx.UI.Error("Cannot determine current branch (detached HEAD or not a git repository).")
		return 1
	}
	fmt.Fprintln(ctx.UI.Out, branch)
	return 0
}
