package cli_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/haoyinag/gkit/internal/commands"
	"github.com/haoyinag/gkit/internal/shell"
)

func TestShellCacheMetaAndProfileRemoval(t *testing.T) {
	script, err := shell.GenerateInit("bash", shell.InitOptions{
		WithG:     true,
		WithCamel: false,
		MenuTab:   false,
		Version:   "0.4.0",
	})
	if err != nil {
		t.Fatalf("GenerateInit bash failed: %v", err)
	}
	meta := shell.ParseCacheMeta(script)
	if !meta.HasHeader || meta.Version != "0.4.0" || !meta.WithG || meta.WithCamel || meta.MenuTab {
		t.Fatalf("unexpected parsed meta: %+v", meta)
	}

	// Legacy script without header should infer options from contents.
	legacy := "# gkit PowerShell integration\nfunction g { gkit @args }\n# Optional camelCase compatibility wrappers\nSet-PSReadLineKeyHandler -Key Tab -Function MenuComplete\n"
	legacyMeta := shell.ParseCacheMeta(legacy)
	if legacyMeta.HasHeader || !legacyMeta.WithG || !legacyMeta.WithCamel || !legacyMeta.MenuTab {
		t.Fatalf("unexpected legacy meta: %+v", legacyMeta)
	}

	// Upsert and idempotent removal must preserve unrelated user profile lines.
	profile := filepath.Join(t.TempDir(), ".bashrc")
	initial := "export EDITOR=vim\n"
	writeTestFile(t, profile, initial)

	line, err := shell.InitLine("bash", shell.InitOptions{})
	if err != nil {
		t.Fatalf("InitLine: %v", err)
	}
	if updated, err := shell.UpsertProfileBlock(profile, line); err != nil || !updated {
		t.Fatalf("UpsertProfileBlock failed: updated=%v err=%v", updated, err)
	}
	if removed, err := shell.RemoveProfileBlock(profile); err != nil || !removed {
		t.Fatalf("RemoveProfileBlock failed: removed=%v err=%v", removed, err)
	}
	got, err := os.ReadFile(profile)
	if err != nil {
		t.Fatalf("read profile: %v", err)
	}
	if string(got) != initial {
		t.Fatalf("profile mismatch after remove:\ngot:  %q\nwant: %q", string(got), initial)
	}
	// Second removal must be a no-op.
	if removed, err := shell.RemoveProfileBlock(profile); err != nil || removed {
		t.Fatalf("expected idempotent second removal, got removed=%v err=%v", removed, err)
	}
}

