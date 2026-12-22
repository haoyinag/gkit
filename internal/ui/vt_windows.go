//go:build windows

package ui

import (
	"os"
	"syscall"
	"unsafe"
)

const enableVirtualTerminalProcessing = 0x0004

var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode = kernel32.NewProc("SetConsoleMode")
)

// enableVT attempts to enable ANSI/VT processing on a Windows console handle.
// Returns true if the handle is a terminal that supports ANSI escape sequences.
func enableVT(f *os.File) bool {
	if !isCharDevice(f) {
		return false
	}
	handle := f.Fd()
	var mode uint32
	r1, _, _ := procGetConsoleMode.Call(handle, uintptr(unsafe.Pointer(&mode)))
	if r1 == 0 {
		// Not a Windows console (e.g. Mintty / Git Bash PTY), which supports ANSI natively.
		return true
	}
	if mode&enableVirtualTerminalProcessing != 0 {
		return true
	}
	r2, _, _ := procSetConsoleMode.Call(handle, uintptr(mode|enableVirtualTerminalProcessing))
	return r2 != 0
}
