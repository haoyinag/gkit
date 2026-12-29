package ui

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/haoyinag/gkit/internal/i18n"
)

type pickerEventKind int

const (
	evNone pickerEventKind = iota
	evUp
	evDown
	evPageUp
	evPageDown
	evConfirm
	evCancel
	evBackspace
	evChar
	evMouseClick
	evWheelUp
	evWheelDown
	evResize
)

type pickerEvent struct {
	Kind   pickerEventKind
	Rune   rune
	Row    int
	Width  int
	Height int
}

type pickerAction int

const (
	actionContinue pickerAction = iota
	actionConfirm
	actionCancel
)

const pickerListStartRow = 2

type pickerState struct {
	title    string
	all      []SelectOption
	filtered []SelectOption
	filter   []rune
	selected int
	scroll   int
	width    int
	height   int
	color    bool
}

func newPickerState(title string, options []SelectOption, width, height int, color bool) *pickerState {
	if width < 40 {
		width = 80
	}
	if height < 6 {
		height = 24
	}
	s := &pickerState{
		title:  title,
		all:    options,
		width:  width,
		height: height,
		color:  color,
	}
	s.applyFilter()
	return s
}

func (s *pickerState) visibleRows() int {
	rows := s.height - pickerListStartRow - 1
	if rows < 1 {
		return 1
	}
	return rows
}

func (s *pickerState) applyFilter() {
	query := strings.ToLower(strings.TrimSpace(string(s.filter)))
	if query == "" {
		s.filtered = s.all
	} else {
		next := make([]SelectOption, 0, len(s.all))
		for _, opt := range s.all {
			if strings.Contains(strings.ToLower(opt.Label), query) ||
				strings.Contains(strings.ToLower(opt.Desc), query) ||
				strings.Contains(strings.ToLower(opt.Value), query) {
				next = append(next, opt)
			}
		}
		s.filtered = next
	}
	s.selected = 0
	s.scroll = 0
}

func (s *pickerState) ensureVisible() {
	if len(s.filtered) == 0 {
		s.selected = 0
		s.scroll = 0
		return
	}
	if s.selected < 0 {
		s.selected = 0
	}
	if s.selected >= len(s.filtered) {
		s.selected = len(s.filtered) - 1
	}
	vis := s.visibleRows()
	if s.selected < s.scroll {
		s.scroll = s.selected
	}
	if s.selected >= s.scroll+vis {
		s.scroll = s.selected - vis + 1
	}
	maxScroll := len(s.filtered) - vis
	if maxScroll < 0 {
		maxScroll = 0
	}
	if s.scroll > maxScroll {
		s.scroll = maxScroll
	}
	if s.scroll < 0 {
		s.scroll = 0
	}
}

func (s *pickerState) Handle(ev pickerEvent) (pickerAction, string) {
	switch ev.Kind {
	case evCancel:
		return actionCancel, ""
	case evConfirm:
		if len(s.filtered) > 0 && s.selected >= 0 && s.selected < len(s.filtered) {
			return actionConfirm, s.filtered[s.selected].Value
		}
		return actionContinue, ""
	case evUp:
		if len(s.filtered) > 0 {
			s.selected = (s.selected - 1 + len(s.filtered)) % len(s.filtered)
			s.ensureVisible()
		}
	case evDown:
		if len(s.filtered) > 0 {
			s.selected = (s.selected + 1) % len(s.filtered)
			s.ensureVisible()
		}
	case evPageUp:
		if len(s.filtered) > 0 {
			s.selected -= s.visibleRows()
			if s.selected < 0 {
				s.selected = 0
			}
			s.ensureVisible()
		}
	case evPageDown:
		if len(s.filtered) > 0 {
			s.selected += s.visibleRows()
			if s.selected >= len(s.filtered) {
				s.selected = len(s.filtered) - 1
			}
			s.ensureVisible()
		}
	case evWheelUp:
		if len(s.filtered) > 0 {
			s.scroll -= 3
			if s.scroll < 0 {
				s.scroll = 0
			}
			if s.selected >= s.scroll+s.visibleRows() {
				s.selected = s.scroll + s.visibleRows() - 1
			}
			s.ensureVisible()
		}
	case evWheelDown:
		if len(s.filtered) > 0 {
			maxScroll := len(s.filtered) - s.visibleRows()
			if maxScroll < 0 {
				maxScroll = 0
			}
			s.scroll += 3
			if s.scroll > maxScroll {
				s.scroll = maxScroll
			}
			if s.selected < s.scroll {
				s.selected = s.scroll
			}
			s.ensureVisible()
		}
	case evBackspace:
		if len(s.filter) > 0 {
			s.filter = s.filter[:len(s.filter)-1]
			s.applyFilter()
		}
	case evChar:
		if unicode.IsPrint(ev.Rune) {
			s.filter = append(s.filter, ev.Rune)
			s.applyFilter()
		}
	case evMouseClick:
		rel := ev.Row - pickerListStartRow
		if rel >= 0 && rel < s.visibleRows() {
			idx := s.scroll + rel
			if idx >= 0 && idx < len(s.filtered) {
				s.selected = idx
				return actionConfirm, s.filtered[idx].Value
			}
		}
	case evResize:
		if ev.Width >= 40 {
			s.width = ev.Width
		}
		if ev.Height >= 6 {
			s.height = ev.Height
		}
		s.ensureVisible()
	}
	return actionContinue, ""
}

