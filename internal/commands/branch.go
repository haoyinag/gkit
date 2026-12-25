package commands

import (
	"fmt"
	"strings"

	"github.com/haoyinag/gkit/internal/gitx"
	"github.com/haoyinag/gkit/internal/i18n"
	"github.com/haoyinag/gkit/internal/ui"
)

// New implements `gkit new <new-branch> [base] [--offline]`.
func New(ctx *Context, args []string) int {
	offline := false
	var positional []string
	for _, arg := range args {
		if arg == "--offline" {
			offline = true
			continue
		}
		positional = append(positional, arg)
	}

	if len(positional) == 0 || strings.TrimSpace(positional[0]) == "" {
		ctx.PrintUsage("new")
		return 1
	}

	branch := positional[0]
	base := ""
	explicitBase := false
	if len(positional) >= 2 {
		base = positional[1]
		explicitBase = true
	} else {
		cur, err := ctx.Git.CurrentBranch()
		if err != nil || cur == "" {
			ctx.UI.Error("Cannot determine current branch; please specify [base] explicitly.")
			return 1
		}
		base = cur
	}

	if err := ctx.Git.CheckRefFormat(branch); err != nil {
		ctx.UI.Error("Invalid branch name: %s.", branch)
		return gitx.ExitCode(err)
	}

	refs, err := ctx.Git.LocalBranches()
	if err != nil {
		ctx.UI.Error("Failed to list local branches.")
		return gitx.ExitCode(err)
	}

	normalize := func(s string) string {
		if ctx.CaseInsensitiveFS {
			return strings.ToLower(s)
		}
		return s
	}

	requested := normalize(branch)
	var conflicts []string
	for _, existing := range refs {
		candidate := normalize(existing)
		if requested == candidate {
			ctx.UI.Error("Local branch %s already exists.", existing)
			return 1
		}
		if strings.HasPrefix(requested, candidate+"/") || strings.HasPrefix(candidate, requested+"/") {
			ctx.UI.Warn("New branch %s conflicts with local ref path %s.", branch, existing)
			conflicts = append(conflicts, existing)
		}
	}

	if len(conflicts) > 1 {
		ctx.UI.Error("Multiple local branches conflict with %s (%s). Archive or rename them manually first.", branch, strings.Join(conflicts, ", "))
		return 1
	}

	localOnly := offline
	if !localOnly && !ctx.Git.HasRemote("origin") {
		ctx.UI.Warn("No 'origin' remote is configured in this repository. Tip: use `gkit local %s` or `--offline` for local-only repos.", branch)
		localOnly = true
	}

	if resolved, expanded, err := ResolveLatestRef(ctx, base, localOnly); expanded {
		if err != nil {
			ctx.UI.Error("%s.", err.Error())
			return gitx.ExitCode(err)
		}
		ctx.UI.Info("%s", i18n.Tf("Resolved %s -> %s", "已解析 %s -> %s", base, resolved))
		base = resolved
		explicitBase = true
	}
	base = normalizeBaseRef(base)

	if !localOnly {
		existsRemote, status, err := ctx.Git.RemoteBranchExists(branch)
		if existsRemote {
			ctx.UI.Error("Remote branch origin/%s already exists.", branch)
			return 1
		}
		if err != nil && status != 2 {
			ctx.UI.Error("Failed to query origin for %s (exit code %d).", branch, status)
			return status
		}
	}

	startPoint := base
	if !localOnly {
		// When an explicit base branch is specified (or missing locally), fetch fresh origin/<base>
		// so new branches never silently fork from a stale local branch copy.
		needFetchRemote := !ctx.Git.LocalBranchExists(base)
		if !needFetchRemote && explicitBase {
			needFetchRemote = true
		}
		if needFetchRemote {
			existsBaseRemote, _, _ := ctx.Git.RemoteBranchExists(base)
			if existsBaseRemote {
				refspec := "refs/heads/" + base + ":refs/remotes/origin/" + base
				if code := ctx.RunStepNoInput("Fetch origin/"+base, "fetch", "origin", refspec); code != 0 {
					return code
				}
				startPoint = "origin/" + base
			}
		}
	}

	ctx.UI.Info("Create branch %s -> %s", base, branch)

	if len(conflicts) == 1 {
		existing := conflicts[0]
		archive := "archive/" + strings.ReplaceAll(existing, "/", "-")
		resolvedCommit, err := ctx.Git.RevParseCommit(base)
		if err != nil {
			ctx.UI.Error("Cannot resolve base commit %s.", base)
			return gitx.ExitCode(err)
		}
		startPoint = resolvedCommit

		ctx.UI.Warn("Will rename local branch %s -> %s to preserve its commits.", existing, archive)
		ok, err := ctx.UI.Confirm("Archive conflicting branch and continue? (y/N): ")
		if err != nil {
			ctx.UI.Error("Failed to read confirmation: %v", err)
			return 1
		}
		if !ok {
			ctx.UI.Info("Branch creation cancelled.")
			return 0
		}

		if code := ctx.RunStep("Archive "+existing+" -> "+archive, "branch", "-m", "--", existing, archive); code != 0 {
			return code
		}
		if base == existing {
			base = archive
		}
		if code := ctx.RunStep("Create and switch to "+branch, "checkout", "-b", branch, startPoint); code != 0 {
			if rbErr := ctx.Git.Quiet("branch", "-m", "--", archive, existing); rbErr != nil {
				ctx.UI.Error("Rollback failed; original commits remain on %s.", archive)
			}
			return code
		}
	} else {
		ok, err := ctx.UI.Confirm("Confirm creating branch? (y/N): ")
		if err != nil {
			ctx.UI.Error("Failed to read confirmation: %v", err)
			return 1
		}
		if !ok {
			ctx.UI.Info("Branch creation cancelled.")
			return 0
		}
		if code := ctx.RunStep("Create and switch to "+branch, "checkout", "-b", branch, startPoint); code != 0 {
			return code
		}
	}

	if err := ctx.Git.ConfigSetLocal("branch."+branch+".base", base); err != nil {
		ctx.UI.Error("Created branch %s, but failed to record branch.%s.base.", branch, branch)
		return gitx.ExitCode(err)
	}
	ctx.UI.OK("Created and switched to %s (base: %s).", branch, base)

	if localOnly {
		ctx.UI.Info("Skipped remote push (local-only mode).")
		return 0
	}

	pushOK, err := ctx.UI.Confirm("Push to origin and set upstream? (y/N): ")
	if err != nil {
		ctx.UI.Error("Failed to read push confirmation: %v", err)
		return 1
	}
	if pushOK {
		return ctx.RunStep("Push to origin/"+branch+" and set upstream", "push", "-u", "origin", branch)
	}
	ctx.UI.Info("Not pushed. Run later: git push -u origin %s", branch)
	return 0
}