func TestUpgradeHelpersAndCheck(t *testing.T) {
	cases := []struct {
		path string
		want commands.InstallSource
	}{
		{"/opt/homebrew/Cellar/gkit/0.3.0/bin/gkit", commands.InstallSourceHomebrew},
		{`C:\Users\alex\scoop\apps\gkit\current\gkit.exe`, commands.InstallSourceScoop},
		{`C:\Users\alex\AppData\Local\Microsoft\WinGet\Packages\haoyinag.gkit\gkit.exe`, commands.InstallSourceWinget},
		{`C:\Users\alex\AppData\Local\gkit\bin\gkit.exe`, commands.InstallSourceStandalone},
	}
	for _, tc := range cases {
		if got := commands.DetectInstallSource(tc.path); got != tc.want {
			t.Errorf("DetectInstallSource(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}

	if commands.CompareSemver("0.3.0", "0.4.0") >= 0 {
		t.Fatalf("expected 0.3.0 < 0.4.0")
	}
	if commands.CompareSemver("v0.4.0", "0.4.0") != 0 {
		t.Fatalf("expected v0.4.0 == 0.4.0")
	}
	if commands.CompareSemver("0.4.0-rc1", "0.4.0") >= 0 {
		t.Fatalf("expected pre-release < stable")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/latest" {
			fmt.Fprintln(w, "v9.9.9")
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	env := setupGitEnv(t)
	t.Setenv("GKIT_UPGRADE_BASE_URL", srv.URL)
	code, _, stderr := env.run("", "upgrade", "--check")
	if code != 0 {
		t.Fatalf("upgrade --check failed: code=%d err=%s", code, stderr)
	}
	if !strings.Contains(stderr, "v9.9.9") {
		t.Fatalf("expected v9.9.9 in check output, got: %s", stderr)
	}
}

func TestShowCommitFilesPreviewAndMerge(t *testing.T) {
	env := setupGitEnv(t)

	// Commit with added file, modified file, and noisy go.sum.
	writeTestFile(t, filepath.Join(env.workDir, "README.md"), "initial\nupdated line\n")
	writeTestFile(t, filepath.Join(env.workDir, "app.go"), "package main\nfunc main() {}\n")
	writeTestFile(t, filepath.Join(env.workDir, "go.sum"), "example.com/mod v1.0.0 h1:abc=\n")
	mustGit(t, env.workDir, "add", "README.md", "app.go", "go.sum")
	mustGit(t, env.workDir, "commit", "-m", "feat: add app and update readme")
	commitHash := mustGit(t, env.workDir, "rev-parse", "--short", "HEAD")

	// Default mode: metadata + file list + compact preview (go.sum omitted).
	code, out, stderr := env.run("", "show", commitHash)
	if code != 0 {
		t.Fatalf("gkit show failed: code=%d err=%s", code, stderr)
	}
	for _, want := range []string{commitHash, "feat: add app and update readme", "Changed files (3):", "README.md", "app.go", "go.sum", "Code preview:", "lockfile/minified diff omitted"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in show output:\n%s", want, out)
		}
	}

	// --files mode: only file list, no diff preview.
	code, out, stderr = env.run("", "show", commitHash, "--files")
	if code != 0 {
		t.Fatalf("gkit show --files failed: code=%d err=%s", code, stderr)
	}
	if strings.Contains(out, "Code preview:") || strings.Contains(out, "diff --git") {
		t.Fatalf("expected no diff in --files mode, got:\n%s", out)
	}

	// Single file filter: shows full diff for app.go only.
	code, out, stderr = env.run("", "show", commitHash, "app.go")
	if code != 0 {
		t.Fatalf("gkit show <hash> <file> failed: code=%d err=%s", code, stderr)
	}
	if !strings.Contains(out, "Changed files (1):") || !strings.Contains(out, "func main()") {
		t.Fatalf("expected single-file diff for app.go, got:\n%s", out)
	}

	// Interactive mode (no commit arg): select item 1 from stdin.
	code, out, stderr = env.run("1\n", "show")
	if code != 0 {
		t.Fatalf("interactive gkit show failed: code=%d err=%s", code, stderr)
	}
	if !strings.Contains(out, commitHash) {
		t.Fatalf("expected selected commit %s in output, got:\n%s", commitHash, out)
	}

	// Merge commit handling.
	mustGit(t, env.workDir, "checkout", "-b", "feature/alex/merge-demo")
	writeTestFile(t, filepath.Join(env.workDir, "merged.txt"), "from feature\n")
	mustGit(t, env.workDir, "add", "merged.txt")
	mustGit(t, env.workDir, "commit", "-m", "feat: add merged.txt")
	mustGit(t, env.workDir, "checkout", "main")
	mustGit(t, env.workDir, "merge", "--no-ff", "feature/alex/merge-demo", "-m", "merge: feature demo")
	mergeHash := mustGit(t, env.workDir, "rev-parse", "--short", "HEAD")

	code, out, stderr = env.run("", "show", mergeHash, "--files")
	if code != 0 {
		t.Fatalf("gkit show merge commit failed: code=%d err=%s", code, stderr)
	}
	if !strings.Contains(out, "[merge commit]") || !strings.Contains(out, "merged.txt") {
		t.Fatalf("expected merge badge and merged.txt in output, got:\n%s", out)
	}

	// Invalid commit hash returns non-zero.
	code, _, stderr = env.run("", "show", "deadbeef99999")
	if code == 0 || !strings.Contains(stderr, "not found") {
		t.Fatalf("expected non-zero error for invalid commit, got code=%d err=%s", code, stderr)
	}
}

func TestListCompactVerboseAndFilter(t *testing.T) {
	env := setupGitEnv(t)

	// Default compact view hides Usage/Example blocks and internal `complete`.
	code, compactOut, stderr := env.run("", "list")
	if code != 0 {
		t.Fatalf("gkit list failed: code=%d err=%s", code, stderr)
	}
	if strings.Contains(compactOut, "Usage:") || strings.Contains(compactOut, "Example:") {
		t.Fatalf("compact list should not expand Usage/Example:\n%s", compactOut)
	}
	if strings.Contains(compactOut, "  complete") {
		t.Fatalf("compact list should hide internal complete command:\n%s", compactOut)
	}
	if !strings.Contains(compactOut, "show (gShow)") || !strings.Contains(compactOut, "upgrade (gUpgrade)") {
		t.Fatalf("expected show and upgrade in compact list:\n%s", compactOut)
	}

	// Verbose mode expands Usage/Args/Example and includes complete.
	code, verboseOut, _ := env.run("", "list", "-v")
	if code != 0 || !strings.Contains(verboseOut, "Usage:") || !strings.Contains(verboseOut, "complete") {
		t.Fatalf("expected verbose list with Usage and complete, got code=%d\n%s", code, verboseOut)
	}

	// Keyword filter narrows output.
	code, filteredOut, _ := env.run("", "list", "show")
	if code != 0 || !strings.Contains(filteredOut, "show (gShow)") || strings.Contains(filteredOut, "merge (gMerge)") {
		t.Fatalf("unexpected filtered list output:\n%s", filteredOut)
	}

	// Unmatched filter returns non-zero with warning.
	code, _, stderr = env.run("", "list", "no-such-command-xyz")
	if code == 0 || !strings.Contains(stderr, "No commands matched") {
		t.Fatalf("expected non-zero warning for unmatched filter, got code=%d err=%s", code, stderr)
	}
}

func TestMacOSShellUXGeneration(t *testing.T) {
	zshScript, err := shell.GenerateInit("zsh", shell.InitOptions{WithG: true, WithCamel: true, Version: "0.4.0"})
	if err != nil {
		t.Fatalf("GenerateInit zsh failed: %v", err)
	}
	for _, want := range []string{
		`"$HOME/.local/bin/gkit"`,
		"compinit -i",
		"zmodload -i zsh/complist",
		"setopt AUTO_MENU",
		"zstyle ':completion:*:(gkit|gk|g|-command-):*' menu select=1",
		"reverse-menu-complete",
		"zstyle ':completion:*:-command-:*:functions' matcher 'm:{a-zA-Z}={A-Za-z}'",
		"_gkit_zsh_command()",
		"compdef _gkit_zsh_command -command-",
		"'gLog:",
		"'gShow:",
	} {
		if !strings.Contains(zshScript, want) {
			t.Errorf("expected %q in generated zsh script", want)
		}
	}

	bashScript, err := shell.GenerateInit("bash", shell.InitOptions{WithG: true, WithCamel: true, Version: "0.4.0"})
	if err != nil {
		t.Fatalf("GenerateInit bash failed: %v", err)
	}
	for _, want := range []string{
		`"$HOME/.local/bin/gkit"`,
		"selected=0",
		"$'\\t'",
		"k2 == 'A' || $k2 == 'Z'",
		"bind 'set completion-ignore-case on'",
		"bind 'set show-all-if-ambiguous on'",
		"if [[ -t 0 && -t 2 ]]; then",
	} {
		if !strings.Contains(bashScript, want) {
			t.Errorf("expected %q in generated bash script", want)
		}
	}
	if strings.Contains(bashScript, "Number >") || strings.Contains(bashScript, "编号 >") {
		t.Errorf("bash menu should not render legacy number prompt")
	}

	// PowerShell init enables MenuComplete by default, and --no-menu-tab disables it.
	env := setupGitEnv(t)
	code, psDefault, stderr := env.run("", "init", "powershell")
	if code != 0 || !strings.Contains(psDefault, "Set-PSReadLineKeyHandler -Key Tab -Function MenuComplete") {
		t.Fatalf("expected default powershell init to enable MenuComplete, got code=%d err=%s", code, stderr)
	}
	code, psNoMenu, stderr := env.run("", "init", "powershell", "--no-menu-tab")
	if code != 0 || strings.Contains(psNoMenu, "Set-PSReadLineKeyHandler -Key Tab -Function MenuComplete") {
		t.Fatalf("expected --no-menu-tab to omit MenuComplete, got code=%d err=%s", code, stderr)
	}

	// Clink init includes descriptions, select-complete tip, and camelCase branch matcher.
	clinkScript, err := shell.GenerateInit("clink", shell.InitOptions{WithG: true, WithCamel: true, Version: "0.4.0"})
	if err != nil {
		t.Fatalf("GenerateInit clink failed: %v", err)
	}
	for _, want := range []string{
		"clink-select-complete",
		":adddescriptions(",
		`clink.argmatcher("gChange"):addarg(local_branches)`,
	} {
		if !strings.Contains(clinkScript, want) {
			t.Errorf("expected %q in generated clink script", want)
		}
	}
}

func TestBaseBranchReflogCreatedFromPriority(t *testing.T) {
	env := setupGitEnv(t)

	// Prepare remote branch origin/dev/v3.12.0 and an unrelated feature branch.
	mustGit(t, env.workDir, "checkout", "-b", "dev/v3.12.0")
	writeTestFile(t, filepath.Join(env.workDir, "dev.txt"), "dev\n")
	mustGit(t, env.workDir, "add", "dev.txt")
	mustGit(t, env.workDir, "commit", "-m", "chore: init dev/v3.12.0")
	mustGit(t, env.workDir, "push", "-u", "origin", "dev/v3.12.0")

	mustGit(t, env.workDir, "checkout", "main")
	mustGit(t, env.workDir, "checkout", "-b", "feature/alex/unrelated-task")

	// While standing on feature/alex/unrelated-task, create bugfix branch from origin/dev/v3.12.0.
	mustGit(t, env.workDir, "checkout", "-b", "bugfix/alex/fix-01", "origin/dev/v3.12.0")
	code, out, stderr := env.run("", "base")
	if code != 0 || strings.TrimSpace(out) != "dev/v3.12.0" {
		t.Fatalf("expected base 'dev/v3.12.0' from branch reflog (not unrelated feature branch), got code=%d out=%q err=%q", code, out, stderr)
	}

	// Plain `git checkout -b` without explicit start-point writes "Created from HEAD";
	// strict exact-source mode must refuse to guess from HEAD reflog.
	mustGit(t, env.workDir, "checkout", "-b", "feature/alex/from-head")
	code, out, stderr = env.run("", "base")
	if code == 0 || out != "" || !strings.Contains(stderr, "gkit base --set") {
		t.Fatalf("expected strict error with --set guidance for implicit HEAD branch, got code=%d out=%q err=%q", code, out, stderr)
	}

	// Creating from a raw commit SHA must also refuse to guess from HEAD reflog.
	headSHA := mustGit(t, env.workDir, "rev-parse", "HEAD")
	mustGit(t, env.workDir, "checkout", "-b", "feature/alex/from-sha", headSHA)
	code, out, stderr = env.run("", "base")
	if code == 0 || out != "" {
		t.Fatalf("expected strict error for SHA-created branch, got code=%d out=%q err=%q", code, out, stderr)
	}

	// Tracking a remote-only branch must NOT misidentify the previously checked-out branch as base.
	mustGit(t, env.workDir, "checkout", "main")
	mustGit(t, env.workDir, "checkout", "-b", "feature/maya/remote-tracked")
	mustGit(t, env.workDir, "push", "-u", "origin", "feature/maya/remote-tracked")
	mustGit(t, env.workDir, "checkout", "dev/v3.12.0")
	mustGit(t, env.workDir, "branch", "-D", "feature/maya/remote-tracked")
	code, _, stderr = env.run("", "change", "feature/maya/remote-tracked")
	if code != 0 {
		t.Fatalf("expected change to track remote branch, got code=%d err=%s", code, stderr)
	}
	code, out, stderr = env.run("", "base")
	if code == 0 || out != "" {
		t.Fatalf("expected strict error for remote-tracked branch without base config, got code=%d out=%q err=%q", code, out, stderr)
	}

	// `gkit base --set` validates and records branch.<cur>.base, and rejects invalid values.
	if code, _, _ := env.run("", "base", "--set", "feature/maya/remote-tracked"); code == 0 {
		t.Fatalf("expected --set self to fail")
	}
	if code, _, _ := env.run("", "base", "--set", "-bad"); code == 0 {
		t.Fatalf("expected --set leading-dash to fail")
	}
	if code, _, _ := env.run("", "base", "--set", "HEAD"); code == 0 {
		t.Fatalf("expected --set HEAD to fail")
	}
	if code, _, _ := env.run("", "base", "--set", "bad..name"); code == 0 {
		t.Fatalf("expected --set invalid ref format to fail")
	}
	code, out, stderr = env.run("", "base", "--set", "origin/release/v1.0")
	if code != 0 || out != "" {
		t.Fatalf("expected --set to succeed with clean stdout, got code=%d out=%q err=%q", code, out, stderr)
	}
	code, out, stderr = env.run("", "base")
	if code != 0 || strings.TrimSpace(out) != "release/v1.0" {
		t.Fatalf("expected normalized base 'release/v1.0' after --set, got code=%d out=%q err=%q", code, out, stderr)
	}

	// Corrupted branch.<cur>.base in git config must fail instead of falling back to reflog.
	mustGit(t, env.workDir, "config", "--local", "branch.bugfix/alex/fix-01.base", "bugfix/alex/fix-01")
	mustGit(t, env.workDir, "checkout", "bugfix/alex/fix-01")
	code, out, stderr = env.run("", "base")
	if code == 0 || out != "" || !strings.Contains(stderr, "invalid branch.") {
		t.Fatalf("expected invalid config error, got code=%d out=%q err=%q", code, out, stderr)
	}
}

func TestSemanticGuardsAndLogAuthorModes(t *testing.T) {
	env := setupGitEnv(t)

	// Add a commit by another teammate Maya so we can test default/all/teammate log modes.
	writeTestFile(t, filepath.Join(env.workDir, "maya.txt"), "maya\n")
	mustGit(t, env.workDir, "add", "maya.txt")
	mustGit(t, env.workDir, "-c", "user.name=Maya Lin", "-c", "user.email=maya@example.com", "commit", "-m", "feat: maya change")

	// Default `gkit log` shows only current user (Alex) and explains the filter on stderr.
	code, out, stderr := env.run("", "log", "5")
	if code != 0 || strings.Contains(out, "maya change") || !strings.Contains(stderr, "gkit log -a") {
		t.Fatalf("expected default log to show only Alex with hint, got code=%d out=%q err=%q", code, out, stderr)
	}

	// `gkit log -a` and `gkit log all 5` show commits from all authors.
	code, out, _ = env.run("", "log", "-a", "5")
	if code != 0 || !strings.Contains(out, "maya change") || !strings.Contains(out, "initial commit") {
		t.Fatalf("expected `gkit log -a` to show all authors, got code=%d out=%q", code, out)
	}
	code, out, _ = env.run("", "log", "all", "5")
	if code != 0 || !strings.Contains(out, "maya change") {
		t.Fatalf("expected `gkit log all 5` to show all authors, got code=%d out=%q", code, out)
	}

	// `gkit log maya` matches case-insensitively and shows only Maya's commits.
	code, out, _ = env.run("", "log", "maya")
	if code != 0 || !strings.Contains(out, "maya change") || strings.Contains(out, "initial commit") {
		t.Fatalf("expected `gkit log maya` to filter Maya case-insensitively, got code=%d out=%q", code, out)
	}

	// Chinese locale `gkit log maya` must format count and author without Go fmt placeholder mismatches.
	t.Setenv("GKIT_LANG", "zh")
	code, _, stderr = env.run("", "log", "maya", "5")
	if code != 0 || strings.Contains(stderr, "%!") || !strings.Contains(stderr, "5") || !strings.Contains(stderr, "maya") {
		t.Fatalf("expected clean zh log message without fmt error, got code=%d err=%q", code, stderr)
	}
	t.Setenv("GKIT_LANG", "en")

	// Running `gkit log` outside a Git working tree must fail with a clear error (never silently).
	nonGitDir := t.TempDir()
	nonGitEnv := &testEnv{t: t, workDir: nonGitDir}
	code, out, stderr = nonGitEnv.run("", "log")
	if code == 0 || out != "" || !strings.Contains(stderr, "Git working tree") {
		t.Fatalf("expected non-zero worktree error for `gkit log` outside repo, got code=%d out=%q err=%q", code, out, stderr)
	}

	// Cross-machine scenario: local user.name differs from historical commit author name,
	// but user.email matches -> default `gkit log` still finds the commit via OR match.
	mustGit(t, env.workDir, "config", "user.name", "Alex Different Display Name")
	code, out, stderr = env.run("", "log", "5")
	if code != 0 || !strings.Contains(out, "initial commit") || strings.Contains(out, "maya change") {
		t.Fatalf("expected default log to match by user.email when user.name differs, got code=%d out=%q err=%q", code, out, stderr)
	}
	mustGit(t, env.workDir, "config", "user.name", "Alex")

	// Empty match prints a clear hint on stderr instead of silent empty output.
	code, out, stderr = env.run("", "log", "nonexistent-member")
	if code != 0 || strings.TrimSpace(out) != "" || !strings.Contains(stderr, "No commits matched") {
		t.Fatalf("expected empty-match hint on stderr, got code=%d out=%q err=%q", code, out, stderr)
	}

	// `gkit local` records branch.<name>.base.
	code, _, stderr = env.run("", "local", "feature/alex/local-tracked")
	if code != 0 {
		t.Fatalf("gkit local failed: code=%d err=%s", code, stderr)
	}
	code, out, _ = env.run("", "base")
	if code != 0 || strings.TrimSpace(out) != "main" {
		t.Fatalf("expected local branch base 'main', got code=%d out=%q", code, out)
	}

	// `gkit merge` rejects unknown flags and supports origin/ prefix + local-only branches.
	if code, _, _ := env.run("", "merge", "--no-ff"); code == 0 {
		t.Fatalf("expected merge to reject unknown flag --no-ff")
	}
	if code, _, stderr := env.run("", "merge", "origin/main"); code != 0 {
		t.Fatalf("expected `gkit merge origin/main` to normalize origin/ and succeed, got code=%d err=%s", code, stderr)
	}

	// `gkit save`, `gkit clean`, and `gkit graph` reject invalid/unknown flags.
	if code, _, _ := env.run("", "save", "msg", "--amend"); code == 0 {
		t.Fatalf("expected save to reject unknown flag --amend")
	}
	if code, _, _ := env.run("", "clean", "--dry-run"); code == 0 {
		t.Fatalf("expected clean to reject unknown flag --dry-run")
	}
	if code, _, _ := env.run("", "graph", "notanumber"); code == 0 {
		t.Fatalf("expected graph to reject non-numeric count")
	}

	// `gkit change origin/main` normalizes origin/ prefix cleanly.
	if code, _, stderr := env.run("", "change", "origin/main"); code != 0 {
		t.Fatalf("expected change origin/main to succeed, got code=%d err=%s", code, stderr)
	}

	// `gkit force` on protected branch `main` prompts with protected warning and cancels cleanly on 'n'.
	code, _, stderr = env.run("n\n", "force")
	if code != 0 || !strings.Contains(stderr, "protected/shared branch") || !strings.Contains(stderr, "cancelled") {
		t.Fatalf("expected force on main to warn protected branch and cancel cleanly, got code=%d err=%s", code, stderr)
	}

	// `gkit force` on a regular feature branch also requires confirmation by default.
	mustGit(t, env.workDir, "checkout", "feature/alex/local-tracked")
	code, _, stderr = env.run("n\n", "force")
	if code != 0 || !strings.Contains(stderr, "Confirm force-push to feature/alex/local-tracked") || !strings.Contains(stderr, "cancelled") {
		t.Fatalf("expected force on feature branch to prompt and cancel cleanly, got code=%d err=%s", code, stderr)
	}
	mustGit(t, env.workDir, "checkout", "main")

	// `gkit undo` on pushed commit warns and cancels cleanly on 'n'.
	mustGit(t, env.workDir, "push", "origin", "main")
	code, _, stderr = env.run("n\n", "undo")
	if code != 0 || !strings.Contains(stderr, "pushed to a remote branch") {
		t.Fatalf("expected undo on pushed commit to warn and cancel, got code=%d err=%s", code, stderr)
	}
}
