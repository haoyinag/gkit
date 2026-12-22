package ui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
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

func (p *Printer) Step(format string, args ...any)  { p.writeLevel("step", "\x1b[1;36m", format, args...) }
func (p *Printer) Info(format string, args ...any)  { p.writeLevel("info", "\x1b[36m", format, args...) }
func (p *Printer) OK(format string, args ...any)    { p.writeLevel("ok", "\x1b[1;32m", format, args...) }
func (p *Printer) Warn(format string, args ...any)  { p.writeLevel("warn", "\x1b[1;33m", format, args...) }
func (p *Printer) Error(format string, args ...any) { p.writeLevel("error", "\x1b[1;31m", format, args...) }

// Confirm prompts the user on Err and returns true only for y/Y/yes.
func (p *Printer) Confirm(prompt string) (bool, error) {
	if p.ColorErr {
		fmt.Fprintf(p.Err, "\x1b[1;33m[confirm]\x1b[0m %s", prompt)
	} else {
		fmt.Fprintf(p.Err, "[confirm] %s", prompt)
	}

	reader := p.getReader()
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return false, err
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes", nil
}

// WaitForEnter pauses until the user presses Enter (used for standalone Windows double-click launches).
func (p *Printer) WaitForEnter() {
	fmt.Fprint(p.Err, "\nPress Enter to exit...")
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

// SelectOptions presents a colored, column-aligned inline numbered menu with semantic descriptions
// and substring filtering (matching both label and description).
func (p *Printer) SelectOptions(title string, options []SelectOption) (string, bool, error) {
	if len(options) == 0 {
		return "", false, nil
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

		fmt.Fprintln(p.Err)
		if p.ColorErr {
			fmt.Fprintf(p.Err, "\x1b[1;36m%s\x1b[0m \x1b[2m(enter number, text to filter, or empty to cancel)\x1b[0m\n", title)
		} else {
			fmt.Fprintf(p.Err, "%s (enter number, text to filter, or empty to cancel)\n", title)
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
			p.Warn("Please enter a number between 1 and %d, filter text, or empty to cancel.", len(filtered))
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
			p.Warn("No items matched %q; showing all items.", input)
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
