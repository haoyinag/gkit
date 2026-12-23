package commands

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/haoyinag/gkit/internal/gitx"
	"github.com/haoyinag/gkit/internal/i18n"
	"github.com/haoyinag/gkit/internal/ui"
)

const (
	showMaxLinesPerFile = 25
	showMaxTotalLines   = 100
)

type showFileStat struct {
	Status  string
	Path    string
	Added   string
	Deleted string
	Binary  bool
}

// Show implements `gkit show [commit] [--files|--stat|-s] [--full|-p] [-n count] [-- <path...>]`.
func Show(ctx *Context, args []string) int {
	if !ctx.Git.IsWorkTree() {
		ctx.UI.Error("%s", i18n.T("gkit show must be run inside a Git working tree.", "gkit show 必须在 Git 仓库目录内运行。"))
		return 1
	}

	filesOnly := false
	fullDiff := false
	listCount := 12
	commit := ""
	var paths []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			paths = append(paths, args[i+1:]...)
			break
		}
		switch arg {
		case "--files", "--stat", "-s":
			filesOnly = true
		case "--full", "-p", "--patch":
			fullDiff = true
		case "-n", "--count":
			if i+1 >= len(args) {
				ctx.UI.Error("%s", i18n.T("Missing value for -n/--count.", "缺少 -n/--count 参数值。"))
				return 1
			}
			i++
			n, err := parsePositiveInt(args[i])
			if err != nil {
				ctx.UI.Error("%s", i18n.Tf("Invalid count %q (must be a positive integer).", "无效条数 %q（必须为正整数）。", args[i]))
				return 1
			}
			listCount = n
		default:
			if strings.HasPrefix(arg, "-n=") || strings.HasPrefix(arg, "--count=") {
				raw := arg[strings.IndexByte(arg, '=')+1:]
				n, err := parsePositiveInt(raw)
				if err != nil {
					ctx.UI.Error("%s", i18n.Tf("Invalid count %q (must be a positive integer).", "无效条数 %q（必须为正整数）。", raw))
					return 1
				}
				listCount = n
			} else if strings.HasPrefix(arg, "-") {
				ctx.UI.Error("%s", i18n.Tf("Unknown flag %q for show.", "show 未知参数 %q。", arg))
				return 1
			} else if commit == "" {
				commit = arg
			} else {
				paths = append(paths, arg)
			}
		}
	}

	if commit == "" {
		selected, ok, code := pickCommitInteractive(ctx, listCount)
		if code != 0 {
			return code
		}
		if !ok {
			ctx.UI.Info("%s", i18n.T("Cancelled.", "已取消。"))
			return 0
		}
		commit = selected
	}

	// Verify commit exists and resolve full/short hashes.
	fullHash, err := ctx.Git.Capture("rev-parse", "--verify", "--quiet", commit+"^{commit}")
	if err != nil || strings.TrimSpace(fullHash) == "" {
		ctx.UI.Error("%s", i18n.Tf("Commit %q not found.", "未找到提交 %q。", commit))
		return 1
	}
	fullHash = strings.TrimSpace(fullHash)
	shortHash, err := ctx.Git.Capture("rev-parse", "--short", fullHash)
	if err != nil || strings.TrimSpace(shortHash) == "" {
		shortHash = fullHash
		if len(shortHash) > 7 {
			shortHash = shortHash[:7]
		}
	}
	shortHash = strings.TrimSpace(shortHash)

	isMerge := isMergeCommit(ctx, fullHash)

	// 1. Commit metadata header.
	metaRaw, err := ctx.Git.Capture("show", "--no-patch", "--date=format:%Y-%m-%d %H:%M", "--format=%an%x09%ad%x09%s%x09%b", fullHash)
	if err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to inspect commit %s: %v", "读取提交 %s 失败：%v", shortHash, err))
		return gitx.ExitCode(err)
	}
	metaParts := strings.SplitN(metaRaw, "\t", 4)
	author, dateStr, subject, body := "", "", "", ""
	if len(metaParts) > 0 {
		author = strings.TrimSpace(metaParts[0])
	}
	if len(metaParts) > 1 {
		dateStr = strings.TrimSpace(metaParts[1])
	}
	if len(metaParts) > 2 {
		subject = strings.TrimSpace(metaParts[2])
	}
	if len(metaParts) > 3 {
		body = strings.TrimSpace(metaParts[3])
	}

	cHeading, cHash, cDim, cGreen, cRed, cYellow, cCyan, cReset := "", "", "", "", "", "", "", ""
	if ctx.UI.ColorOut {
		cHeading = "\x1b[1;36m"
		cHash = "\x1b[1;33m"
		cDim = "\x1b[2m"
		cGreen = "\x1b[32m"
		cRed = "\x1b[31m"
		cYellow = "\x1b[33m"
		cCyan = "\x1b[36m"
		cReset = "\x1b[0m"
	}

	mergeBadge := ""
	if isMerge {
		mergeBadge = " " + cYellow + "[merge commit]" + cReset
	}
	fmt.Fprintf(ctx.UI.Out, "%s%s%s  %s%s%s  %s%s%s%s\n",
		cHash, shortHash, cReset,
		cCyan, dateStr, cReset,
		cGreen, author, cReset,
		mergeBadge)
	fmt.Fprintf(ctx.UI.Out, "%s\n", subject)
	if body != "" {
		for _, line := range strings.Split(body, "\n") {
			fmt.Fprintf(ctx.UI.Out, "  %s%s%s\n", cDim, line, cReset)
		}
	}

	// 2. Changed file list (status + added/deleted lines).
	fileStats, err := collectShowFileStats(ctx, fullHash, isMerge, paths)
	if err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to read changed files for %s: %v", "读取提交 %s 的文件清单失败：%v", shortHash, err))
		return gitx.ExitCode(err)
	}

	fmt.Fprintf(ctx.UI.Out, "\n%s%s%s\n", cHeading, i18n.Tf("Changed files (%d):", "变更文件清单（%d 个）：", len(fileStats)), cReset)
	if len(fileStats) == 0 {
		fmt.Fprintf(ctx.UI.Out, "  %s%s%s\n", cDim, i18n.T("(no file changes matched)", "（无匹配的文件变更）"), cReset)
		return 0
	}

	totalAdd, totalDel := 0, 0
	for _, fs := range fileStats {
		statusColor := cYellow
		switch {
		case strings.HasPrefix(fs.Status, "A"):
			statusColor = cGreen
		case strings.HasPrefix(fs.Status, "D"):
			statusColor = cRed
		case strings.HasPrefix(fs.Status, "R"):
			statusColor = cCyan
		}
		statPart := ""
		if fs.Binary {
			statPart = cDim + "binary" + cReset
		} else {
			a, _ := strconv.Atoi(fs.Added)
			d, _ := strconv.Atoi(fs.Deleted)
			totalAdd += a
			totalDel += d
			statPart = fmt.Sprintf("%s+%s%s %s-%s%s", cGreen, fs.Added, cReset, cRed, fs.Deleted, cReset)
		}
		fmt.Fprintf(ctx.UI.Out, "  %s[%-2s]%s %-50s %s\n", statusColor, fs.Status, cReset, fs.Path, statPart)
	}
	fmt.Fprintf(ctx.UI.Out, "  %s%s%s\n",
		cDim,
		i18n.Tf("Summary: %d file(s), +%d / -%d lines", "汇总：%d 个文件，+%d / -%d 行", len(fileStats), totalAdd, totalDel),
		cReset)

	if filesOnly {
		return 0
	}

	// 3. Code diff: full streaming when --full or explicit paths are provided; otherwise compact preview.
	if fullDiff || len(paths) > 0 {
		fmt.Fprintln(ctx.UI.Out)
		diffArgs := buildShowDiffArgs(fullHash, isMerge, paths, true, ctx.UI.ColorOut)
		if err := ctx.Git.RunStreaming(diffArgs...); err != nil {
			return gitx.ExitCode(err)
		}
		return 0
	}

	diffArgs := buildShowDiffArgs(fullHash, isMerge, nil, false, false)
	rawDiff, err := ctx.Git.Capture(diffArgs...)
	if err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to read diff for %s: %v", "读取提交 %s 的代码差异失败：%v", shortHash, err))
		return gitx.ExitCode(err)
	}
	if strings.TrimSpace(rawDiff) == "" {
		return 0
	}

	fmt.Fprintf(ctx.UI.Out, "\n%s%s%s\n", cHeading, i18n.T("Code preview:", "代码改动概览："), cReset)
	truncated := renderCompactDiff(ctx, rawDiff, showMaxLinesPerFile, showMaxTotalLines)
	if truncated {
		fmt.Fprintf(ctx.UI.Out, "\n%s%s%s\n",
			cDim,
			i18n.Tf("... truncated. Run `gkit show %s --full` for complete diff, or `gkit show %s <file>` for a single file.",
				"... 其余内容已截断。运行 `gkit show %s --full` 查看完整代码差异，或 `gkit show %s <文件路径>` 查看单文件完整改动。",
				shortHash, shortHash),
			cReset)
	}
	return 0
}

