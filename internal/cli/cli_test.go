package cli_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/haoyinag/gkit/internal/cli"
	"github.com/haoyinag/gkit/internal/commands"
	"github.com/haoyinag/gkit/internal/gitx"
	"github.com/haoyinag/gkit/internal/shell"
	"github.com/haoyinag/gkit/internal/ui"
)

type testEnv struct {
	t         *testing.T
	workDir   string
	originDir string
}

func setupGitEnv(t *testing.T) *testEnv {
	t.Helper()
	t.Setenv("GKIT_LANG", "en")
	root := t.TempDir()
	originDir := filepath.Join(root, "origin.git")
	workDir := filepath.Join(root, "work")

	mustGit(t, root, "init", "--bare", originDir)
	mustGit(t, root, "init", "-b", "main", workDir)
	mustGit(t, workDir, "config", "user.name", "Alex Rivera")
	mustGit(t, workDir, "config", "user.email", "alex@example.com")
	mustGit(t, workDir, "remote", "add", "origin", originDir)

	writeTestFile(t, filepath.Join(workDir, "README.md"), "initial\n")
	mustGit(t, workDir, "add", "README.md")
	mustGit(t, workDir, "commit", "-m", "chore: initial commit")
	mustGit(t, workDir, "push", "-u", "origin", "main")

	return &testEnv{t: t, workDir: workDir, originDir: originDir}
}

func mustGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s failed: %v\n%s", args, dir, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func (e *testEnv) run(stdin string, args ...string) (int, string, string) {
	e.t.Helper()
	var stdout, stderr bytes.Buffer
	in := strings.NewReader(stdin)
	printer := &ui.Printer{
		In:       in,
		Out:      &stdout,
		Err:      &stderr,
		ColorErr: false,
		ColorOut: false,
	}
	ctx := &commands.Context{
		Git: &gitx.Runner{
			Dir: e.workDir,
			In:  in,
			Out: &stdout,
			Err: &stderr,
		},
		UI:                printer,
		CaseInsensitiveFS: true,
		CopyClipboard: func(s string) error {
			return nil
		},
	}
	code := cli.Run(ctx, args)
	return code, stdout.String(), stderr.String()
}

func TestBaseRecordedAndReflogFallback(t *testing.T) {
	env := setupGitEnv(t)

	// `gkit current` prints current branch cleanly to stdout.
	code, out, stderr := env.run("", "current")
	if code != 0 || strings.TrimSpace(out) != "main" || stderr != "" {
		t.Fatalf("expected current 'main' (code 0, empty stderr), got code=%d out=%q err=%q", code, out, stderr)
	}

	// Create branch via plain git checkout -b with explicit start-point so branch reflog records exact source.
	mustGit(t, env.workDir, "checkout", "-b", "feature/alex/reflog-only", "main")
	code, out, _ = env.run("", "base")
	if code != 0 || strings.TrimSpace(out) != "main" {
		t.Fatalf("expected exact branch reflog base 'main' (code 0), got code=%d out=%q", code, out)
	}

	// Explicit branch.<name>.base takes precedence over reflog.
	mustGit(t, env.workDir, "config", "--local", "branch.feature/alex/reflog-only.base", "release/v1")
	code, out, _ = env.run("", "base")
	if code != 0 || strings.TrimSpace(out) != "release/v1" {
		t.Fatalf("expected recorded base 'release/v1', got code=%d out=%q", code, out)
	}

	// Detached HEAD fails non-zero and keeps stdout empty for both `base` and `current`.
	head := mustGit(t, env.workDir, "rev-parse", "HEAD")
	mustGit(t, env.workDir, "checkout", "--detach", head)
	code, out, stderr = env.run("", "base")
	if code == 0 || out != "" || stderr == "" {
		t.Fatalf("expected non-zero exit with clean stdout on detached HEAD, got code=%d out=%q err=%q", code, out, stderr)
	}
	code, out, stderr = env.run("", "current")
	if code == 0 || out != "" || stderr == "" {
		t.Fatalf("expected current to fail on detached HEAD with clean stdout, got code=%d out=%q err=%q", code, out, stderr)
	}
}

