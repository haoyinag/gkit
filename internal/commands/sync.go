package commands

import (
	"strings"

	"github.com/haoyinag/gkit/internal/gitx"
	"github.com/haoyinag/gkit/internal/i18n"
)

// Merge implements `gkit merge [branch] [--rebase]`.
func Merge(ctx *Context, args []string) int {
	var target string
	rebase := false

	for _, arg := range args {
		if arg == "--rebase" {
			rebase = true
			continue
		}
		if target == "" {
			target = arg
		}
	}

	if target == "" {
		base, err := ResolveBase(ctx)
		if err != nil {
			ctx.UI.Error("%s.", err.Error())
			ctx.UI.Info("Specify a branch explicitly, e.g. gkit merge main")
			return 1
		}
		target = base
		ctx.UI.Info("Using base branch from gkit base: %s", target)
	} else if resolved, expanded, err := ResolveLatestRef(ctx, target, false); expanded {
		if err != nil {
			ctx.UI.Error("%s.", err.Error())
			return gitx.ExitCode(err)
		}
		ctx.UI.Info("%s", i18n.Tf("Resolved %s -> %s", "已解析 %s -> %s", target, resolved))
		target = resolved
	}

	action := "merge"
	if rebase {
		action = "rebase"
	}

	current, _ := ctx.Git.CurrentBranch()
	if current == "" {
		current = "HEAD"
	}

	ctx.UI.Info("Current branch %s <- origin/%s (%s)", current, target, action)
	if code := ctx.RunStep("Fetch origin/"+target, "fetch", "origin", "--prune", "--force", target); code != 0 {
		return code
	}
	if code := ctx.RunStep("Run git "+action+" FETCH_HEAD", action, "FETCH_HEAD"); code != 0 {
		return code
	}
	ctx.UI.OK("Completed %s into %s.", action, current)
	return 0
}

// Update implements `gkit update [pull args...]`.
// Step 1 always runs fixed `git fetch origin`; extra arguments are forwarded only to step 2 (`git pull`).
func Update(ctx *Context, args []string) int {
	if !ctx.Git.IsWorkTree() {
		ctx.UI.Error("gkit update must be run inside a Git working tree.")
		return 1
	}
	if code := ctx.RunStep("Fetch origin updates", "fetch", "origin"); code != 0 {
		return code
	}
	pullArgs := append([]string{"pull"}, args...)
	return ctx.RunStep("Pull upstream updates for current branch", pullArgs...)
}

// Pick implements `gkit pick <commit|args...>` with -c/-a/-q shortcuts in first position.
func Pick(ctx *Context, args []string) int {
	if !ctx.Git.IsWorkTree() {
		ctx.UI.Error("gkit pick must be run inside a Git working tree.")
		return 1
	}
	if len(args) == 0 {
		ctx.PrintUsage("pick")
		return 1
	}

	action := "Cherry-pick commits"
	gitArgs := []string{"cherry-pick"}
	switch args[0] {
	case "-c", "--continue":
		action = "Continue cherry-pick"
		gitArgs = append(gitArgs, "--continue")
		gitArgs = append(gitArgs, args[1:]...)
	case "-a", "--abort":
		action = "Abort cherry-pick"
		gitArgs = append(gitArgs, "--abort")
		gitArgs = append(gitArgs, args[1:]...)
	case "-q", "--quit":
		action = "Quit cherry-pick"
		gitArgs = append(gitArgs, "--quit")
		gitArgs = append(gitArgs, args[1:]...)
	default:
		gitArgs = append(gitArgs, args...)
	}

	return ctx.RunStep(action, gitArgs...)
}

// Send implements `gkit send [push args...]`, calling `git push` verbatim.
func Send(ctx *Context, args []string) int {
	gitArgs := append([]string{"push"}, args...)
	if err := ctx.Git.RunStreaming(gitArgs...); err != nil {
		return gitx.ExitCode(err)
	}
	return 0
}

// Push implements `gkit push [push args...]` with smart upstream detection and confirmation.
func Push(ctx *Context, args []string) int {
	branch, err := ctx.Git.CurrentBranch()
	if err != nil || strings.TrimSpace(branch) == "" {
		ctx.UI.Error("Cannot determine current branch.")
		return 1
	}

	if ctx.Git.HasUpstream() {
		gitArgs := append([]string{"push"}, args...)
		return ctx.RunStep("Push "+branch, gitArgs...)
	}

	existsRemote, status, err := ctx.Git.RemoteBranchExists(branch)
	if existsRemote {
		gitArgs := append([]string{"push", "--set-upstream", "origin", branch}, args...)
		return ctx.RunStep("Push to existing origin/"+branch+" and set upstream", gitArgs...)
	}
	if err != nil && status != 2 {
		ctx.UI.Error("Failed to query origin for %s (exit code %d).", branch, status)
		return status
	}

	ctx.UI.Warn("%s", i18n.Tf("Current branch %s has no upstream and origin/%s does not exist yet.", "当前分支 %s 尚无上游跟踪，且远端 origin/%s 不存在。", branch, branch))
	ok, err := ctx.UI.Confirm(i18n.Tf("Push to origin/%s and set upstream? (y/N): ", "是否推送到 origin/%s 并设置上游跟踪？(y/N): ", branch))
	if err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to read confirmation: %v", "读取确认输入失败：%v", err))
		return 1
	}
	if !ok {
		ctx.UI.Info("%s", i18n.T("Push cancelled.", "已取消推送。"))
		return 1
	}

	gitArgs := append([]string{"push", "--set-upstream", "origin", branch}, args...)
	return ctx.RunStep(i18n.Tf("Push to origin/%s and set upstream", "推送到 origin/%s 并设置上游", branch), gitArgs...)
}

// Publish implements `gkit publish [push args...]`.
func Publish(ctx *Context, args []string) int {
	gitArgs := append([]string{"push", "-u", "origin", "HEAD"}, args...)
	return ctx.RunStep("Push HEAD to origin and set upstream", gitArgs...)
}

// Force implements `gkit force [push args...]`.
func Force(ctx *Context, args []string) int {
	gitArgs := append([]string{"push", "--force-with-lease"}, args...)
	return ctx.RunStep("Force push with lease", gitArgs...)
}

// Save implements `gkit save <message> [--push|-p]`: stages all changes, commits, and optionally pushes.
func Save(ctx *Context, args []string) int {
	pushAfter := false
	var positional []string
	for _, arg := range args {
		if arg == "--push" || arg == "-p" {
			pushAfter = true
			continue
		}
		positional = append(positional, arg)
	}
	if len(positional) == 0 || strings.TrimSpace(positional[0]) == "" {
		ctx.PrintUsage("save")
		return 1
	}
	msg := strings.Join(positional, " ")

	_ = ctx.Git.RunStreamingNoInput("status", "-sb")
	if code := ctx.RunStepNoInput(i18n.T("Stage all changes", "暂存全部变更"), "add", "-A"); code != 0 {
		return code
	}
	if code := ctx.RunStepNoInput(i18n.T("Commit changes", "提交变更"), "commit", "-m", msg); code != 0 {
		return code
	}
	if pushAfter {
		return Push(ctx, nil)
	}
	return 0
}

// Undo implements `gkit undo`.
func Undo(ctx *Context, _ []string) int {
	return ctx.RunStep("Soft-reset last commit (HEAD~1)", "reset", "--soft", "HEAD~1")
}