// Change implements `gkit change [branch]` and `gkit change -b <new-branch> [base]`.
func Change(ctx *Context, args []string) int {
	if len(args) == 0 {
		branches, err := ctx.Git.LocalBranchInfos()
		if err != nil {
			ctx.UI.Error("Failed to list local branches.")
			return gitx.ExitCode(err)
		}
		if len(branches) == 0 {
			ctx.UI.Info("No local branches available to switch.")
			return 0
		}
		opts := make([]ui.SelectOption, 0, len(branches))
		for _, b := range branches {
			label := b.Name
			if b.Current {
				label = "* " + b.Name
			}
			subj := b.Subject
			if r := []rune(subj); len(r) > 52 {
				subj = string(r[:49]) + "..."
			}
			desc := strings.TrimSpace(fmt.Sprintf("(%s) %s", b.RelDate, subj))
			if b.RelDate == "" {
				desc = subj
			}
			opts = append(opts, ui.SelectOption{
				Value: b.Name,
				Label: label,
				Desc:  desc,
			})
		}
		selected, ok, err := ctx.UI.SelectOptions(i18n.T("Select local branch", "选择本地分支"), opts)
		if err != nil {
			ctx.UI.Error("%s", i18n.Tf("Branch selection failed: %v", "选择分支失败：%v", err))
			return 1
		}
		if !ok || selected == "" {
			ctx.UI.Info("%s", i18n.T("No branch selected.", "未选择分支。"))
			return 0
		}
		return ctx.RunStep(i18n.Tf("Switch to %s", "切换到分支 %s", selected), "checkout", selected)
	}

	if args[0] == "-b" {
		return New(ctx, args[1:])
	}

	branch := normalizeBaseRef(args[0])
	if resolved, expanded, err := ResolveLatestRef(ctx, branch, false); expanded {
		if err != nil {
			ctx.UI.Error("%s.", err.Error())
			return gitx.ExitCode(err)
		}
		ctx.UI.Info("%s", i18n.Tf("Resolved %s -> %s", "已解析 %s -> %s", branch, resolved))
		branch = normalizeBaseRef(resolved)
	}
	if err := ctx.Git.CheckRefFormat(branch); err != nil {
		ctx.UI.Error("Invalid branch name: %s.", branch)
		return gitx.ExitCode(err)
	}

	if ctx.Git.LocalBranchExists(branch) {
		return ctx.RunStep("Switch to "+branch, "checkout", branch)
	}

	existsRemote, status, err := ctx.Git.RemoteBranchExists(branch)
	if existsRemote {
		refspec := "refs/heads/" + branch + ":refs/remotes/origin/" + branch
		if code := ctx.RunStep("Fetch origin/"+branch, "fetch", "origin", refspec); code != 0 {
			return code
		}
		return ctx.RunStep("Switch to "+branch+" and track origin/"+branch, "checkout", "--track", "-b", branch, "origin/"+branch)
	}
	if status == 2 {
		ctx.UI.Error("Branch %s not found locally or on origin.", branch)
		return 2
	}
	ctx.UI.Error("Failed to query origin for %s: %v", branch, err)
	return status
}