func (s *pickerState) Render() string {
	var b strings.Builder
	maxCols := s.width - 1
	if maxCols < 20 {
		maxCols = 20
	}

	b.WriteString("\x1b[H")

	// Row 0: title + compact controls hint.
	hint := i18n.T("(Up/Down/Tab, Click, Type to filter, Enter, Esc)", "（↑/↓/Tab 移动，鼠标点击选中，输入过滤，Enter 确认，Esc 取消）")
	titlePlain := s.title + " " + hint
	if s.color {
		titleAvail := maxCols - displayWidth(s.title) - 1
		if titleAvail > 4 {
			fmt.Fprintf(&b, "\x1b[1;36m%s\x1b[0m \x1b[2m%s\x1b[0m\x1b[K\r\n", s.title, truncateCols(hint, titleAvail))
		} else {
			fmt.Fprintf(&b, "\x1b[1;36m%s\x1b[0m\x1b[K\r\n", truncateCols(s.title, maxCols))
		}
	} else {
		fmt.Fprintf(&b, "%s\x1b[K\r\n", truncateCols(titlePlain, maxCols))
	}

	// Row 1: live filter bar.
	filterLabel := i18n.T("Filter:", "过滤：")
	filterText := string(s.filter)
	if filterText == "" {
		placeholder := i18n.T("(type to filter)", "（直接输入关键字过滤）")
		if s.color {
			fmt.Fprintf(&b, "\x1b[2m%s %s\x1b[0m\x1b[K\r\n", filterLabel, truncateCols(placeholder, maxCols-displayWidth(filterLabel)-1))
		} else {
			fmt.Fprintf(&b, "%s %s\x1b[K\r\n", filterLabel, truncateCols(placeholder, maxCols-displayWidth(filterLabel)-1))
		}
	} else {
		avail := maxCols - displayWidth(filterLabel) - 1
		if s.color {
			fmt.Fprintf(&b, "\x1b[1;33m%s\x1b[0m %s\x1b[K\r\n", filterLabel, truncateCols(filterText, avail))
		} else {
			fmt.Fprintf(&b, "%s %s\x1b[K\r\n", filterLabel, truncateCols(filterText, avail))
		}
	}

	// Rows 2..height-2: visible options.
	vis := s.visibleRows()
	maxLabel := 0
	for _, opt := range s.filtered {
		if w := displayWidth(opt.Label); w > maxLabel {
			maxLabel = w
		}
	}
	if maxLabel > 32 {
		maxLabel = 32
	}

	if len(s.filtered) == 0 {
		emptyMsg := i18n.T("  (no matching items)", "  （无匹配项）")
		if s.color {
			fmt.Fprintf(&b, "\x1b[33m%s\x1b[0m\x1b[K\r\n", truncateCols(emptyMsg, maxCols))
		} else {
			fmt.Fprintf(&b, "%s\x1b[K\r\n", truncateCols(emptyMsg, maxCols))
		}
		for row := 1; row < vis; row++ {
			b.WriteString("\x1b[K\r\n")
		}
	} else {
		for row := 0; row < vis; row++ {
			idx := s.scroll + row
			if idx >= len(s.filtered) {
				b.WriteString("\x1b[K\r\n")
				continue
			}
			opt := s.filtered[idx]
			labelText := truncateCols(opt.Label, maxLabel)
			pad := maxLabel - displayWidth(labelText)
			if pad < 0 {
				pad = 0
			}
			descAvail := maxCols - 4 - maxLabel - 2
			descText := ""
			if opt.Desc != "" && descAvail > 4 {
				descText = truncateCols(opt.Desc, descAvail)
			}

			if idx == s.selected {
				if s.color {
					if descText != "" {
						fmt.Fprintf(&b, "  \x1b[1;32m> %s%s\x1b[0m  \x1b[2m%s\x1b[0m\x1b[K\r\n", labelText, strings.Repeat(" ", pad), descText)
					} else {
						fmt.Fprintf(&b, "  \x1b[1;32m> %s\x1b[0m\x1b[K\r\n", labelText)
					}
				} else {
					if descText != "" {
						fmt.Fprintf(&b, "  > %s%s  %s\x1b[K\r\n", labelText, strings.Repeat(" ", pad), descText)
					} else {
						fmt.Fprintf(&b, "  > %s\x1b[K\r\n", labelText)
					}
				}
			} else {
				if s.color {
					if descText != "" {
						fmt.Fprintf(&b, "    \x1b[36m%s%s\x1b[0m  \x1b[2m%s\x1b[0m\x1b[K\r\n", labelText, strings.Repeat(" ", pad), descText)
					} else {
						fmt.Fprintf(&b, "    \x1b[36m%s\x1b[0m\x1b[K\r\n", labelText)
					}
				} else {
					if descText != "" {
						fmt.Fprintf(&b, "    %s%s  %s\x1b[K\r\n", labelText, strings.Repeat(" ", pad), descText)
					} else {
						fmt.Fprintf(&b, "    %s\x1b[K\r\n", labelText)
					}
				}
			}
		}
	}

	// Bottom status row (no trailing newline to avoid scrolling the last line).
	var status string
	if len(s.filtered) == 0 {
		status = i18n.Tf("0/%d items", "0/%d 项", len(s.all))
	} else {
		status = i18n.Tf("%d/%d items", "%d/%d 项", s.selected+1, len(s.filtered))
	}
	if s.color {
		fmt.Fprintf(&b, "\x1b[2m%s\x1b[0m\x1b[K\x1b[J", truncateCols(status, maxCols))
	} else {
		fmt.Fprintf(&b, "%s\x1b[K\x1b[J", truncateCols(status, maxCols))
	}
	return b.String()
}

