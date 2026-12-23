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
		"zstyle ':completion:*:(gkit|gk|g|-command-):*' menu select",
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
		"bind 'set completion-ignore-case on'",
		"bind 'set show-all-if-ambiguous on'",
		"if [[ -t 0 && -t 2 ]]; then",
	} {
		if !strings.Contains(bashScript, want) {
			t.Errorf("expected %q in generated bash script", want)
		}
	}
}
