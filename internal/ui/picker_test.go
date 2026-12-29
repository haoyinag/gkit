package ui

import (
	"strings"
	"testing"
)

func TestPickerStateNavigationFilterAndMouseClick(t *testing.T) {
	opts := []SelectOption{
		{Value: "list", Label: "list (gList)", Desc: "Display compact command catalog"},
		{Value: "local", Label: "local (gLocal)", Desc: "Create local branch"},
		{Value: "log", Label: "log (gLog)", Desc: "Show commits"},
		{Value: "latest", Label: "latest (gLatest)", Desc: "Show latest commit"},
		{Value: "show", Label: "show (gShow)", Desc: "Inspect commit files"},
	}

	// Height 6 => listStartRow=2, footer=1 => visibleRows=3.
	st := newPickerState("gkit menu", opts, 60, 6, true)

	// Default selection starts at index 0; Enter confirms immediately.
	act, val := st.Handle(pickerEvent{Kind: evConfirm})
	if act != actionConfirm || val != "list" {
		t.Fatalf("expected immediate confirm of first item 'list', got act=%v val=%q", act, val)
	}

	// Up wraps to last item; Down wraps back to 0.
	st.Handle(pickerEvent{Kind: evUp})
	if st.selected != len(opts)-1 || st.scroll != 2 {
		t.Fatalf("expected wrap to last item (idx=%d, scroll=2), got idx=%d scroll=%d", len(opts)-1, st.selected, st.scroll)
	}
	st.Handle(pickerEvent{Kind: evDown})
	if st.selected != 0 || st.scroll != 0 {
		t.Fatalf("expected wrap back to 0, got idx=%d scroll=%d", st.selected, st.scroll)
	}

	// Mouse click on header row (0 or 1) is ignored.
	if act, _ := st.Handle(pickerEvent{Kind: evMouseClick, Row: 0}); act != actionContinue {
		t.Fatalf("expected header click to be ignored, got %v", act)
	}

	// Wheel down scrolls viewport; clicking visible row 1 selects scrolled item.
	st.Handle(pickerEvent{Kind: evWheelDown})
	if st.scroll != 2 {
		t.Fatalf("expected scroll=2 after wheel down, got %d", st.scroll)
	}
	act, val = st.Handle(pickerEvent{Kind: evMouseClick, Row: pickerListStartRow + 1})
	if act != actionConfirm || val != "latest" {
		t.Fatalf("expected mouse click on scrolled row 1 to select 'latest', got act=%v val=%q", act, val)
	}

	// Live filter narrows options and backspace restores.
	st.Handle(pickerEvent{Kind: evChar, Rune: 'g'})
	st.Handle(pickerEvent{Kind: evChar, Rune: 's'})
	st.Handle(pickerEvent{Kind: evChar, Rune: 'h'})
	if len(st.filtered) != 1 || st.filtered[0].Value != "show" {
		t.Fatalf("expected filter 'gsh' to match 'show', got %+v", st.filtered)
	}
	st.Handle(pickerEvent{Kind: evBackspace})
	st.Handle(pickerEvent{Kind: evBackspace})
	st.Handle(pickerEvent{Kind: evBackspace})
	if len(st.filtered) != len(opts) {
		t.Fatalf("expected backspace to restore all %d options, got %d", len(opts), len(st.filtered))
	}

	// Render contains active cursor '>' and does not emit numbered prompt.
	out := st.Render()
	if !strings.Contains(out, "> list (gList)") {
		t.Fatalf("expected rendered active item, got:\n%s", out)
	}
}

func TestParseSGRMouseAndCJKTruncation(t *testing.T) {
	ev, ok := parseSGRMouse("0;15;5M")
	if !ok || ev.Kind != evMouseClick || ev.Row != 4 {
		t.Fatalf("expected left click row 4, got ok=%v ev=%+v", ok, ev)
	}
	ev, ok = parseSGRMouse("0;15;5m")
	if !ok || ev.Kind != evNone {
		t.Fatalf("expected button release to be ignored, got ok=%v ev=%+v", ok, ev)
	}
	ev, ok = parseSGRMouse("64;10;3M")
	if !ok || ev.Kind != evWheelUp {
		t.Fatalf("expected wheel up, got ok=%v ev=%+v", ok, ev)
	}
	ev, ok = parseSGRMouse("65;10;3M")
	if !ok || ev.Kind != evWheelDown {
		t.Fatalf("expected wheel down, got ok=%v ev=%+v", ok, ev)
	}
	if _, ok := parseSGRMouse("bad"); ok {
		t.Fatalf("expected malformed payload to fail")
	}

	trunc := truncateCols("查看当前分支提交记录", 10)
	if displayWidth(trunc) > 10 || !strings.HasSuffix(trunc, "...") {
		t.Fatalf("expected CJK truncation <= 10 cols with ellipsis, got %q (width=%d)", trunc, displayWidth(trunc))
	}
}
