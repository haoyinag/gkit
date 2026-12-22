package commands

import (
	"runtime"

	"github.com/haoyinag/gkit/internal/clipboard"
	"github.com/haoyinag/gkit/internal/gitx"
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
		CaseInsensitiveFS: runtime.GOOS == "windows",
		CopyClipboard:     clipboard.Copy,
	}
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
