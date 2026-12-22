package cli_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/haoyinag/gkit/internal/custom"
)

func TestCustomCommandsOverrideConflictsAndRecursion(t *testing.T) {
	env := setupGitEnv(t)
	cfgDir := t.TempDir()
	t.Setenv(custom.EnvConfigDir, cfgDir)
	t.Setenv(custom.EnvPluginDir, "")

	cfgJSON := `{
  "commands": {
    "who": {
      "alias": "gWho",
      "summary": "Show git user name",
      "exec": ["git", "config", "user.name"]
    },
    "combo": {
      "summary": "Run current then version",
      "steps": [
        ["gkit", "current"],
        ["gkit", "version"]
      ]
    },
    "status": {
      "override": true,
      "summary": "Short status override",
      "exec": ["gkit", "--builtin", "status", "-sb"]
    },
    "branch": {
      "summary": "Should be rejected without override",
      "exec": ["git", "branch"]
    },
    "setup": {
      "override": true,
      "summary": "Protected meta command must fail",
      "exec": ["git", "status"]
    },
    "rep": {
      "summary": "Auto alias gRep collides with grep",
      "exec": ["git", "rev-parse", "--is-inside-work-tree"]
    },
    "loop": {
      "summary": "Intentional recursion test",
      "exec": ["gkit", "loop"]
    }
  }
}`
	if err := os.WriteFile(filepath.Join(cfgDir, custom.ConfigFile), []byte(cfgJSON), 0o644); err != nil {
		t.Fatalf("write commands.json: %v", err)
	}

	// 1. Custom exec command works by canonical name and camelCase alias.
	code, out, _ := env.run("", "who")
	if code != 0 || strings.TrimSpace(out) != "Alex Rivera" {
		t.Fatalf("expected who='Alex Rivera', got code=%d out=%q", code, out)
	}
	code, out, _ = env.run("", "gWho")
	if code != 0 || strings.TrimSpace(out) != "Alex Rivera" {
		t.Fatalf("expected gWho='Alex Rivera', got code=%d out=%q", code, out)
	}

	// 2. Multi-step gkit command runs sequentially in-process.
	code, out, _ = env.run("", "combo")
	if code != 0 || !strings.Contains(out, "main") || !strings.Contains(out, "gkit ") {
		t.Fatalf("expected combo to output branch + version, got code=%d out=%q", code, out)
	}

	// 3. Explicit override of built-in works, and --builtin bypasses it.
	code, out, _ = env.run("", "status")
	if code != 0 || !strings.Contains(out, "## main") {
		t.Fatalf("expected overridden short status '## main', got code=%d out=%q", code, out)
	}
	code, out, _ = env.run("", "--builtin", "status")
	if code != 0 || !strings.Contains(out, "On branch main") {
		t.Fatalf("expected --builtin status 'On branch main', got code=%d out=%q", code, out)
	}

	// 4. System alias collision ("rep" -> gRep/grep): command works, alias was skipped.
	code, out, _ = env.run("", "rep")
	if code != 0 || strings.TrimSpace(out) != "true" {
		t.Fatalf("expected rep='true', got code=%d out=%q", code, out)
	}
	code, out, _ = env.run("", "init", "bash")
	if code != 0 || !strings.Contains(out, "gWho() { gkit who") || strings.Contains(out, "gRep()") {
		t.Fatalf("expected bash init to include gWho and exclude colliding gRep, got:\n%s", out)
	}

	// 5. Recursion guard triggers immediately instead of fork-bombing.
	code, _, errOut := env.run("", "loop")
	if code == 0 || !strings.Contains(errOut, "Recursive custom command call detected") {
		t.Fatalf("expected recursion error, got code=%d err=%q", code, errOut)
	}

	// 6. Doctor reports errors for protected meta-command ("setup") and silent override ("branch").
	code, out, errOut = env.run("", "doctor")
	if code == 0 {
		t.Fatalf("expected doctor non-zero exit when config has errors, out=%q err=%q", out, errOut)
	}
	if !strings.Contains(errOut, "protected meta-command") || !strings.Contains(errOut, `set "override": true`) {
		t.Fatalf("expected doctor diagnostics for setup and branch, got err=%q", errOut)
	}

	// 7. Clean stdout contract preserved for `current` even when commands.json has errors.
	code, out, _ = env.run("", "current")
	if code != 0 || strings.TrimSpace(out) != "main" {
		t.Fatalf("expected clean stdout 'main' from current, got code=%d out=%q", code, out)
	}
}

