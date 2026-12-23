package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLatestVersionDiscoveryAndFiltering(t *testing.T) {
	env := setupGitEnv(t)

	// Seed a realistic enterprise branch topology (strictly fictional names).
	branches := []string{
		"dev/2.2.8",
		"dev/v2.2.10",
		"dev/v2.2.11",
		"dev/v3.0.0/stable",
		"dev/v3.0.0/i18n",
		"dev/v3.0.0/alex",
		"dev/v3.3.0",
		"dev/v3.9.0",
		"dev/v3.10.0",
		"dev/v3.12.0",
		"release/v3.11.0",
		"release/v3.11.0-rc.1",
		"feature/alex/v3.12.0/demo",
		"bugfix/maya/v3.12.0/fix-ui",
		"backup/alex-before-refactor",
		"diagnose/pre-merge-check",
	}
	for _, b := range branches {
		mustGit(t, env.workDir, "branch", b)
		mustGit(t, env.workDir, "push", "origin", b)
	}

	// Default quiet mode returns highest SemVer branch (dev/v3.12.0, not dev/v3.9.0).
	code, out, stderr := env.run("", "latest", "-q")
	if code != 0 {
		t.Fatalf("latest -q failed (code=%d): %s", code, stderr)
	}
	if strings.TrimSpace(out) != "dev/v3.12.0" {
		t.Fatalf("expected dev/v3.12.0, got %q", strings.TrimSpace(out))
	}

	// Track prefix filter: release only.
	code, out, stderr = env.run("", "latest", "release", "-q")
	if code != 0 {
		t.Fatalf("latest release -q failed (code=%d): %s", code, stderr)
	}
	if strings.TrimSpace(out) != "release/v3.11.0" {
		t.Fatalf("expected release/v3.11.0 (stable > rc.1), got %q", strings.TrimSpace(out))
	}

	// Default rich list excludes personal/3-segment branches and shows multi-track markers.
	code, out, stderr = env.run("", "latest", "--all")
	if code != 0 {
		t.Fatalf("latest --all failed (code=%d): %s", code, stderr)
	}
	for _, forbidden := range []string{"dev/v3.0.0/i18n", "dev/v3.0.0/alex", "feature/alex", "bugfix/maya", "backup/", "diagnose/"} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("latest output leaked non-version branch %q:\n%s", forbidden, out)
		}
	}
	for _, expected := range []string{"dev/v3.12.0", "release/v3.11.0", "dev/v3.10.0", "dev/v2.2.11", "dev/2.2.8"} {
		if !strings.Contains(out, expected) {
			t.Fatalf("latest output missing expected version branch %q:\n%s", expected, out)
		}
	}

	// Repo-level .gkit.json can explicitly include custom 3-segment patterns like `dev/{ver}/stable`.
	cfgPath := filepath.Join(env.workDir, ".gkit.json")
	cfgJSON := `{"latest":{"patterns":["dev/{ver}/stable"],"limit":3}}`
	if err := os.WriteFile(cfgPath, []byte(cfgJSON), 0o644); err != nil {
		t.Fatalf("write .gkit.json: %v", err)
	}
	code, out, stderr = env.run("", "latest", "-q")
	if code != 0 {
		t.Fatalf("latest with .gkit.json failed (code=%d): %s", code, stderr)
	}
	if strings.TrimSpace(out) != "dev/v3.0.0/stable" {
		t.Fatalf("expected dev/v3.0.0/stable from .gkit.json, got %q", strings.TrimSpace(out))
	}
	_ = os.Remove(cfgPath)
}

func TestLatestRefExpansionInNewChangeAndMerge(t *testing.T) {
	env := setupGitEnv(t)

	// Create a remote-only latest branch dev/v4.1.0 with an extra commit.
	mustGit(t, env.workDir, "checkout", "-b", "dev/v4.1.0")
	writeTestFile(t, filepath.Join(env.workDir, "release.txt"), "v4.1.0\n")
	mustGit(t, env.workDir, "add", "release.txt")
	mustGit(t, env.workDir, "commit", "-m", "prepare v4.1.0")
	mustGit(t, env.workDir, "push", "-u", "origin", "dev/v4.1.0")
	mustGit(t, env.workDir, "checkout", "main")
	mustGit(t, env.workDir, "branch", "-D", "dev/v4.1.0")

	// Also push an older release branch.
	mustGit(t, env.workDir, "branch", "release/v4.0.0")
	mustGit(t, env.workDir, "push", "origin", "release/v4.0.0")

	// `gkit new feature/alex/task @latest` should resolve remote-only dev/v4.1.0, fetch it, branch off it, and record base.
	code, _, stderr := env.run("y\nn\n", "new", "feature/alex/task", "@latest")
	if code != 0 {
		t.Fatalf("new with @latest failed (code=%d): %s", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(env.workDir, "release.txt")); err != nil {
		t.Fatalf("expected release.txt from dev/v4.1.0 in new branch: %v", err)
	}
	code, out, _ := env.run("", "base")
	if code != 0 || strings.TrimSpace(out) != "dev/v4.1.0" {
		t.Fatalf("expected recorded base dev/v4.1.0, got code=%d out=%q", code, out)
	}

	// `gkit change @latest:release` should switch to release/v4.0.0.
	code, _, stderr = env.run("", "change", "@latest:release")
	if code != 0 {
		t.Fatalf("change @latest:release failed (code=%d): %s", code, stderr)
	}
	code, out, _ = env.run("", "current")
	if code != 0 || strings.TrimSpace(out) != "release/v4.0.0" {
		t.Fatalf("expected current branch release/v4.0.0, got code=%d out=%q", code, out)
	}

	// `gkit merge @latest:dev` should merge origin/dev/v4.1.0 into release/v4.0.0.
	code, _, stderr = env.run("", "merge", "@latest:dev")
	if code != 0 {
		t.Fatalf("merge @latest:dev failed (code=%d): %s", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(env.workDir, "release.txt")); err != nil {
		t.Fatalf("expected release.txt after merging @latest:dev: %v", err)
	}
}
