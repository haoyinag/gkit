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
		if strings.HasPrefix(arg, "-") {
			ctx.UI.Error("%s", i18n.Tf("Unknown flag %q for merge (supported: --rebase).", "merge 未知参数 %q（支持：--rebase）。", arg))
			return 1
		}
		if target == "" {
			target = arg
		} else {
			ctx.UI.Error("%s", i18n.Tf("Unexpected extra argument %q for merge.", "merge 多余参数 %q。", arg))
			return 1
		}
	}

	if target == "" {
		base, err := ResolveBase(ctx)
		if err != nil {
			ctx.UI.Error("%s.", err.Error())
			ctx.UI.Info("%s", i18n.T("Specify a branch explicitly (e.g. `gkit merge main`) or record one via `gkit base --set <branch>`.", "请显式指定分支（如 `gkit merge main`），或先通过 `gkit base --set <基线分支>` 记录基线。"))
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
	target = normalizeBaseRef(target)

	action := "merge"
	if rebase {
		action = "rebase"
	}

	current, _ := ctx.Git.CurrentBranch()
	if current == "" {
		current = "HEAD"
	}

	// Prefer origin/<target> when remote exists; fall back to local branch if target is local-only.
	useLocal := false
	if !ctx.Git.HasRemote("origin") {
		if ctx.Git.LocalBranchExists(target) {
			useLocal = true
		} else {
			ctx.UI.Error("No 'origin' remote configured and local branch %s does not exist.", target)
			return 1
		}
	} else {
		existsRemote, status, _ := ctx.Git.RemoteBranchExists(target)
		if !existsRemote && status == 2 && ctx.Git.LocalBranchExists(target) {
			useLocal = true
		}
	}

	if useLocal {
		ctx.UI.Info("Current branch %s <- local %s (%s)", current, target, action)
		if code := ctx.RunStep("Run git "+action+" "+target, action, target); code != 0 {
			return code
		}
		ctx.UI.OK("Completed %s into %s.", action, current)
		return 0
	}

	ctx.UI.Info("Current branch %s <- origin/%s (%s)", current, target, action)
	if code := ctx.RunStep("Fetch origin/"+target, "fetch", "origin", "--force", target); code != 0 {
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

// Force implements `gkit force [-y|--yes] [push args...]`.
func Force(ctx *Context, args []string) int {
	skipConfirm := false
	var pushArgs []string
	for _, arg := range args {
		if arg == "-y" || arg == "--yes" {
			skipConfirm = true
			continue
		}
		pushArgs = append(pushArgs, arg)
	}

	branch, err := ctx.Git.CurrentBranch()
	if err != nil || strings.TrimSpace(branch) == "" {
		branch = "HEAD"
	}

	if !skipConfirm {
		if isProtectedBranch(branch) {
			ctx.UI.Warn("%s", i18n.Tf("Current branch %s is a protected/shared branch!", "警告：当前分支 %s 为受保护的主干/版本分支！", branch))
			ok, confirmErr := ctx.UI.Confirm(i18n.Tf("Force-push (--force-with-lease) to protected branch %s anyway? (y/N): ", "确认要向受保护分支 %s 执行强推（--force-with-lease）吗？(y/N): ", branch))
			if confirmErr != nil || !ok {
				ctx.UI.Info("%s", i18n.T("Force push cancelled.", "已取消强推。"))
				return 0
			}
		} else {
			ctx.UI.Warn("%s", i18n.Tf("About to force-push (--force-with-lease) current branch %s.", "即将对当前分支 %s 执行强推（--force-with-lease），可能重写远端提交历史。", branch))
			ok, confirmErr := ctx.UI.Confirm(i18n.Tf("Confirm force-push to %s? (y/N): ", "确认强推到 %s 吗？(y/N): ", branch))
			if confirmErr != nil || !ok {
				ctx.UI.Info("%s", i18n.T("Force push cancelled.", "已取消强推。"))
				return 0
			}
		}
	}

	gitArgs := append([]string{"push", "--force-with-lease"}, pushArgs...)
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
		if strings.HasPrefix(arg, "-") {
			ctx.UI.Error("%s", i18n.Tf("Unknown flag %q for save (supported: --push, -p).", "save 未知参数 %q（支持：--push、-p）。", arg))
			return 1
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
	if _, err := ctx.Git.Capture("rev-parse", "--verify", "--quiet", "HEAD~1"); err != nil {
		ctx.UI.Error("%s", i18n.T("Cannot undo: HEAD has no parent commit (initial root commit).", "无法回退：当前提交为仓库首个提交（无父提交）。"))
		return 1
	}

	var warnings []string
	if parentsOut, err := ctx.Git.Capture("rev-list", "--parents", "-n", "1", "HEAD"); err == nil && len(strings.Fields(parentsOut)) > 2 {
		warnings = append(warnings, i18n.T("HEAD is a merge commit (soft-reset will stage all merged changes).", "HEAD 是一个 merge 提交（软回退会将整个合并改动放入暂存区）。"))
	}
	if remoteRefs, err := ctx.Git.Capture("branch", "-r", "--contains", "HEAD"); err == nil && strings.TrimSpace(remoteRefs) != "" {
		warnings = append(warnings, i18n.T("HEAD has already been pushed to a remote branch (undoing will require force-push to sync).", "HEAD 已推送到远端分支（回退后再次推送需要强推）。"))
	}

	if len(warnings) > 0 {
		for _, w := range warnings {
			ctx.UI.Warn("%s", w)
		}
		ok, err := ctx.UI.Confirm(i18n.T("Proceed with `git reset --soft HEAD~1`? (y/N): ", "仍要执行 `git reset --soft HEAD~1` 吗？(y/N): "))
		if err != nil || !ok {
			ctx.UI.Info("%s", i18n.T("Undo cancelled.", "已取消回退。"))
			return 0
		}
	}

	return ctx.RunStep("Soft-reset last commit (HEAD~1)", "reset", "--soft", "HEAD~1")
}