func TestSetupUpsertProfileBlockIdempotent(t *testing.T) {
	profile := filepath.Join(t.TempDir(), "profile.ps1")
	line1 := "gkit init powershell | Out-String | Invoke-Expression"
	line2 := "gkit init powershell --with-g | Out-String | Invoke-Expression"

	updated, err := shell.UpsertProfileBlock(profile, line1)
	if err != nil || !updated {
		t.Fatalf("first upsert expected updated=true, got updated=%v err=%v", updated, err)
	}
	// Second identical call should be a no-op.
	updated, err = shell.UpsertProfileBlock(profile, line1)
	if err != nil || updated {
		t.Fatalf("second identical upsert expected updated=false, got updated=%v err=%v", updated, err)
	}
	// Updating flags replaces the fenced block in place without duplicating.
	updated, err = shell.UpsertProfileBlock(profile, line2)
	if err != nil || !updated {
		t.Fatalf("updated flags upsert expected updated=true, got updated=%v err=%v", updated, err)
	}
	raw, err := os.ReadFile(profile)
	if err != nil {
		t.Fatalf("read profile: %v", err)
	}
	content := string(raw)
	if strings.Count(content, "# >>> gkit initialize >>>") != 1 || !strings.Contains(content, line2) {
		t.Fatalf("unexpected profile content:\n%s", content)
	}

	// SetupProfile writes both the static cached script and profile hook idempotently.
	bashDir := t.TempDir()
	bashProfile := filepath.Join(bashDir, ".bashrc")
	bashCache := filepath.Join(bashDir, "init.bash")
	bashLine, err := shell.InitLine("bash", shell.InitOptions{WithG: true, WithCamel: true})
	if err != nil {
		t.Fatalf("InitLine bash: %v", err)
	}
	script1, _ := shell.GenerateInit("bash", shell.InitOptions{WithG: false, WithCamel: true})
	script2, _ := shell.GenerateInit("bash", shell.InitOptions{WithG: true, WithCamel: true})

	updated, err = shell.SetupProfile("bash", bashProfile, bashCache, script1, bashLine)
	if err != nil || !updated {
		t.Fatalf("first SetupProfile expected updated=true, got updated=%v err=%v", updated, err)
	}
	updated, err = shell.SetupProfile("bash", bashProfile, bashCache, script1, bashLine)
	if err != nil || updated {
		t.Fatalf("second identical SetupProfile expected updated=false, got updated=%v err=%v", updated, err)
	}
	updated, err = shell.SetupProfile("bash", bashProfile, bashCache, script2, bashLine)
	if err != nil || !updated {
		t.Fatalf("cache-changed SetupProfile expected updated=true, got updated=%v err=%v", updated, err)
	}
}

