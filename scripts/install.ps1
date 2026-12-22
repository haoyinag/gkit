#Requires -Version 5.1
<#
.SYNOPSIS
    One-line installer for gkit on Windows.
.EXAMPLE
    irm https://raw.githubusercontent.com/haoyinag/gkit/master/scripts/install.ps1 | iex
#>
param(
    [string]$Version = "latest",
    [string]$InstallDir = "$env:LOCALAPPDATA\gkit\bin",
    [switch]$WithG = $true,
    [switch]$NoCamel = $false,
    [switch]$SkipSetup = $false
)

$ErrorActionPreference = "Stop"
$Repo = "haoyinag/gkit"

function Get-Arch {
    switch ($env:PROCESSOR_ARCHITECTURE) {
        "ARM64" { return "arm64" }
        default { return "amd64" }
    }
}

$arch = Get-Arch
if ($Version -eq "latest") {
    $release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -Headers @{ "User-Agent" = "gkit-installer" }
    $tag = $release.tag_name
} else {
    $tag = $Version
}

if (-not $tag) {
    throw "Could not resolve a release tag for $Repo. Ensure a GitHub Release exists or install from source with: go install github.com/$Repo/cmd/gkit@latest"
}

$verNoV = $tag.TrimStart("v")
$assetName = "gkit_${verNoV}_windows_${arch}.zip"
$downloadUrl = "https://github.com/$Repo/releases/download/$tag/$assetName"

$tmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("gkit-install-" + [System.Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Force -Path $tmpDir | Out-Null

try {
    $zipPath = Join-Path $tmpDir $assetName
    Write-Host "[step] Downloading $downloadUrl..." -ForegroundColor Cyan
    Invoke-WebRequest -Uri $downloadUrl -OutFile $zipPath -UseBasicParsing

    Write-Host "[step] Extracting to $InstallDir..." -ForegroundColor Cyan
    New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
    Expand-Archive -Path $zipPath -DestinationPath $tmpDir -Force

    $exeSrc = Get-ChildItem -Path $tmpDir -Filter "gkit.exe" -Recurse | Select-Object -First 1
    if (-not $exeSrc) {
        throw "gkit.exe not found inside $assetName"
    }
    Copy-Item -Path $exeSrc.FullName -Destination (Join-Path $InstallDir "gkit.exe") -Force
} finally {
    Remove-Item -Path $tmpDir -Recurse -Force -ErrorAction SilentlyContinue
}

# Add InstallDir to User PATH idempotently
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
$pathParts = @()
if ($userPath) { $pathParts = $userPath -split ";" | Where-Object { $_ -ne "" } }
if ($pathParts -notcontains $InstallDir) {
    $newUserPath = ($pathParts + $InstallDir) -join ";"
    [Environment]::SetEnvironmentVariable("Path", $newUserPath, "User")
    Write-Host "[ok] Added $InstallDir to User PATH." -ForegroundColor Green
}
if (($env:Path -split ";") -notcontains $InstallDir) {
    $env:Path = "$InstallDir;$env:Path"
}

$gkitBin = Join-Path $InstallDir "gkit.exe"
Write-Host "[ok] Installed $gkitBin ($tag)." -ForegroundColor Green

if (-not $SkipSetup) {
    $setupArgs = @("setup", "--shell", "powershell")
    if ($WithG) { $setupArgs += "--with-g" }
    if ($NoCamel) { $setupArgs += "--no-camel" }
    & $gkitBin @setupArgs
}

Write-Host "[ok] Done. Restart your terminal to use gkit, gk, g, and gXxxx." -ForegroundColor Green
