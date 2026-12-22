package custom

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/haoyinag/gkit/internal/commands"
	"github.com/haoyinag/gkit/internal/i18n"
)

const (
	EnvCallStack   = "GKIT_CALL_STACK"
	MaxCallDepth   = 8
)

// SelfRunner executes a nested `gkit` invocation in-process.
type SelfRunner func(args []string) int

// RunCustom executes a validated custom command with recursion protection and optional confirmation.
func RunCustom(ctx *commands.Context, cmd ResolvedCommand, extraArgs []string, runSelf SelfRunner) int {
	stack, err := pushCallStack(cmd.Name)
	if err != nil {
		ctx.UI.Error("%s", err.Error())
		return 1
	}

	if strings.TrimSpace(cmd.Config.Confirm) != "" {
		ok, confirmErr := ctx.UI.Confirm(cmd.Config.Confirm)
		if confirmErr != nil {
			ctx.UI.Error("%v", confirmErr)
			return 1
		}
		if !ok {
			ctx.UI.Info("%s", i18n.T("Cancelled.", "已取消。"))
			return 0
		}
	}

	prevStack, hadStack := os.LookupEnv(EnvCallStack)
	_ = os.Setenv(EnvCallStack, stack)
	defer func() {
		if hadStack {
			_ = os.Setenv(EnvCallStack, prevStack)
		} else {
			_ = os.Unsetenv(EnvCallStack)
		}
	}()

	switch {
	case len(cmd.Config.Exec) > 0:
		argv := append(append([]string{}, cmd.Config.Exec...), extraArgs...)
		return runArgv(ctx, argv, stack, runSelf)

	case len(cmd.Config.Steps) > 0:
		for i, step := range cmd.Config.Steps {
			argv := append([]string{}, step...)
			if i == len(cmd.Config.Steps)-1 && len(extraArgs) > 0 {
				argv = append(argv, extraArgs...)
			}
			code := runArgv(ctx, argv, stack, runSelf)
			if code != 0 {
				return code
			}
		}
		return 0

	case strings.TrimSpace(cmd.Config.Shell) != "":
		return runShellCommand(ctx, cmd.Config.Shell, extraArgs, stack)

	default:
		ctx.UI.Error("%s", i18n.Tf("Custom command %q has no execution target.", "自定义命令 %q 未配置执行目标。", cmd.Name))
		return 1
	}
}

// RunPlugin executes an external `gkit-<name>` executable discovered on PATH.
func RunPlugin(ctx *commands.Context, plugin Plugin, extraArgs []string) int {
	stack, err := pushCallStack(plugin.Name)
	if err != nil {
		ctx.UI.Error("%s", err.Error())
		return 1
	}
	return runExternal(ctx, plugin.Path, extraArgs, stack)
}

func pushCallStack(name string) (string, error) {
	lower := strings.ToLower(name)
	raw := strings.TrimSpace(os.Getenv(EnvCallStack))
	var parts []string
	if raw != "" {
		for _, p := range strings.Split(raw, ",") {
			p = strings.TrimSpace(p)
			if p != "" {
				parts = append(parts, p)
			}
		}
	}
	for _, existing := range parts {
		if strings.ToLower(existing) == lower {
			chain := strings.Join(append(parts, name), " -> ")
			return "", errors.New(i18n.Tf(
				"Recursive custom command call detected (%s). To invoke the built-in command, use `gkit --builtin %s`.",
				"检测到自定义命令递归调用（%s）。如需调用原生内置命令，请使用 `gkit --builtin %s`。",
				chain, name,
			))
		}
	}
	if len(parts) >= MaxCallDepth {
		return "", errors.New(i18n.Tf(
			"Custom command nesting depth exceeded limit (%d).",
			"自定义命令嵌套调用深度超过上限（%d）。",
			MaxCallDepth,
		))
	}
	parts = append(parts, name)
	return strings.Join(parts, ","), nil
}

func runArgv(ctx *commands.Context, argv []string, stack string, runSelf SelfRunner) int {
	if len(argv) == 0 {
		return 0
	}
	bin := strings.TrimSpace(argv[0])
	if strings.EqualFold(bin, "gkit") && runSelf != nil {
		return runSelf(argv[1:])
	}
	return runExternal(ctx, bin, argv[1:], stack)
}

func runExternal(ctx *commands.Context, bin string, args []string, stack string) int {
	c := exec.Command(bin, args...)
	if ctx.Git != nil && ctx.Git.Dir != "" {
		c.Dir = ctx.Git.Dir
	}
	c.Stdin = ctx.UI.In
	c.Stdout = ctx.UI.Out
	c.Stderr = ctx.UI.Err
	c.Env = withEnv(os.Environ(), EnvCallStack, stack)
	if err := c.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode()
		}
		ctx.UI.Error("%v", err)
		return 1
	}
	return 0
}

func runShellCommand(ctx *commands.Context, script string, extraArgs []string, stack string) int {
	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		full := script
		if len(extraArgs) > 0 {
			var quoted []string
			for _, a := range extraArgs {
				if strings.ContainsAny(a, " \t\"") {
					quoted = append(quoted, `"`+strings.ReplaceAll(a, `"`, `\"`)+`"`)
				} else {
					quoted = append(quoted, a)
				}
			}
			full = full + " " + strings.Join(quoted, " ")
		}
		c = exec.Command("cmd", "/C", full)
	} else {
		args := append([]string{"-c", script, "gkit-shell"}, extraArgs...)
		c = exec.Command("sh", args...)
	}
	if ctx.Git != nil && ctx.Git.Dir != "" {
		c.Dir = ctx.Git.Dir
	}
	c.Stdin = ctx.UI.In
	c.Stdout = ctx.UI.Out
	c.Stderr = ctx.UI.Err
	c.Env = withEnv(os.Environ(), EnvCallStack, stack)
	if err := c.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode()
		}
		ctx.UI.Error("%v", err)
		return 1
	}
	return 0
}

func withEnv(base []string, key, val string) []string {
	prefix := key + "="
	out := make([]string, 0, len(base)+1)
	replaced := false
	for _, entry := range base {
		if strings.HasPrefix(entry, prefix) {
			out = append(out, prefix+val)
			replaced = true
		} else {
			out = append(out, entry)
		}
	}
	if !replaced {
		out = append(out, prefix+val)
	}
	return out
}