func TestNewCreateCancelArchiveAndMultiConflict(t *testing.T) {
	env := setupGitEnv(t)

	// 1. Cancel creation.
	code, _, _ := env.run("n\n", "new", "feature/alex/cancelled")
	if code != 0 {
		t.Fatalf("expected cancel to exit 0, got %d", code)
	}
	if got := mustGit(t, env.workDir, "branch", "--show-current"); got != "main" {
		t.Fatalf("expected to stay on main after cancel, got %q", got)
	}

	// 2. Create branch, skip push, verify base recorded.
	code, _, _ = env.run("y\nn\n", "new", "feature/alex")
	if code != 0 {
		t.Fatalf("expected create to succeed, got %d", code)
	}
	if got := mustGit(t, env.workDir, "branch", "--show-current"); got != "feature/alex" {
		t.Fatalf("expected current branch feature/alex, got %q", got)
	}
	if got := mustGit(t, env.workDir, "config", "--get", "branch.feature/alex.base"); got != "main" {
		t.Fatalf("expected recorded base main, got %q", got)
	}

	// 3. Single ref-path conflict: feature/alex vs feature/alex/task-v1 -> confirm archive + push.
	code, _, _ = env.run("y\ny\n", "new", "feature/alex/task-v1", "main")
	if code != 0 {
		t.Fatalf("expected single-conflict archive+create+push to succeed, got %d", code)
	}
	if got := mustGit(t, env.workDir, "branch", "--show-current"); got != "feature/alex/task-v1" {
		t.Fatalf("expected feature/alex/task-v1, got %q", got)
	}
	// Verify archived branch exists locally.
	branches := mustGit(t, env.workDir, "branch", "--list", "archive/feature-alex")
	if !strings.Contains(branches, "archive/feature-alex") {
		t.Fatalf("expected archived branch archive/feature-alex, got %q", branches)
	}
	// Verify upstream was set.
	upstream := mustGit(t, env.workDir, "rev-parse", "--abbrev-ref", "@{upstream}")
	if upstream != "origin/feature/alex/task-v1" {
		t.Fatalf("expected upstream origin/feature/alex/task-v1, got %q", upstream)
	}

	// 4. Multiple conflicts: create feature/alex/task-v2, then try creating feature/alex -> must fail.
	mustGit(t, env.workDir, "checkout", "main")
	code, _, _ = env.run("y\nn\n", "new", "feature/alex/task-v2")
	if code != 0 {
		t.Fatalf("expected feature/alex/task-v2 creation to succeed, got %d", code)
	}
	code, _, stderr := env.run("", "new", "feature/alex")
	if code == 0 || !strings.Contains(stderr, "Multiple local branches conflict") {
		t.Fatalf("expected multi-conflict failure, got code=%d stderr=%q", code, stderr)
	}
}

func TestChangeLocalRemoteAndDelegateNew(t *testing.T) {
	env := setupGitEnv(t)

	// Push a remote-only branch by creating, pushing, then deleting locally.
	mustGit(t, env.workDir, "checkout", "-b", "feature/maya/remote-only")
	mustGit(t, env.workDir, "push", "-u", "origin", "feature/maya/remote-only")
	mustGit(t, env.workDir, "checkout", "main")
	mustGit(t, env.workDir, "branch", "-D", "feature/maya/remote-only")

	// Track remote-only branch via `gkit change`.
	code, _, stderr := env.run("", "change", "feature/maya/remote-only")
	if code != 0 {
		t.Fatalf("expected change to track remote branch, got code=%d stderr=%q", code, stderr)
	}
	if got := mustGit(t, env.workDir, "branch", "--show-current"); got != "feature/maya/remote-only" {
		t.Fatalf("expected feature/maya/remote-only, got %q", got)
	}

	// Delegate -b to `new`.
	code, _, _ = env.run("y\nn\n", "change", "-b", "feature/maya/via-change", "main")
	if code != 0 {
		t.Fatalf("expected change -b to succeed, got %d", code)
	}
	if got := mustGit(t, env.workDir, "branch", "--show-current"); got != "feature/maya/via-change" {
		t.Fatalf("expected feature/maya/via-change, got %q", got)
	}

	// Interactive picker (no args): select option 1.
	code, _, _ = env.run("1\n", "change")
	if code != 0 {
		t.Fatalf("expected interactive change to succeed, got %d", code)
	}

	// Missing branch fails non-zero.
	code, _, _ = env.run("", "change", "does-not-exist")
	if code == 0 {
		t.Fatalf("expected non-zero exit for missing branch")
	}
}