func pickCommitInteractive(ctx *Context, count int) (string, bool, int) {
	raw, err := ctx.Git.Capture("log", "--max-count="+strconv.Itoa(count), "--date=format:%m-%d %H:%M", "--format=%h%x09%ad%x09%an%x09%s")
	if err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to list recent commits: %v", "获取最近提交记录失败：%v", err))
		return "", false, gitx.ExitCode(err)
	}
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	var options []ui.SelectOption
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 4)
		if len(parts) < 4 {
			continue
		}
		hash, dateStr, author, subject := parts[0], parts[1], parts[2], parts[3]
		options = append(options, ui.SelectOption{
			Value: hash,
			Label: fmt.Sprintf("%s  %s  %s", hash, dateStr, author),
			Desc:  subject,
		})
	}
	if len(options) == 0 {
		ctx.UI.Warn("%s", i18n.T("No commits found in current branch.", "当前分支暂无提交记录。"))
		return "", false, 1
	}
	selected, ok, err := ctx.UI.SelectOptions(i18n.T("Select a commit to inspect", "选择要查看的提交"), options)
	if err != nil {
		ctx.UI.Error("%s", i18n.Tf("Commit selection failed: %v", "选择提交失败：%v", err))
		return "", false, 1
	}
	return selected, ok, 0
}

