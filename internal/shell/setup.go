package shell

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	blockStart = "# >>> gkit initialize >>>"
	blockEnd   = "# <<< gkit initialize <<<"
)

// DetectShell guesses the active shell from environment variables and OS defaults.
func DetectShell() string {
	if os.Getenv("PSModulePath") != "" && runtime.GOOS == "windows" {
		// Inside PowerShell on Windows (unless explicitly in Git Bash / MSYS).
		if os.Getenv("MSYSTEM") == "" && os.Getenv("BASH_VERSION") == "" {
			return "powershell"
		}
	}
	sh := strings.ToLower(os.Getenv("SHELL"))
	switch {
	case strings.Contains(sh, "zsh"):
		return "zsh"
	case strings.Contains(sh, "bash"):
		return "bash"
	}
	if os.Getenv("MSYSTEM") != "" {
		return "bash"
	}
	if runtime.GOOS == "windows" {
		return "powershell"
	}
	if runtime.GOOS == "darwin" {
		return "zsh"
	}
	return "bash"
}

// ProfilePath returns the default profile file path for a given shell.
func ProfilePath(shellName string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch strings.ToLower(shellName) {
	case "bash":
		return filepath.Join(home, ".bashrc"), nil
	case "zsh":
		return filepath.Join(home, ".zshrc"), nil
	case "powershell", "pwsh", "ps":
		if runtime.GOOS == "windows" {
			// Query PowerShell for the real $PROFILE path (handles OneDrive Documents redirection).
			if out, err := exec.Command("powershell", "-NoProfile", "-Command", "$PROFILE").Output(); err == nil {
				if p := strings.TrimSpace(string(out)); p != "" {
					return p, nil
				}
			}
			return filepath.Join(home, "Documents", "WindowsPowerShell", "Microsoft.PowerShell_profile.ps1"), nil
		}
		return filepath.Join(home, ".config", "powershell", "Microsoft.PowerShell_profile.ps1"), nil
	default:
		return "", fmt.Errorf("auto-setup does not manage profile files for %q (use `gkit init %s` directly)", shellName, shellName)
	}
}

// InitLine builds the single-line eval hook placed inside a shell profile.
func InitLine(shellName string, opts InitOptions) (string, error) {
	var flags []string
	if opts.WithG {
		flags = append(flags, "--with-g")
	}
	if !opts.WithCamel {
		flags = append(flags, "--no-camel")
	}
	flagStr := ""
	if len(flags) > 0 {
		flagStr = " " + strings.Join(flags, " ")
	}

	switch strings.ToLower(shellName) {
	case "bash":
		return fmt.Sprintf(`eval "$(gkit init bash%s)"`, flagStr), nil
	case "zsh":
		return fmt.Sprintf(`eval "$(gkit init zsh%s)"`, flagStr), nil
	case "powershell", "pwsh", "ps":
		return fmt.Sprintf(`gkit init powershell%s | Out-String | Invoke-Expression`, flagStr), nil
	default:
		return "", fmt.Errorf("unsupported shell %q for setup", shellName)
	}
}

// UpsertProfileBlock idempotently writes or replaces the fenced gkit init block in profilePath.
func UpsertProfileBlock(profilePath, initLine string) (updated bool, err error) {
	if err := os.MkdirAll(filepath.Dir(profilePath), 0o755); err != nil {
		return false, err
	}

	var existing string
	if raw, readErr := os.ReadFile(profilePath); readErr == nil {
		existing = string(raw)
	} else if !os.IsNotExist(readErr) {
		return false, readErr
	}

	block := blockStart + "\n" + initLine + "\n" + blockEnd + "\n"

	startIdx := strings.Index(existing, blockStart)
	endIdx := strings.Index(existing, blockEnd)
	var next string
	if startIdx >= 0 && endIdx > startIdx {
		afterEnd := endIdx + len(blockEnd)
		if afterEnd < len(existing) && existing[afterEnd] == '\r' {
			afterEnd++
		}
		if afterEnd < len(existing) && existing[afterEnd] == '\n' {
			afterEnd++
		}
		next = existing[:startIdx] + block + existing[afterEnd:]
	} else {
		if existing != "" && !strings.HasSuffix(existing, "\n") {
			existing += "\n"
		}
		if existing != "" {
			existing += "\n"
		}
		next = existing + block
	}

	if next == existing {
		return false, nil
	}
	if err := os.WriteFile(profilePath, []byte(next), 0o644); err != nil {
		return false, err
	}
	return true, nil
}
