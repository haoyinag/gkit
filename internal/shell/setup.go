package shell

import (
	"encoding/base64"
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

// CacheScriptPath returns the path to the static cached init script for a given shell.
func CacheScriptPath(shellName, profilePath string) (string, error) {
	switch strings.ToLower(shellName) {
	case "powershell", "pwsh", "ps":
		return filepath.Join(filepath.Dir(profilePath), "gkit-init.ps1"), nil
	case "bash", "zsh":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".config", "gkit", "init."+strings.ToLower(shellName)), nil
	default:
		return "", fmt.Errorf("unsupported shell %q for setup", shellName)
	}
}

// InitLine builds the zero-spawn single-line source hook placed inside a shell profile.
func InitLine(shellName string, _ InitOptions) (string, error) {
	switch strings.ToLower(shellName) {
	case "bash":
		return `[ -f "$HOME/.config/gkit/init.bash" ] && . "$HOME/.config/gkit/init.bash"`, nil
	case "zsh":
		return `[ -f "$HOME/.config/gkit/init.zsh" ] && . "$HOME/.config/gkit/init.zsh"`, nil
	case "powershell", "pwsh", "ps":
		return `if (Test-Path "$PSScriptRoot\gkit-init.ps1") { . "$PSScriptRoot\gkit-init.ps1" }`, nil
	default:
		return "", fmt.Errorf("unsupported shell %q for setup", shellName)
	}
}

// FormatProfileBlock returns the fenced initialization block written to shell profiles.
func FormatProfileBlock(initLine string) string {
	return blockStart + "\n" + initLine + "\n" + blockEnd + "\n"
}

// SetupProfile writes the static cached init script and upserts the fenced hook in profilePath.
// On Windows PowerShell, both file writes are delegated to the host powershell process
// so unsigned binaries do not trigger enterprise DLP transparent encryption.
func SetupProfile(shellName, profilePath, cachePath, initScript, initLine string) (bool, error) {
	if runtime.GOOS == "windows" {
		switch strings.ToLower(shellName) {
		case "powershell", "pwsh", "ps":
			return upsertPowerShellViaHost(profilePath, cachePath, initScript, initLine)
		}
	}
	cacheUpdated, err := writeFileIfChanged(cachePath, initScript)
	if err != nil {
		return false, err
	}
	profileUpdated, err := UpsertProfileBlock(profilePath, initLine)
	if err != nil {
		return false, err
	}
	return cacheUpdated || profileUpdated, nil
}

func writeFileIfChanged(path, content string) (bool, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	if raw, err := os.ReadFile(path); err == nil {
		if strings.TrimPrefix(string(raw), "\xef\xbb\xbf") == content {
			return false, nil
		}
	} else if !os.IsNotExist(err) {
		return false, err
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return false, err
	}
	return true, nil
}

func upsertPowerShellViaHost(profilePath, cachePath, initScript, initLine string) (bool, error) {
	script := `
$ErrorActionPreference = 'Stop'
$p = $env:GKIT_SETUP_PROFILE
$cachePath = $env:GKIT_SETUP_CACHE
$line = $env:GKIT_SETUP_LINE
$startMarker = '# >>> gkit initialize >>>'
$endMarker = '# <<< gkit initialize <<<'
$utf8Bom = New-Object System.Text.UTF8Encoding $true

$b64 = [Console]::In.ReadToEnd().Trim()
$cacheContent = [System.Text.Encoding]::UTF8.GetString([System.Convert]::FromBase64String($b64))
$cacheContent = $cacheContent -replace "` + "`r`n" + `", "` + "`n" + `" -replace "` + "`n" + `", "` + "`r`n" + `"

$cacheDir = Split-Path -Parent $cachePath
if ($cacheDir -and -not (Test-Path $cacheDir)) { New-Item -ItemType Directory -Force -Path $cacheDir | Out-Null }
$cacheUpdated = $true
if (Test-Path $cachePath) {
    $existingCache = [System.IO.File]::ReadAllText($cachePath, [System.Text.Encoding]::UTF8).TrimStart([char]0xFEFF)
    if ($existingCache -eq $cacheContent) { $cacheUpdated = $false }
}
if ($cacheUpdated) {
    [System.IO.File]::WriteAllText($cachePath, $cacheContent, $utf8Bom)
}

$dir = Split-Path -Parent $p
if ($dir -and -not (Test-Path $dir)) { New-Item -ItemType Directory -Force -Path $dir | Out-Null }
$existing = ''
if (Test-Path $p) {
    $existing = [System.IO.File]::ReadAllText($p, [System.Text.Encoding]::UTF8).TrimStart([char]0xFEFF)
}
$block = "$startMarker` + "`r`n" + `$line` + "`r`n" + `$endMarker` + "`r`n" + `"
$sIdx = $existing.IndexOf($startMarker)
$eIdx = $existing.IndexOf($endMarker)
if ($sIdx -ge 0 -and $eIdx -gt $sIdx) {
    $after = $eIdx + $endMarker.Length
    if ($after -lt $existing.Length -and $existing[$after] -eq "` + "`r" + `") { $after++ }
    if ($after -lt $existing.Length -and $existing[$after] -eq "` + "`n" + `") { $after++ }
    $next = $existing.Substring(0, $sIdx) + $block + $existing.Substring($after)
} else {
    $prefix = $existing
    if ($prefix -ne '' -and -not $prefix.EndsWith("` + "`n" + `")) { $prefix += "` + "`r`n" + `" }
    if ($prefix -ne '') { $prefix += "` + "`r`n" + `" }
    $next = $prefix + $block
}
$profileUpdated = ($next -ne $existing)
if ($profileUpdated) {
    [System.IO.File]::WriteAllText($p, $next, $utf8Bom)
}
if ($cacheUpdated -or $profileUpdated) {
    Write-Output 'UPDATED'
} else {
    Write-Output 'UNCHANGED'
}
`
	cmd := exec.Command("powershell", "-NoProfile", "-Command", script)
	cmd.Stdin = strings.NewReader(base64.StdEncoding.EncodeToString([]byte(initScript)))
	cmd.Env = append(os.Environ(),
		"GKIT_SETUP_PROFILE="+profilePath,
		"GKIT_SETUP_CACHE="+cachePath,
		"GKIT_SETUP_LINE="+initLine,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return false, fmt.Errorf("powershell profile update failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return strings.Contains(string(out), "UPDATED"), nil
}

// UpsertProfileBlock idempotently writes or replaces the fenced gkit init block in profilePath.
func UpsertProfileBlock(profilePath, initLine string) (updated bool, err error) {
	if err := os.MkdirAll(filepath.Dir(profilePath), 0o755); err != nil {
		return false, err
	}

	var existing string
	if raw, readErr := os.ReadFile(profilePath); readErr == nil {
		existing = strings.TrimPrefix(string(raw), "\xef\xbb\xbf")
	} else if !os.IsNotExist(readErr) {
		return false, readErr
	}

	block := FormatProfileBlock(initLine)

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