func isMergeCommit(ctx *Context, fullHash string) bool {
	out, err := ctx.Git.Capture("rev-list", "--parents", "-n", "1", fullHash)
	if err != nil {
		return false
	}
	return len(strings.Fields(out)) > 2
}

func buildShowDiffArgs(fullHash string, isMerge bool, paths []string, full bool, color bool) []string {
	args := []string{"show", "--format="}
	if isMerge {
		args = append(args, "-m", "--first-parent")
	}
	if !full {
		args = append(args, "-U2")
	}
	if color {
		args = append(args, "--color=always")
	} else {
		args = append(args, "--no-color")
	}
	args = append(args, fullHash)
	if len(paths) > 0 {
		args = append(args, "--")
		args = append(args, paths...)
	}
	return args
}

func collectShowFileStats(ctx *Context, fullHash string, isMerge bool, paths []string) ([]showFileStat, error) {
	baseArgs := []string{"show", "--format="}
	if isMerge {
		baseArgs = append(baseArgs, "-m", "--first-parent")
	}

	statusArgs := append(append([]string{}, baseArgs...), "--name-status", fullHash)
	numArgs := append(append([]string{}, baseArgs...), "--numstat", fullHash)
	if len(paths) > 0 {
		statusArgs = append(statusArgs, "--")
		statusArgs = append(statusArgs, paths...)
		numArgs = append(numArgs, "--")
		numArgs = append(numArgs, paths...)
	}

	statusOut, err := ctx.Git.Capture(statusArgs...)
	if err != nil {
		return nil, err
	}
	numOut, err := ctx.Git.Capture(numArgs...)
	if err != nil {
		return nil, err
	}

	type numEntry struct {
		added   string
		deleted string
		binary  bool
	}
	numList := make([]numEntry, 0)
	for _, line := range strings.Split(strings.TrimSpace(numOut), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) < 3 {
			continue
		}
		if parts[0] == "-" && parts[1] == "-" {
			numList = append(numList, numEntry{binary: true})
		} else {
			numList = append(numList, numEntry{added: parts[0], deleted: parts[1]})
		}
	}

	var stats []showFileStat
	idx := 0
	for _, line := range strings.Split(strings.TrimSpace(statusOut), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			continue
		}
		st := strings.TrimSpace(parts[0])
		if len(st) > 1 && (st[0] == 'R' || st[0] == 'C') {
			st = st[:1]
		}
		displayPath := parts[1]
		if len(parts) >= 3 {
			displayPath = parts[1] + " -> " + parts[2]
		}
		entry := showFileStat{
			Status:  st,
			Path:    displayPath,
			Added:   "0",
			Deleted: "0",
		}
		if idx < len(numList) {
			entry.Added = numList[idx].added
			entry.Deleted = numList[idx].deleted
			entry.Binary = numList[idx].binary
		}
		idx++
		stats = append(stats, entry)
	}
	return stats, nil
}

