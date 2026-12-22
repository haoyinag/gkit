package commands

import (
	"fmt"
	"strings"
)

// ResolveBase determines the base branch for HEAD:
// 1) branch.<current>.base in git config
// 2) oldest "checkout: moving from <base> to <current>" entry in HEAD reflog
func ResolveBase(ctx *Context) (string, error) {
	current, err := ctx.Git.CurrentBranch()
	if err != nil || current == "" {
		return "", fmt.Errorf("cannot determine current branch (detached HEAD or not a git repository)")
	}

	if recorded, err := ctx.Git.ConfigGet("branch." + current + ".base"); err == nil && recorded != "" {
		return recorded, nil
	}

	entries, err := ctx.Git.ReflogSubjects()
	if err == nil {
		prefix := "checkout: moving from "
		suffix := " to " + current
		var inferred string
		// Reflog is newest-first; keep overwriting so the oldest checkout into current wins.
		for _, entry := range entries {
			if strings.HasPrefix(entry, prefix) && strings.HasSuffix(entry, suffix) {
				mid := strings.TrimPrefix(entry, prefix)
				mid = strings.TrimSuffix(mid, suffix)
				if mid != "" {
					inferred = mid
				}
			}
		}
		if inferred != "" {
			return inferred, nil
		}
	}

	return "", fmt.Errorf("no recorded branch.%s.base or usable HEAD reflog checkout entry found", current)
}

// Base implements `gkit base`. Outputs only the base branch name on stdout.
func Base(ctx *Context, _ []string) int {
	base, err := ResolveBase(ctx)
	if err != nil {
		ctx.UI.Error("%s.", err.Error())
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
