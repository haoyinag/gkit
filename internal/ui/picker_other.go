//go:build !windows

package ui

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

func runStty(inFile *os.File, args ...string) (string, error) {
	cmd := exec.Command("stty", args...)
	cmd.Stdin = inFile
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

func getUnixTermSize(inFile *os.File) (int, int) {
	if out, err := runStty(inFile, "size"); err == nil {
		fields := strings.Fields(out)
		if len(fields) == 2 {
			h, err1 := strconv.Atoi(fields[0])
			w, err2 := strconv.Atoi(fields[1])
			if err1 == nil && err2 == nil && w >= 20 && h >= 6 {
				return w, h
			}
		}
	}
	w, h := 80, 24
	if v, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && v >= 20 {
		w = v
	}
	if v, err := strconv.Atoi(os.Getenv("LINES")); err == nil && v >= 6 {
		h = v
	}
	return w, h
}

func runInteractivePicker(p *Printer, title string, options []SelectOption) (string, bool, bool, error) {
	inFile, okIn := p.In.(*os.File)
	errFile, okErr := p.Err.(*os.File)
	if !okIn || !okErr || !isCharDevice(inFile) || !isCharDevice(errFile) || !p.ColorErr {
		return "", false, false, nil
	}

	savedMode, err := runStty(inFile, "-g")
	if err != nil || savedMode == "" {
		return "", false, false, nil
	}
	if _, err := runStty(inFile, "raw", "-echo"); err != nil {
		return "", false, false, nil
	}
	defer func() {
		_, _ = runStty(inFile, savedMode)
	}()

	width, height := getUnixTermSize(inFile)

	// Enter alternate screen, hide cursor, enable SGR 1006 mouse button reporting.
	fmt.Fprint(errFile, "\x1b[?1049h\x1b[?25l\x1b[?1000h\x1b[?1006h\x1b[H")
	defer fmt.Fprint(errFile, "\x1b[?1000l\x1b[?1006l\x1b[?25h\x1b[?1049l")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	state := newPickerState(title, options, width, height, p.ColorErr)
	fmt.Fprint(errFile, state.Render())

	byteCh := make(chan byte, 64)
	errCh := make(chan error, 1)
	go func() {
		buf := make([]byte, 32)
		for {
			n, rErr := inFile.Read(buf)
			for i := 0; i < n; i++ {
				byteCh <- buf[i]
			}
			if rErr != nil {
				errCh <- rErr
				return
			}
		}
	}()

	readByteTimeout := func(d time.Duration) (byte, bool) {
		select {
		case b := <-byteCh:
			return b, true
		case <-time.After(d):
			return 0, false
		}
	}

	for {
		select {
		case <-sigCh:
			return "", false, true, nil
		case rErr := <-errCh:
			return "", false, true, rErr
		case b := <-byteCh:
			var ev pickerEvent
			switch b {
			case 0x03, 0x04: // Ctrl+C / Ctrl+D
				ev.Kind = evCancel
			case '\r', '\n':
				ev.Kind = evConfirm
			case '\t':
				ev.Kind = evDown
			case 0x7f, 0x08:
				ev.Kind = evBackspace
			case 0x1b:
				next, ok := readByteTimeout(35 * time.Millisecond)
				if !ok {
					ev.Kind = evCancel
				} else if next == '[' {
					b2, ok2 := readByteTimeout(35 * time.Millisecond)
					if !ok2 {
						ev.Kind = evCancel
					} else {
						switch b2 {
						case 'A':
							ev.Kind = evUp
						case 'B':
							ev.Kind = evDown
						case 'Z':
							ev.Kind = evUp
						case '5':
							_, _ = readByteTimeout(20 * time.Millisecond) // '~'
							ev.Kind = evPageUp
						case '6':
							_, _ = readByteTimeout(20 * time.Millisecond) // '~'
							ev.Kind = evPageDown
						case '<':
							var seq strings.Builder
							for i := 0; i < 24; i++ {
								c, okC := readByteTimeout(25 * time.Millisecond)
								if !okC {
									break
								}
								seq.WriteByte(c)
								if c == 'M' || c == 'm' {
									break
								}
							}
							if mEv, okM := parseSGRMouse(seq.String()); okM {
								ev = mEv
							}
						}
					}
				}
			default:
				if b >= 0x20 {
					raw := []byte{b}
					for !utf8.FullRune(raw) && len(raw) < utf8.UTFMax {
						nb, okN := readByteTimeout(20 * time.Millisecond)
						if !okN {
							break
						}
						raw = append(raw, nb)
					}
					r, _ := utf8.DecodeRune(raw)
					if r != utf8.RuneError {
						ev.Kind = evChar
						ev.Rune = r
					}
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
}
