//go:build !windows

package ui

// IsStandaloneConsole always returns false on non-Windows platforms.
func IsStandaloneConsole() bool {
	return false
}
