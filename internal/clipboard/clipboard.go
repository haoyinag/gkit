package clipboard

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Copy writes text to the OS clipboard without appending a trailing newline.
func Copy(text string) error {
	candidates := commandsForOS(runtime.GOOS)
	if len(candidates) == 0 {
		return fmt.Errorf("clipboard copy is not supported on %s", runtime.GOOS)
	}

	var lastErr error
	for _, spec := range candidates {
		path, err := exec.LookPath(spec[0])
		if err != nil {
			lastErr = err
			continue
		}
		cmd := exec.Command(path, spec[1:]...)
		cmd.Stdin = strings.NewReader(text)
		if runtime.GOOS == "darwin" && !strings.Contains(strings.ToUpper(os.Getenv("LANG")+os.Getenv("LC_ALL")), "UTF-8") {
			cmd.Env = append(os.Environ(), "LANG=en_US.UTF-8")
		}
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s failed: %w", spec[0], err)
		}
		return nil
	}
	if lastErr != nil {
		return fmt.Errorf("no clipboard utility available: %w", lastErr)
	}
	return errors.New("no clipboard utility available")
}

func commandsForOS(goos string) [][]string {
	switch goos {
	case "windows":
		return [][]string{{"clip.exe"}, {"clip"}}
	case "darwin":
		return [][]string{{"pbcopy"}}
	default:
		return [][]string{
			{"wl-copy"},
			{"xclip", "-selection", "clipboard"},
			{"xsel", "--clipboard", "--input"},
		}
	}
}
