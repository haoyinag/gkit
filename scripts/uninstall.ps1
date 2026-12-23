#Requires -Version 5.1
<#
.SYNOPSIS
    Uninstaller for gkit on Windows.
.EXAMPLE
    irm https://raw.githubusercontent.com/haoyinag/gkit/master/scripts/uninstall.ps1 | iex
#>
param(
    [string]$InstallDir = "$env:LOCALAPPDATA\gkit\bin",
    [switch]$Purge = $false
)

$ErrorActionPreference = "Stop"

$gkitBin = Join-Path $InstallDir "gkit.exe"
$gkitCmd = $null
if (Test-Path $gkitBin) {
    $gkitCmd = $gkitBin
} else {
    $found = Get-Command gkit -ErrorAction SilentlyContinue
    if ($found) { $gkitCmd = $found.Source }
}

if ($gkitCmd) {
    Write-Host "[step] Removing gkit shell integration..." -ForegroundColor Cyan
    try {
        & $gkitCmd setup --remove --all
    } catch {
        Write-Host "[warn] Could not run 'gkit setup --remove --all': $_" -ForegroundColor Yellow
    }
}

# Remove binary and leftover .old file
foreach ($target in @($gkitBin, "$gkitBin.old")) {
    if (Test-Path $target) {
        Remove-Item -Path $target -Force
        Write-Host "[ok] Removed $target" -ForegroundColor Green
    }
}
if ((Test-Path $InstallDir) -and -not (Get-ChildItem -Path $InstallDir -Force)) {
    Remove-Item -Path $InstallDir -Force -ErrorAction SilentlyContinue
}
$parentDir = Split-Path -Parent $InstallDir
if ($parentDir -and (Test-Path $parentDir) -and -not (Get-ChildItem -Path $parentDir -Force)) {
    Remove-Item -Path $parentDir -Force -ErrorAction SilentlyContinue
}

# Remove InstallDir from User PATH
$normTarget = $InstallDir.TrimEnd("\").ToLowerInvariant()
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath) {
    $parts = $userPath -split ";" | Where-Object { $_ -ne "" }
    $filtered = $parts | Where-Object { $_.TrimEnd("\").ToLowerInvariant() -ne $normTarget }
    if ($filtered.Count -ne $parts.Count) {
        [Environment]::SetEnvironmentVariable("Path", ($filtered -join ";"), "User")
        Write-Host "[ok] Removed $InstallDir from User PATH." -ForegroundColor Green
    }
}

$configDir = Join-Path $env:APPDATA "gkit"
$configFile = Join-Path $configDir "commands.json"
if ($Purge) {
    if (Test-Path $configDir) {
        Remove-Item -Path $configDir -Recurse -Force
        Write-Host "[ok] Purged config directory: $configDir" -ForegroundColor Green
    }
} elseif (Test-Path $configFile) {
    Write-Host "[info] Preserved custom commands: $configFile (re-run with -Purge to remove)." -ForegroundColor Cyan
}

Write-Host "[ok] Uninstall complete. Restart your terminal to clear active shell functions." -ForegroundColor Green