func TestMergeRebaseUpdateAndPick(t *testing.T) {
	env := setupGitEnv(t)

	// Create a feature branch based on main.
	code, _, _ := env.run("y\nn\n", "new", "feature/alex/work", "main")
	if code != 0 {
		t.Fatalf("new failed: %d", code)
	}
	writeTestFile(t, filepath.Join(env.workDir, "feature.txt"), "feature\n")
	mustGit(t, env.workDir, "add", "feature.txt")
	mustGit(t, env.workDir, "commit", "-m", "feat: add feature file")

	// Advance main on origin.
	mustGit(t, env.workDir, "checkout", "main")
	writeTestFile(t, filepath.Join(env.workDir, "main.txt"), "main-update\n")
	mustGit(t, env.workDir, "add", "main.txt")
	mustGit(t, env.workDir, "commit", "-m", "chore: update main")
	mustGit(t, env.workDir, "push", "origin", "main")

	// Switch back and run `gkit merge` (no args -> uses base = main).
	mustGit(t, env.workDir, "checkout", "feature/alex/work")
	code, _, stderr := env.run("", "merge")
	if code != 0 {
		t.Fatalf("gkit merge failed: code=%d stderr=%q", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(env.workDir, "main.txt")); err != nil {
		t.Fatalf("expected main.txt after merge: %v", err)
	}

	// Advance main again and test `gkit merge --rebase`.
	mustGit(t, env.workDir, "checkout", "main")
	writeTestFile(t, filepath.Join(env.workDir, "main2.txt"), "main-update-2\n")
	mustGit(t, env.workDir, "add", "main2.txt")
	mustGit(t, env.workDir, "commit", "-m", "chore: update main 2")
	mustGit(t, env.workDir, "push", "origin", "main")
	commitToPick := mustGit(t, env.workDir, "rev-parse", "HEAD")

	mustGit(t, env.workDir, "checkout", "feature/alex/work")
	code, _, stderr = env.run("", "merge", "--rebase")
	if code != 0 {
		t.Fatalf("gkit merge --rebase failed: code=%d stderr=%q", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(env.workDir, "main2.txt")); err != nil {
		t.Fatalf("expected main2.txt after rebase: %v", err)
	}

	// Test `gkit update --ff-only` on main (extra arg forwarded to git pull).
	mustGit(t, env.workDir, "checkout", "main")
	code, _, stderr = env.run("", "update", "--ff-only")
	if code != 0 {
		t.Fatalf("gkit update --ff-only failed: code=%d stderr=%q", code, stderr)
	}

	// Test `gkit pick` on another branch.
	mustGit(t, env.workDir, "checkout", "-b", "feature/alex/pick-target", "HEAD~1")
	code, _, stderr = env.run("", "pick", commitToPick)
	if code != 0 {
		t.Fatalf("gkit pick failed: code=%d stderr=%q", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(env.workDir, "main2.txt")); err != nil {
		t.Fatalf("expected main2.txt after cherry-pick: %v", err)
	}

	// `gkit pick` with no args fails non-zero.
	code, _, _ = env.run("", "pick")
	if code == 0 {
		t.Fatalf("expected non-zero exit for pick with no args")
	}
}

func TestPushPublishSendLogCopyAndCompletion(t *testing.T) {
	env := setupGitEnv(t)

	// Create local-only branch without upstream.
	mustGit(t, env.workDir, "checkout", "-b", "feature/alex/push-test")
	writeTestFile(t, filepath.Join(env.workDir, "p.txt"), "hello\n")
	mustGit(t, env.workDir, "add", "p.txt")
	mustGit(t, env.workDir, "commit", "-m", "feat: push test")

	// `gkit push` declined when no upstream -> non-zero.
	code, _, _ := env.run("n\n", "push")
	if code == 0 {
		t.Fatalf("expected declined push to return non-zero")
	}

	// `gkit push` confirmed -> sets upstream.
	code, _, stderr := env.run("y\n", "push")
	if code != 0 {
		t.Fatalf("expected confirmed push to succeed, got code=%d stderr=%q", code, stderr)
	}
	if up := mustGit(t, env.workDir, "rev-parse", "--abbrev-ref", "@{upstream}"); up != "origin/feature/alex/push-test" {
		t.Fatalf("expected upstream origin/feature/alex/push-test, got %q", up)
	}

	// `gkit publish` on a new local branch.
	mustGit(t, env.workDir, "checkout", "-b", "feature/alex/publish-test")
	code, _, stderr = env.run("", "publish")
	if code != 0 {
		t.Fatalf("expected publish to succeed, got code=%d stderr=%q", code, stderr)
	}

	// `gkit send --dry-run` passes verbatim to git push.
	code, _, stderr = env.run("", "send", "--dry-run")
	if code != 0 {
		t.Fatalf("expected send --dry-run to succeed, got code=%d stderr=%q", code, stderr)
	}

	// `gkit log 1` uses git user.name and plain text (ColorOut=false).
	code, out, stderr := env.run("", "log", "1")
	if code != 0 || !strings.Contains(out, "feat: push test") || strings.Contains(out, "\x1b[") {
		t.Fatalf("unexpected log output: code=%d out=%q stderr=%q", code, out, stderr)
	}

	// `gkit copy` invokes clipboard callback with exact branch name.
	copied := ""
	var stdout, errBuf bytes.Buffer
	ctx := &commands.Context{
		Git: &gitx.Runner{Dir: env.workDir, In: strings.NewReader(""), Out: &stdout, Err: &errBuf},
		UI:  &ui.Printer{In: strings.NewReader(""), Out: &stdout, Err: &errBuf},
		CopyClipboard: func(s string) error {
			copied = s
			return nil
		},
	}
	if code := cli.Run(ctx, []string{"copy"}); code != 0 || copied != "feature/alex/publish-test" {
		t.Fatalf("expected copy to capture 'feature/alex/publish-test', got code=%d copied=%q", code, copied)
	}

	// `gkit path` prints and copies native working directory path.
	copied = ""
	stdout.Reset()
	errBuf.Reset()
	if code := cli.Run(ctx, []string{"path"}); code != 0 || copied != filepath.Clean(env.workDir) || strings.TrimSpace(stdout.String()) != filepath.Clean(env.workDir) {
		t.Fatalf("expected path %q, got code=%d copied=%q stdout=%q", filepath.Clean(env.workDir), code, copied, stdout.String())
	}

	// `gkit complete --camel gch` -> case-insensitive unique match `gChange`.
	code, out, _ = env.run("", "complete", "--camel", "gch")
	if code != 0 || strings.TrimSpace(out) != "gChange" {
		t.Fatalf("expected gChange, got code=%d out=%q", code, out)
	}

	// `gkit init` generates valid scripts (including built-in `gk` shorthand) for all supported shells.
	for _, sh := range []string{"bash", "zsh", "powershell", "cmd", "clink"} {
		code, out, stderr := env.run("", "init", sh, "--with-g", "--menu-tab")
		if code != 0 || strings.TrimSpace(out) == "" || !strings.Contains(out, "gk") {
			t.Fatalf("init %s failed or missing gk shorthand: code=%d stderr=%q", sh, code, stderr)
		}
		if sh == "bash" && (!strings.Contains(out, "_gkit_cmd_desc") || !strings.Contains(out, "_gkit_redraw_menu") || !strings.Contains(out, "BASH_VERSINFO")) {
			t.Fatalf("bash init missing semantic descriptions, inline redraw menu, or Bash 3.2 guard")
		}
		if sh == "zsh" && !strings.Contains(out, "autoload -Uz compinit") {
			t.Fatalf("zsh init missing compinit guard for fresh macOS setups")
		}
		if sh == "powershell" && !strings.Contains(out, "Set-PSReadLineKeyHandler -Key Tab -Function MenuComplete") {
			t.Fatalf("powershell init --menu-tab missing MenuComplete key handler")
		}
	}

	// Missing-arg `gkit local` prints semantic summary, usage, and example.
	code, _, stderr = env.run("", "local")
	if code == 0 || !strings.Contains(stderr, "Usage:") || !strings.Contains(stderr, "Example:") || !strings.Contains(stderr, "local branch") {
		t.Fatalf("expected annotated usage for `gkit local`, got code=%d stderr=%q", code, stderr)
	}

	// Daily shortcut commands: status, branch, stage, commit, last, diff, stash.
	if code, _, stderr := env.run("", "stage"); code == 0 || !strings.Contains(stderr, "Usage:") {
		t.Fatalf("expected missing-arg usage for stage, got code=%d stderr=%q", code, stderr)
	}
	if code, _, stderr := env.run("", "commit"); code == 0 || !strings.Contains(stderr, "Usage:") {
		t.Fatalf("expected missing-arg usage for commit, got code=%d stderr=%q", code, stderr)
	}
	writeTestFile(t, filepath.Join(env.workDir, "quick.txt"), "quick\n")
	if code, out, stderr := env.run("", "status", "-s"); code != 0 || !strings.Contains(out, "quick.txt") {
		t.Fatalf("expected status -s to show quick.txt, got code=%d out=%q stderr=%q", code, out, stderr)
	}
	if code, _, stderr := env.run("", "stage", "quick.txt"); code != 0 {
		t.Fatalf("stage failed: code=%d stderr=%q", code, stderr)
	}
	if code, out, stderr := env.run("", "diff", "--cached", "--stat"); code != 0 || !strings.Contains(out, "quick.txt") {
		t.Fatalf("diff --cached failed: code=%d out=%q stderr=%q", code, out, stderr)
	}
	if code, _, stderr := env.run("", "commit", "feat: add quick file"); code != 0 {
		t.Fatalf("commit failed: code=%d stderr=%q", code, stderr)
	}
	if code, out, stderr := env.run("", "last"); code != 0 || !strings.Contains(out, "feat: add quick file") {
		t.Fatalf("last failed: code=%d out=%q stderr=%q", code, out, stderr)
	}
	if code, out, stderr := env.run("", "branch"); code != 0 || !strings.Contains(out, "main") {
		t.Fatalf("branch failed: code=%d out=%q stderr=%q", code, out, stderr)
	}
	if code, _, stderr := env.run("", "stash", "list"); code != 0 {
		t.Fatalf("stash list failed: code=%d stderr=%q", code, stderr)
	}

	// `gkit setup --print` previews zero-spawn fenced block without touching disk.
	code, out, stderr = env.run("", "setup", "--shell", "powershell", "--with-g", "--print")
	if code != 0 || !strings.Contains(out, "# >>> gkit initialize >>>") || !strings.Contains(out, "gkit-init.ps1") {
		t.Fatalf("unexpected setup --print output: code=%d out=%q stderr=%q", code, out, stderr)
	}
}

func TestNewOfflineAndNoOriginLocalRepo(t *testing.T) {
	t.Setenv("GKIT_LANG", "en")
	dir := t.TempDir()
	mustGit(t, dir, "init", "-b", "main")
	mustGit(t, dir, "config", "user.name", "Alex Rivera")
	mustGit(t, dir, "config", "user.email", "alex@example.com")
	writeTestFile(t, filepath.Join(dir, "a.txt"), "hello\n")
	mustGit(t, dir, "add", "a.txt")
	mustGit(t, dir, "commit", "-m", "init")

	env := &testEnv{t: t, workDir: dir}
	// Without an `origin` remote, `gkit new` should warn and succeed in local-only mode.
	code, _, stderr := env.run("y\n", "new", "feature/alex/local-only")
	if code != 0 || !strings.Contains(stderr, "No 'origin' remote") {
		t.Fatalf("expected local-only fallback to succeed, got code=%d stderr=%q", code, stderr)
	}
	if got := mustGit(t, dir, "branch", "--show-current"); got != "feature/alex/local-only" {
		t.Fatalf("expected feature/alex/local-only, got %q", got)
	}
	if got := mustGit(t, dir, "config", "--get", "branch.feature/alex/local-only.base"); got != "main" {
		t.Fatalf("expected recorded base main, got %q", got)
	}

	// Explicit `--offline` skips origin check without warning.
	code, _, _ = env.run("y\n", "new", "feature/alex/offline-flag", "main", "--offline")
	if code != 0 {
		t.Fatalf("expected --offline creation to succeed, got %d", code)
	}
}

func TestDelCleanAndSaveWorkflows(t *testing.T) {
	env := setupGitEnv(t)

	// 1. `gkit save` without args prints annotated usage.
	if code, _, stderr := env.run("", "save"); code == 0 || !strings.Contains(stderr, "Usage:") {
		t.Fatalf("expected missing-arg usage for save, got code=%d stderr=%q", code, stderr)
	}

	// 2. Create feature branch, make a file, and run `gkit save <msg> --push` (confirm push).
	mustGit(t, env.workDir, "checkout", "-b", "feature/alex/save-and-del")
	mustGit(t, env.workDir, "config", "--local", "branch.feature/alex/save-and-del.base", "main")
	writeTestFile(t, filepath.Join(env.workDir, "saved.txt"), "saved\n")
	code, _, stderr := env.run("y\n", "save", "feat: add saved file", "--push")
	if code != 0 {
		t.Fatalf("expected save --push to succeed, got code=%d stderr=%q", code, stderr)
	}
	if up := mustGit(t, env.workDir, "rev-parse", "--abbrev-ref", "@{upstream}"); up != "origin/feature/alex/save-and-del" {
		t.Fatalf("expected upstream origin/feature/alex/save-and-del, got %q", up)
	}

	// 3. Switch back to main and delete unmerged feature branch + origin branch via `gkit del`.
	mustGit(t, env.workDir, "checkout", "main")
	// First confirm (-D force delete), second confirm (delete origin/feature/alex/save-and-del).
	code, _, stderr = env.run("y\ny\n", "del", "feature/alex/save-and-del")
	if code != 0 {
		t.Fatalf("expected del to succeed, got code=%d stderr=%q", code, stderr)
	}
	if branches := mustGit(t, env.workDir, "branch", "--list", "feature/alex/save-and-del"); branches != "" {
		t.Fatalf("expected local branch deleted, still found %q", branches)
	}
	if remote := mustGit(t, env.workDir, "ls-remote", "--heads", "origin", "feature/alex/save-and-del"); remote != "" {
		t.Fatalf("expected remote branch deleted, still found %q", remote)
	}

	// 4. Create a merged local branch and clean it with `gkit clean`.
	mustGit(t, env.workDir, "branch", "feature/alex/already-merged", "main")
	code, _, stderr = env.run("y\n", "clean")
	if code != 0 || !strings.Contains(stderr, "Deleted feature/alex/already-merged") {
		t.Fatalf("expected clean to delete merged branch, got code=%d stderr=%q", code, stderr)
	}
	if branches := mustGit(t, env.workDir, "branch", "--list", "feature/alex/already-merged"); branches != "" {
		t.Fatalf("expected merged branch cleaned, still found %q", branches)
	}
}

func TestI18nChineseAndEnglish(t *testing.T) {
	env := setupGitEnv(t)

	// Chinese mode via GKIT_LANG=zh
	t.Setenv("GKIT_LANG", "zh")
	code, out, _ := env.run("", "list")
	if code != 0 || !strings.Contains(out, "分支管理") || !strings.Contains(out, "基于当前 HEAD 创建并切换本地分支") {
		t.Fatalf("expected Chinese gkit list output, got code=%d out=%q", code, out)
	}
	code, _, stderr := env.run("", "local")
	if code == 0 || !strings.Contains(stderr, "用法：") || !strings.Contains(stderr, "示例：") {
		t.Fatalf("expected Chinese usage for gkit local, got code=%d stderr=%q", code, stderr)
	}
	code, out, _ = env.run("", "init", "bash")
	if code != 0 || !strings.Contains(out, "选择命令") || !strings.Contains(out, "查看工作区状态") {
		t.Fatalf("expected Chinese bash init script, got code=%d", code)
	}

	// English mode via GKIT_LANG=en
	t.Setenv("GKIT_LANG", "en")
	code, out, _ = env.run("", "list")
	if code != 0 || !strings.Contains(out, "Branch") || !strings.Contains(out, "Cross-platform Git Workflow CLI") {
		t.Fatalf("expected English gkit list output, got code=%d out=%q", code, out)
	}
	code, out, _ = env.run("", "list", "-v")
	if code != 0 || !strings.Contains(out, "Usage:") {
		t.Fatalf("expected English verbose gkit list output, got code=%d out=%q", code, out)
	}
}