// parseSGRMouse parses an SGR 1006 mouse sequence payload after "\x1b[<",
// e.g. "0;12;5M" (left press at col 12, row 5, 1-based) or "64;12;5M" (wheel up).
func parseSGRMouse(payload string) (pickerEvent, bool) {
	if len(payload) < 5 {
		return pickerEvent{}, false
	}
	last := payload[len(payload)-1]
	if last != 'M' && last != 'm' {
		return pickerEvent{}, false
	}
	// Ignore button release events ('m').
	if last == 'm' {
		return pickerEvent{}, true
	}
	parts := strings.Split(payload[:len(payload)-1], ";")
	if len(parts) != 3 {
		return pickerEvent{}, false
	}
	btn, err1 := strconv.Atoi(parts[0])
	_, err2 := strconv.Atoi(parts[1])
	row, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return pickerEvent{}, false
	}
	switch btn {
	case 0:
		// Left button press (convert 1-based terminal row to 0-based screen row).
		return pickerEvent{Kind: evMouseClick, Row: row - 1}, true
	case 64:
		return pickerEvent{Kind: evWheelUp}, true
	case 65:
		return pickerEvent{Kind: evWheelDown}, true
	default:
		return pickerEvent{}, true
	}
}

func runeDisplayWidth(r rune) int {
	if r < 0x20 || r == 0x7f {
		return 0
	}
	if isWideRune(r) {
		return 2
	}
	return 1
}

func displayWidth(s string) int {
	w := 0
	for _, r := range s {
		w += runeDisplayWidth(r)
	}
	return w
}

func truncateCols(s string, maxCols int) string {
	if maxCols <= 0 {
		return ""
	}
	if displayWidth(s) <= maxCols {
		return s
	}
	if maxCols <= 3 {
		var b strings.Builder
		w := 0
		for _, r := range s {
			rw := runeDisplayWidth(r)
			if w+rw > maxCols {
				break
			}
			b.WriteRune(r)
			w += rw
		}
		return b.String()
	}
	target := maxCols - 3
	var b strings.Builder
	w := 0
	for _, r := range s {
		rw := runeDisplayWidth(r)
		if w+rw > target {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	b.WriteString("...")
	return b.String()
}

func isWideRune(r rune) bool {
	return (r >= 0x1100 && r <= 0x115F) ||
		(r >= 0x2E80 && r <= 0xA4CF) ||
		(r >= 0xAC00 && r <= 0xD7A3) ||
		(r >= 0xF900 && r <= 0xFAFF) ||
		(r >= 0xFE10 && r <= 0xFE19) ||
		(r >= 0xFE30 && r <= 0xFE6F) ||
		(r >= 0xFF00 && r <= 0xFF60) ||
		(r >= 0xFFE0 && r <= 0xFFE6) ||
		(r >= 0x20000 && r <= 0x2FFFD)
}
