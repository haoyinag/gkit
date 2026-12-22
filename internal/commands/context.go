package commands

import (
	"runtime"

	"github.com/haoyinag/gkit/internal/clipboard"
	"github.com/haoyinag/gkit/internal/gitx"
	"github.com/haoyinag/gkit/internal/i18n"
	"github.com/haoyinag/gkit/internal/registry"
	"github.com/haoyinag/gkit/internal/ui"
)

// Context bundles dependencies for command handlers, enabling deterministic testing.
type Context struct {
	Git               *gitx.Runner
	UI                *ui.Printer
	CaseInsensitiveFS bool
	CopyClipboard     func(string) error
}

// NewDefaultContext creates a production Context for the current working directory.
func NewDefaultContext() *Context {
	printer := ui.NewDefault()
	return &Context{
		Git: &gitx.Runner{
			In:  printer.In,
			Out: printer.Out,
			Err: printer.Err,
		},
		UI:                printer,
		CaseInsensitiveFS: runtime.GOOS == "windows" || runtime.GOOS == "darwin",
		CopyClipboard:     clipboard.Copy,
	}
}

// PrintUsage prints a command's semantic summary, usage syntax, and example from the shared registry.
func (c *Context) PrintUsage(cmdName string) {
	spec, ok := registry.Find(cmdName)
	if !ok {
		c.UI.Info("%s gkit %s", i18n.T("Usage:", "用法："), cmdName)
		return
	}
	if summary := spec.LocalizedSummary(); summary != "" {
		c.UI.Info("%s", summary)
	}
	c.UI.Info("%s %s", i18n.T("Usage:  ", "用法："), spec.Usage)
	if spec.Example != "" {
		c.UI.Info("%s %s", i18n.T("Example:", "示例："), spec.Example)
	}
}

// RunStepNoInput runs a non-interactive git command without consuming stdin.
func (c *Context) RunStepNoInput(action string, gitArgs ...string) int {
	c.UI.Step("%s...", action)
	if err := c.Git.RunStreamingNoInput(gitArgs...); err != nil {
		code := gitx.ExitCode(err)
		c.UI.Error("%s (exit code %d).", action, code)
		return code
	}
	c.UI.OK("%s.", action)
	return 0
}

// RunStep runs a git command while printing concise step/ok/error diagnostics to stderr.
func (c *Context) RunStep(action string, gitArgs ...string) int {
	c.UI.Step("%s...", action)
	if err := c.Git.RunStreaming(gitArgs...); err != nil {
		code := gitx.ExitCode(err)
		c.UI.Error("%s (exit code %d).", action, code)
		return code
	}
	c.UI.OK("%s.", action)
	return 0
}
