package commands

import (
	"fmt"
	"strings"
)

// ResolveBase determines the base branch for HEAD:
// 1) branch.<current>.base in git config
// 2) oldest "branch: Created from <ref>" entry in refs/heads/<current> reflog (unless <ref> is HEAD or a raw commit SHA)
// 3) oldest "checkout: moving from <base> to <current>" entry in HEAD reflog
func ResolveBase(ctx *Context) (string, error) {
	current, err := ctx.Git.CurrentBranch()
	if err != nil || current == "" {
		return "", fmt.Errorf("cannot determine current branch (detached HEAD or not a git repository)")
	}

	if recorded, err := ctx.Git.ConfigGet("branch." + current + ".base"); err == nil && recorded != "" {
		return normalizeBaseRef(recorded), nil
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
			if normalized := normalizeBaseRef(createdFrom); normalized != "" && normalized != current {
				return normalized, nil
			}
		}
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
		if inferred != "" && !isHexCommitSHA(inferred) {
			return normalizeBaseRef(inferred), nil
		}
	}

	return "", fmt.Errorf("no recorded branch.%s.base or usable reflog base entry found", current)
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