// Local implements `gkit local <new-branch>`.
func Local(ctx *Context, args []string) int {
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		ctx.PrintUsage("local")
		return 1
	}
	branch := strings.TrimSpace(args[0])
	if err := ctx.Git.CheckRefFormat(branch); err != nil {
		ctx.UI.Error("Invalid branch name: %s.", branch)
		return gitx.ExitCode(err)
	}
	current, _ := ctx.Git.CurrentBranch()
	fromLabel := current
	if fromLabel == "" {
		fromLabel = "HEAD"
	}
	if code := ctx.RunStep("Create and switch to "+branch+" from "+fromLabel, "checkout", "-b", branch); code != 0 {
		return code
	}
	if current != "" {
		_ = ctx.Git.ConfigSetLocal("branch."+branch+".base", current)
	}
	return 0
}

func isProtectedBranch(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	switch lower {
	case "main", "master", "develop", "dev":
		return true
	}
	for _, prefix := range []string{"dev/", "release/", "releases/"} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

func formatBranchDesc(relDate, tag, subject string) string {
	if r := []rune(subject); len(r) > 48 {
		subject = string(r[:45]) + "..."
	}
	var parts []string
	if tag != "" {
		parts = append(parts, tag)
	}
	if relDate != "" {
		parts = append(parts, "("+relDate+")")
	}
	if subject != "" {
		parts = append(parts, subject)
	}
	return strings.Join(parts, " ")
}

// Del implements `gkit del [branch]`: safely deletes a local branch (with force-delete fallback)
// and optionally removes origin/<branch> and recorded branch.<name>.base metadata.
func Del(ctx *Context, args []string) int {
	current, _ := ctx.Git.CurrentBranch()
	branch := ""
	if len(args) > 0 && strings.TrimSpace(args[0]) != "" {
		branch = strings.TrimSpace(args[0])
	} else {
		infos, err := ctx.Git.LocalBranchInfos()
		if err != nil {
			ctx.UI.Error("Failed to list local branches.")
			return gitx.ExitCode(err)
		}
		var opts []ui.SelectOption
		for _, b := range infos {
			if b.Current || b.Name == current {
				continue
			}
			tag := ""
			if b.Track == "[gone]" {
				tag = "[gone]"
			}
			opts = append(opts, ui.SelectOption{
				Value: b.Name,
				Label: b.Name,
				Desc:  formatBranchDesc(b.RelDate, tag, b.Subject),
			})
		}
		if len(opts) == 0 {
			ctx.UI.Info("%s", i18n.T("No other local branches available to delete.", "没有其他可删除的本地分支。"))
			return 0
		}
		selected, ok, err := ctx.UI.SelectOptions(i18n.T("Select local branch to delete", "选择要删除的本地分支"), opts)
		if err != nil {
			ctx.UI.Error("%s", i18n.Tf("Branch selection failed: %v", "选择分支失败：%v", err))
			return 1
		}
		if !ok || selected == "" {
			ctx.UI.Info("%s", i18n.T("Cancelled.", "已取消。"))
			return 0
		}
		branch = selected
	}

	if branch == current {
		ctx.UI.Error("%s", i18n.Tf("Cannot delete the currently checked-out branch %s. Switch to another branch first.", "不能删除当前所在分支 %s，请先切换到其他分支。", branch))
		return 1
	}
	if !ctx.Git.LocalBranchExists(branch) {
		ctx.UI.Error("%s", i18n.Tf("Local branch %s does not exist.", "本地分支 %s 不存在。", branch))
		return 1
	}

	if isProtectedBranch(branch) {
		ok, err := ctx.UI.Confirm(i18n.Tf("Branch %s looks like a primary branch. Delete it anyway? (y/N): ", "分支 %s 疑似主分支，仍要删除吗？(y/N): ", branch))
		if err != nil || !ok {
			ctx.UI.Info("%s", i18n.T("Cancelled.", "已取消。"))
			return 0
		}
	}

	if err := ctx.Git.RunStreamingNoInput("branch", "-d", branch); err != nil {
		ctx.UI.Warn("%s", i18n.Tf("Branch %s is not fully merged.", "分支 %s 尚未完全合并。", branch))
		forceOK, confirmErr := ctx.UI.Confirm(i18n.Tf("Force delete local branch %s with -D? (y/N): ", "是否使用 -D 强制删除本地分支 %s？(y/N): ", branch))
		if confirmErr != nil {
			ctx.UI.Error("%s", i18n.Tf("Failed to read confirmation: %v", "读取确认输入失败：%v", confirmErr))
			return 1
		}
		if !forceOK {
			ctx.UI.Info("%s", i18n.T("Cancelled.", "已取消。"))
			return 0
		}
		if code := ctx.RunStepNoInput(i18n.Tf("Force delete local branch %s", "强制删除本地分支 %s", branch), "branch", "-D", branch); code != 0 {
			return code
		}
	} else {
		ctx.UI.OK("%s", i18n.Tf("Deleted local branch %s.", "已删除本地分支 %s。", branch))
	}
	_ = ctx.Git.ConfigUnsetLocal("branch." + branch + ".base")

	if ctx.Git.HasRemote("origin") {
		existsRemote, _, _ := ctx.Git.RemoteBranchExists(branch)
		if existsRemote {
			delRemote, err := ctx.UI.Confirm(i18n.Tf("Also delete remote branch origin/%s? (y/N): ", "是否同步删除远端分支 origin/%s？(y/N): ", branch))
			if err != nil {
				ctx.UI.Error("%s", i18n.Tf("Failed to read remote confirmation: %v", "读取远端删除确认失败：%v", err))
				return 1
			}
			if delRemote {
				if code := ctx.RunStep(i18n.Tf("Delete remote branch origin/%s", "删除远端分支 origin/%s", branch), "push", "origin", "--delete", branch); code != 0 {
					return code
				}
			}
		}
	}
	return 0
}

// Clean implements `gkit clean [--force|-D]`: prunes origin and deletes merged or [gone] local branches after confirmation.
func Clean(ctx *Context, args []string) int {
	force := false
	for _, arg := range args {
		switch arg {
		case "--force", "-D", "-f":
			force = true
		default:
			ctx.UI.Error("%s", i18n.Tf("Unknown argument %q for clean (supported: --force, -D).", "clean 未知参数 %q（支持：--force、-D）。", arg))
			return 1
		}
	}

	if ctx.Git.HasRemote("origin") {
		if code := ctx.RunStepNoInput("Prune stale origin references", "fetch", "origin", "--prune"); code != 0 {
			return code
		}
	}

	infos, err := ctx.Git.LocalBranchInfos()
	if err != nil {
		ctx.UI.Error("Failed to list local branches.")
		return gitx.ExitCode(err)
	}
	merged, err := ctx.Git.MergedBranches()
	if err != nil {
		ctx.UI.Error("Failed to inspect merged branches.")
		return gitx.ExitCode(err)
	}

	type staleBranch struct {
		info   gitx.BranchInfo
		reason string
	}
	var candidates []staleBranch
	for _, b := range infos {
		if b.Current || isProtectedBranch(b.Name) {
			continue
		}
		isGone := b.Track == "[gone]"
		isMerged := merged[b.Name]
		if !isGone && !isMerged {
			continue
		}
		reason := "[merged]"
		if isGone && isMerged {
			reason = "[gone, merged]"
		} else if isGone {
			reason = "[gone]"
		}
		candidates = append(candidates, staleBranch{info: b, reason: reason})
	}

	if len(candidates) == 0 {
		ctx.UI.Info("%s", i18n.T("No stale or merged local branches to clean.", "没有需要清理的已合入或过期本地分支。"))
		return 0
	}

	maxLen := 0
	for _, c := range candidates {
		if len(c.info.Name) > maxLen {
			maxLen = len(c.info.Name)
		}
	}
	if maxLen > 32 {
		maxLen = 32
	}

	currentBranch, _ := ctx.Git.CurrentBranch()
	if currentBranch == "" {
		currentBranch = "HEAD"
	}
	ctx.UI.Info("%s", i18n.Tf("Found %d stale/merged local branch(es) (merged checked against %s):", "发现 %d 个已合入/过期本地分支（[merged] 相对当前分支 %s 判断）：", len(candidates), currentBranch))
	for i, c := range candidates {
		desc := formatBranchDesc(c.info.RelDate, c.reason, c.info.Subject)
		if ctx.UI.ColorErr {
			fmt.Fprintf(ctx.UI.Err, "  \x1b[33m%2d.\x1b[0m \x1b[1;36m%-*s\x1b[0m  \x1b[2m%s\x1b[0m\n", i+1, maxLen, c.info.Name, desc)
		} else {
			fmt.Fprintf(ctx.UI.Err, "  %2d. %-*s  %s\n", i+1, maxLen, c.info.Name, desc)
		}
	}

	ok, err := ctx.UI.Confirm(i18n.Tf("Delete these %d local branch(es)? (y/N): ", "确认删除这 %d 个本地分支吗？(y/N): ", len(candidates)))
	if err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to read confirmation: %v", "读取确认输入失败：%v", err))
		return 1
	}
	if !ok {
		ctx.UI.Info("%s", i18n.T("Cancelled.", "已取消。"))
		return 0
	}

	deleted := 0
	skipped := 0
	for _, c := range candidates {
		flag := "-d"
		if force {
			flag = "-D"
		}
		if err := ctx.Git.Quiet("branch", flag, c.info.Name); err != nil {
			ctx.UI.Warn("%s", i18n.Tf("Skipped %s (not fully merged into HEAD; use `gkit clean --force` or `gkit del %s`).", "已跳过 %s（尚未完全合入 HEAD；可使用 `gkit clean --force` 或 `gkit del %s` 强制删除）。", c.info.Name, c.info.Name))
			skipped++
			continue
		}
		_ = ctx.Git.ConfigUnsetLocal("branch." + c.info.Name + ".base")
		ctx.UI.OK("%s", i18n.Tf("Deleted %s %s.", "已删除 %s %s。", c.info.Name, c.reason))
		deleted++
	}
	ctx.UI.Info("%s", i18n.Tf("Clean finished: %d deleted, %d skipped.", "清理完成：已删除 %d 个，跳过 %d 个。", deleted, skipped))
	return 0
}