func isNoisyDiffFile(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	switch base {
	case "go.sum", "package-lock.json", "yarn.lock", "pnpm-lock.yaml", "cargo.lock", "composer.lock", "poetry.lock":
		return true
	}
	return strings.HasSuffix(base, ".min.js") || strings.HasSuffix(base, ".min.css")
}

func renderCompactDiff(ctx *Context, rawDiff string, maxPerFile, maxTotal int) bool {
	cHeader, cHunk, cAdd, cDel, cDim, cReset := "", "", "", "", "", ""
	if ctx.UI.ColorOut {
		cHeader = "\x1b[1;37m"
		cHunk = "\x1b[36m"
		cAdd = "\x1b[32m"
		cDel = "\x1b[31m"
		cDim = "\x1b[2m"
		cReset = "\x1b[0m"
	}

	lines := strings.Split(rawDiff, "\n")
	totalPrinted := 0
	fileLines := 0
	currentFile := ""
	skipFileBody := false
	fileTruncatedNoted := false
	anyTruncated := false

	for _, line := range lines {
		if strings.HasPrefix(line, "diff --git ") {
			if totalPrinted >= maxTotal {
				anyTruncated = true
				break
			}
			fileLines = 0
			skipFileBody = false
			fileTruncatedNoted = false
			currentFile = extractDiffFilePath(line)
			fmt.Fprintf(ctx.UI.Out, "%s%s%s\n", cHeader, line, cReset)
			totalPrinted++
			if isNoisyDiffFile(currentFile) {
				fmt.Fprintf(ctx.UI.Out, "  %s%s%s\n", cDim, i18n.T("(lockfile/minified diff omitted; use --full to view)", "（已省略 lockfile/压缩文件 diff；加 --full 查看全文）"), cReset)
				skipFileBody = true
				anyTruncated = true
				totalPrinted++
			}
			continue
		}

		if skipFileBody {
			continue
		}
		// Skip verbose index/mode header lines in compact mode.
		if strings.HasPrefix(line, "index ") || strings.HasPrefix(line, "--- ") || strings.HasPrefix(line, "+++ ") {
			continue
		}
		if strings.HasPrefix(line, "Binary files ") {
			fmt.Fprintf(ctx.UI.Out, "  %s%s%s\n", cDim, line, cReset)
			totalPrinted++
			skipFileBody = true
			continue
		}

		if totalPrinted >= maxTotal {
			anyTruncated = true
			break
		}
		if fileLines >= maxPerFile {
			if !fileTruncatedNoted {
				fmt.Fprintf(ctx.UI.Out, "  %s%s%s\n", cDim, i18n.T("... (file diff truncated)", "...（该文件后续改动已截断）"), cReset)
				fileTruncatedNoted = true
				anyTruncated = true
			}
			continue
		}

		switch {
		case strings.HasPrefix(line, "@@"):
			fmt.Fprintf(ctx.UI.Out, "%s%s%s\n", cHunk, line, cReset)
		case strings.HasPrefix(line, "+"):
			fmt.Fprintf(ctx.UI.Out, "%s%s%s\n", cAdd, line, cReset)
		case strings.HasPrefix(line, "-"):
			fmt.Fprintf(ctx.UI.Out, "%s%s%s\n", cDel, line, cReset)
		default:
			fmt.Fprintln(ctx.UI.Out, line)
		}
		fileLines++
		totalPrinted++
	}
	return anyTruncated
}

func extractDiffFilePath(diffLine string) string {
	// Format: diff --git a/path/to/file b/path/to/file
	fields := strings.Fields(diffLine)
	if len(fields) >= 4 {
		return strings.TrimPrefix(fields[3], "b/")
	}
	return diffLine
}
