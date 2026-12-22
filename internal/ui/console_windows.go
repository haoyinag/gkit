//go:build windows

package ui

import "unsafe"

var procGetConsoleProcessList = kernel32.NewProc("GetConsoleProcessList")

// IsStandaloneConsole returns true when the current process is the sole owner
// of its Windows console window (typically launched by double-clicking gkit.exe).
func IsStandaloneConsole() bool {
	var pids [2]uint32
	r1, _, _ := procGetConsoleProcessList.Call(
		uintptr(unsafe.Pointer(&pids[0])),
		uintptr(len(pids)),
	)
	return r1 == 1
}
