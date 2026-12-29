//go:build windows

package ui

import (
	"encoding/binary"
	"fmt"
	"os"
	"unsafe"
)

const (
	enableProcessedInput = 0x0001
	enableLineInput      = 0x0002
	enableEchoInput      = 0x0004
	enableWindowInput    = 0x0008
	enableMouseInput     = 0x0010
	enableQuickEditMode  = 0x0040
	enableExtendedFlags  = 0x0080

	eventTypeKey        = 0x0001
	eventTypeMouse      = 0x0002
	eventTypeWindowSize = 0x0004

	vkBack   = 0x08
	vkTab    = 0x09
	vkReturn = 0x0D
	vkEscape = 0x1B
	vkPrior  = 0x21
	vkNext   = 0x22
	vkUp     = 0x26
	vkDown   = 0x28

	ctrlRightPressed = 0x0004
	ctrlLeftPressed  = 0x0008
	shiftPressed     = 0x0010

	fromLeft1stButton = 0x0001
	mouseWheeled      = 0x0004
)

var (
	procReadConsoleInputW          = kernel32.NewProc("ReadConsoleInputW")
	procGetConsoleScreenBufferInfo = kernel32.NewProc("GetConsoleScreenBufferInfo")
)

type coord struct {
	X int16
	Y int16
}

type smallRect struct {
	Left   int16
	Top    int16
	Right  int16
	Bottom int16
}

type consoleScreenBufferInfo struct {
	Size              coord
	CursorPosition    coord
	Attributes        uint16
	Window            smallRect
	MaximumWindowSize coord
}

type inputRecord struct {
	EventType uint16
	_         uint16
	Event     [16]byte
}

func getConsoleWindowInfo(handle uintptr) (width, height, winTop int, ok bool) {
	var info consoleScreenBufferInfo
	r1, _, _ := procGetConsoleScreenBufferInfo.Call(handle, uintptr(unsafe.Pointer(&info)))
	if r1 == 0 {
		return 80, 24, 0, false
	}
	w := int(info.Window.Right-info.Window.Left) + 1
	h := int(info.Window.Bottom-info.Window.Top) + 1
	return w, h, int(info.Window.Top), true
}

func runInteractivePicker(p *Printer, title string, options []SelectOption) (string, bool, bool, error) {
	inFile, okIn := p.In.(*os.File)
	errFile, okErr := p.Err.(*os.File)
	if !okIn || !okErr || !isCharDevice(inFile) || !isCharDevice(errFile) || !p.ColorErr {
		return "", false, false, nil
	}

	inHandle := inFile.Fd()
	errHandle := errFile.Fd()

	var origInMode uint32
	if r1, _, _ := procGetConsoleMode.Call(inHandle, uintptr(unsafe.Pointer(&origInMode))); r1 == 0 {
		// Not a Win32 console (e.g. Mintty PTY); fall back safely to line-based menu.
		return "", false, false, nil
	}

	width, height, _, okInfo := getConsoleWindowInfo(errHandle)
	if !okInfo {
		return "", false, false, nil
	}

	newInMode := (origInMode | enableExtendedFlags | enableMouseInput | enableWindowInput) &^
		(enableQuickEditMode | enableLineInput | enableEchoInput | enableProcessedInput)
	if r1, _, _ := procSetConsoleMode.Call(inHandle, uintptr(newInMode)); r1 == 0 {
		return "", false, false, nil
	}
	defer procSetConsoleMode.Call(inHandle, uintptr(origInMode))

	fmt.Fprint(errFile, "\x1b[?1049h\x1b[?25l\x1b[H")
	defer fmt.Fprint(errFile, "\x1b[?25h\x1b[?1049l")

	state := newPickerState(title, options, width, height, p.ColorErr)
	fmt.Fprint(errFile, state.Render())

	var rec inputRecord
	var readCount uint32

	for {
		r1, _, err := procReadConsoleInputW.Call(
			inHandle,
			uintptr(unsafe.Pointer(&rec)),
			1,
			uintptr(unsafe.Pointer(&readCount)),
		)
		if r1 == 0 {
			return "", false, true, err
		}
		if readCount == 0 {
			continue
		}

		var ev pickerEvent
		switch rec.EventType {
		case eventTypeKey:
			keyDown := binary.LittleEndian.Uint32(rec.Event[0:4])
			if keyDown == 0 {
				continue
			}
			vk := binary.LittleEndian.Uint16(rec.Event[6:8])
			ch := rune(binary.LittleEndian.Uint16(rec.Event[10:12]))
			ctrlState := binary.LittleEndian.Uint32(rec.Event[12:16])
			ctrlHeld := (ctrlState & (ctrlLeftPressed | ctrlRightPressed)) != 0
			shiftHeld := (ctrlState & shiftPressed) != 0

			switch {
			case ch == 3 || (ctrlHeld && (vk == 'C' || vk == 'c')):
				ev.Kind = evCancel
			case vk == vkEscape:
				ev.Kind = evCancel
			case vk == vkReturn:
				ev.Kind = evConfirm
			case vk == vkUp:
				ev.Kind = evUp
			case vk == vkDown:
				ev.Kind = evDown
			case vk == vkTab:
				if shiftHeld {
					ev.Kind = evUp
				} else {
					ev.Kind = evDown
				}
			case vk == vkPrior:
				ev.Kind = evPageUp
			case vk == vkNext:
				ev.Kind = evPageDown
			case vk == vkBack:
				ev.Kind = evBackspace
			case ch >= 0x20:
				ev.Kind = evChar
				ev.Rune = ch
			}
		case eventTypeMouse:
			mouseY := int(int16(binary.LittleEndian.Uint16(rec.Event[2:4])))
			btnState := binary.LittleEndian.Uint32(rec.Event[4:8])
			flags := binary.LittleEndian.Uint32(rec.Event[12:16])

			if flags&mouseWheeled != 0 {
				delta := int16(btnState >> 16)
				if delta > 0 {
					ev.Kind = evWheelUp
				} else if delta < 0 {
					ev.Kind = evWheelDown
				}
			} else if flags == 0 && (btnState&fromLeft1stButton) != 0 {
				_, _, winTop, _ := getConsoleWindowInfo(errHandle)
				ev.Kind = evMouseClick
				ev.Row = mouseY - winTop
			}
		case eventTypeWindowSize:
			w, h, _, okSize := getConsoleWindowInfo(errHandle)
			if okSize {
				ev.Kind = evResize
				ev.Width = w
				ev.Height = h
			}
		}

		if ev.Kind == evNone {
			continue
		}
		action, val := state.Handle(ev)
		switch action {
		case actionConfirm:
			return val, true, true, nil
		case actionCancel:
			return "", false, true, nil
		default:
			fmt.Fprint(errFile, state.Render())
		}
	}
}