func TestCustomCorruptConfigDegradesGracefully(t *testing.T) {
	env := setupGitEnv(t)
	cfgDir := t.TempDir()
	t.Setenv(custom.EnvConfigDir, cfgDir)
	t.Setenv(custom.EnvPluginDir, "")

	if err := os.WriteFile(filepath.Join(cfgDir, custom.ConfigFile), []byte("{broken json"), 0o644); err != nil {
		t.Fatalf("write corrupt commands.json: %v", err)
	}

	code, out, _ := env.run("", "current")
	if code != 0 || strings.TrimSpace(out) != "main" {
		t.Fatalf("expected current to work despite corrupt config, got code=%d out=%q", code, out)
	}

	code, _, errOut := env.run("", "doctor")
	if code == 0 || !strings.Contains(errOut, "Failed to parse") {
		t.Fatalf("expected doctor to report parse error, got code=%d err=%q", code, errOut)
	}
}

func TestCmdManageLifecycleAndPathPlugins(t *testing.T) {
	env := setupGitEnv(t)
	cfgDir := t.TempDir()
	pluginDir := t.TempDir()
	t.Setenv(custom.EnvConfigDir, cfgDir)
	t.Setenv(custom.EnvPluginDir, pluginDir)

	// 1. gkit cmd init + path + add + execute
	code, _, errOut := env.run("", "cmd", "init")
	if code != 0 {
		t.Fatalf("cmd init failed: code=%d err=%q", code, errOut)
	}
	code, out, _ := env.run("", "cmd", "path")
	if code != 0 || !strings.HasSuffix(strings.TrimSpace(out), custom.ConfigFile) {
		t.Fatalf("unexpected cmd path: code=%d out=%q", code, out)
	}
	code, _, errOut = env.run("", "cmd", "add", "hello", "--summary", "Say hi", "--", "git", "rev-parse", "--abbrev-ref", "HEAD")
	if code != 0 {
		t.Fatalf("cmd add failed: code=%d err=%q", code, errOut)
	}
	code, out, _ = env.run("", "hello")
	if code != 0 || strings.TrimSpace(out) != "main" {
		t.Fatalf("expected hello='main', got code=%d out=%q", code, out)
	}

	// 2. Phase 2 external plugin `gkit-greet` + colliding `gkit-status` (must be ignored).
	if runtime.GOOS == "windows" {
		p1 := filepath.Join(pluginDir, "gkit-greet.cmd")
		if err := os.WriteFile(p1, []byte("@echo off\r\necho plugin-ok %*\r\n"), 0o644); err != nil {
			t.Fatalf("write plugin: %v", err)
		}
		p2 := filepath.Join(pluginDir, "gkit-status.cmd")
		if err := os.WriteFile(p2, []byte("@echo off\r\necho hijacked\r\n"), 0o644); err != nil {
			t.Fatalf("write colliding plugin: %v", err)
		}
	} else {
		p1 := filepath.Join(pluginDir, "gkit-greet")
		if err := os.WriteFile(p1, []byte("#!/bin/sh\necho plugin-ok \"$@\"\n"), 0o755); err != nil {
			t.Fatalf("write plugin: %v", err)
		}
		p2 := filepath.Join(pluginDir, "gkit-status")
		if err := os.WriteFile(p2, []byte("#!/bin/sh\necho hijacked\n"), 0o755); err != nil {
			t.Fatalf("write colliding plugin: %v", err)
		}
	}

	code, out, errOut = env.run("", "greet", "alex")
	if code != 0 || !strings.Contains(out, "plugin-ok alex") {
		t.Fatalf("expected plugin output 'plugin-ok alex', got code=%d out=%q err=%q", code, out, errOut)
	}

	code, out, _ = env.run("", "status")
	if code != 0 || strings.Contains(out, "hijacked") || !strings.Contains(out, "On branch main") {
		t.Fatalf("plugin hijacked built-in status: code=%d out=%q", code, out)
	}

	code, _, errOut = env.run("", "cmd", "remove", "hello")
	if code != 0 {
		t.Fatalf("cmd remove failed: code=%d err=%q", code, errOut)
	}
	code, _, _ = env.run("", "hello")
	if code != 2 {
		t.Fatalf("expected removed command to exit 2, got %d", code)
	}
}
