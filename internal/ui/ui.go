package ui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/haoyinag/gkit/internal/i18n"
)

// Printer handles user-facing diagnostic output, confirmations, and interactive menus.
// Diagnostic output always targets Err so Stdout stays clean for script consumption.
type Printer struct {
	In       io.Reader
	Out      io.Writer
	Err      io.Writer
	ColorErr bool
	ColorOut bool
	reader   *bufio.Reader
}

func (p *Printer) getReader() *bufio.Reader {
	if p.reader == nil {
		p.reader = bufio.NewReader(p.In)
	}
	return p.reader
}

// NewDefault creates a Printer bound to standard OS streams with TTY/NO_COLOR detection.
func NewDefault() *Printer {
	noColor := os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb"
	return &Printer{
		In:       os.Stdin,
		Out:      os.Stdout,
		Err:      os.Stderr,
		ColorErr: !noColor && enableVT(os.Stderr),
		ColorOut: !noColor && enableVT(os.Stdout),
	}
}

func isCharDevice(f *os.File) bool {
	if f == nil {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func (p *Printer) writeLevel(label, ansi, format string, args ...any) {
	if p.ColorErr {
		fmt.Fprintf(p.Err, "%s[%s]\x1b[0m ", ansi, label)
	} else {
		fmt.Fprintf(p.Err, "[%s] ", label)
	}
	fmt.Fprintf(p.Err, format, args...)
	fmt.Fprintln(p.Err)
}

func (p *Printer) Step(format string, args ...any) {
	p.writeLevel(i18n.T("step", "步骤"), "\x1b[1;36m", format, args...)
}
func (p *Printer) Info(format string, args ...any) {
	p.writeLevel(i18n.T("info", "提示"), "\x1b[36m", format, args...)
}
func (p *Printer) OK(format string, args ...any) {
	p.writeLevel(i18n.T("ok", "完成"), "\x1b[1;32m", format, args...)
}
func (p *Printer) Warn(format string, args ...any) {
	p.writeLevel(i18n.T("warn", "警告"), "\x1b[1;33m", format, args...)
}
func (p *Printer) Error(format string, args ...any) {
	p.writeLevel(i18n.T("error", "错误"), "\x1b[1;31m", format, args...)
}

// Confirm prompts the user on Err and returns true only for y/Y/yes/是.
func (p *Printer) Confirm(prompt string) (bool, error) {
	label := i18n.T("confirm", "确认")
	if p.ColorErr {
		fmt.Fprintf(p.Err, "\x1b[1;33m[%s]\x1b[0m %s", label, prompt)
	} else {
		fmt.Fprintf(p.Err, "[%s] %s", label, prompt)
	}

	reader := p.getReader()
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return false, err
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes" || answer == "是", nil
}

// WaitForEnter pauses until the user presses Enter (used for standalone Windows double-click launches).
func (p *Printer) WaitForEnter() {
	fmt.Fprint(p.Err, i18n.T("\nPress Enter to exit...", "\n按回车键退出..."))
	_, _ = p.getReader().ReadString('\n')
}

// SelectOption represents a labeled choice with an optional semantic description.
type SelectOption struct {
	Value string
	Label string
	Desc  string
}

// SelectItem presents an inline numbered menu with optional substring filtering.
// Returns ("", false, nil) when cancelled (empty input or EOF).
func (p *Printer) SelectItem(title string, items []string) (string, bool, error) {
	opts := make([]SelectOption, len(items))
	for i, item := range items {
		opts[i] = SelectOption{Value: item, Label: item}
	}
	return p.SelectOptions(title, opts)
}

// SelectOptions presents an interactive keyboard/mouse picker on TTY terminals,
// falling back to a line-based numbered menu when stdin/stderr are non-interactive.
func (p *Printer) SelectOptions(title string, options []SelectOption) (string, bool, error) {
	if len(options) == 0 {
		return "", false, nil
	}
	if val, ok, handled, err := runInteractivePicker(p, title, options); handled {
		return val, ok, err
	}
	reader := p.getReader()
	filtered := options

	for {
		maxLabel := 0
		for _, opt := range filtered {
			if len(opt.Label) > maxLabel {
				maxLabel = len(opt.Label)
			}
		}
		if maxLabel > 36 {
			maxLabel = 36
		}

		hint := i18n.T("(enter number, text to filter, or empty to cancel)", "（输入编号、关键字过滤，或空回车取消）")
		fmt.Fprintln(p.Err)
		if p.ColorErr {
			fmt.Fprintf(p.Err, "\x1b[1;36m%s\x1b[0m \x1b[2m%s\x1b[0m\n", title, hint)
		} else {
			fmt.Fprintf(p.Err, "%s %s\n", title, hint)
		}
		for i, opt := range filtered {
			if p.ColorErr {
				if opt.Desc != "" {
					fmt.Fprintf(p.Err, "  \x1b[33m%2d.\x1b[0m \x1b[1;36m%-*s\x1b[0m  \x1b[2m%s\x1b[0m\n", i+1, maxLabel, opt.Label, opt.Desc)
				} else {
					fmt.Fprintf(p.Err, "  \x1b[33m%2d.\x1b[0m \x1b[1;36m%s\x1b[0m\n", i+1, opt.Label)
				}
			} else {
				if opt.Desc != "" {
					fmt.Fprintf(p.Err, "  %2d. %-*s  %s\n", i+1, maxLabel, opt.Label, opt.Desc)
				} else {
					fmt.Fprintf(p.Err, "  %2d. %s\n", i+1, opt.Label)
				}
			}
		}
		if p.ColorErr {
			fmt.Fprint(p.Err, "\x1b[1;32m>\x1b[0m ")
		} else {
			fmt.Fprint(p.Err, "> ")
		}

		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return "", false, err
		}
		input := strings.TrimSpace(line)
		if input == "" {
			return "", false, nil
		}

		if idx, convErr := strconv.Atoi(input); convErr == nil {
			if idx >= 1 && idx <= len(filtered) {
				return filtered[idx-1].Value, true, nil
			}
			p.Warn("%s", i18n.Tf("Please enter a number between 1 and %d, filter text, or empty to cancel.", "请输入 1 到 %d 之间的编号、过滤关键字，或空回车取消。", len(filtered)))
			if err == io.EOF {
				return "", false, nil
			}
			continue
		}

		lower := strings.ToLower(input)
		var next []SelectOption
		for _, opt := range options {
			if strings.Contains(strings.ToLower(opt.Label), lower) || strings.Contains(strings.ToLower(opt.Desc), lower) {
				next = append(next, opt)
			}
		}
		if len(next) == 0 {
			p.Warn("%s", i18n.Tf("No items matched %q; showing all items.", "未匹配到 %q，已恢复显示全部项。", input))
			filtered = options
		} else if len(next) == 1 {
			return next[0].Value, true, nil
		} else {
			filtered = next
		}
		if err == io.EOF {
			return "", false, nil
		}
	}
}
