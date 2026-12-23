#Requires -Version 5.1
<#
.SYNOPSIS
    One-line installer & updater for gkit on Windows.
.EXAMPLE
    irm https://raw.githubusercontent.com/haoyinag/gkit/master/scripts/install.ps1 | iex
#>
param(
    [string]$Version = "latest",
    [string]$InstallDir = "$env:LOCALAPPDATA\gkit\bin",
    [switch]$WithG = $true,
    [switch]$NoCamel = $false,
    [switch]$MenuTab = $false,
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

function Resolve-LatestTag {
    param([string]$RepoName)
    # Prefer HTTP redirect to avoid unauthenticated GitHub API rate limits.
    try {
        $req = [System.Net.HttpWebRequest]::Create("https://github.com/$RepoName/releases/latest")
        $req.AllowAutoRedirect = $false
        $req.UserAgent = "gkit-installer"
        $resp = $req.GetResponse()
        try {
            $loc = $resp.Headers["Location"]
            if ($loc -and $loc -match "/tag/([^/\s]+)$") {
                return $Matches[1]
            }
        } finally {
            $resp.Close()
        }
    } catch {
        # Fallback to GitHub API below.
    }
    $release = Invoke-RestMethod -Uri "https://api.github.com/repos/$RepoName/releases/latest" -Headers @{ "User-Agent" = "gkit-installer" }
    return $release.tag_name
}

$arch = Get-Arch
$gkitBin = Join-Path $InstallDir "gkit.exe"
$prevVer = ""
if (Test-Path $gkitBin) {
    try {
        $out = & $gkitBin version 2>$null
        if ($out -match "gkit\s+(\S+)") { $prevVer = $Matches[1] }
    } catch {}
}

if ($Version -eq "latest") {
    $tag = Resolve-LatestTag -RepoName $Repo
} else {
    $tag = $Version
}

if (-not $tag) {
    throw "Could not resolve a release tag for $Repo. Ensure a GitHub Release exists or install from source with: go install github.com/$Repo/cmd/gkit@latest"
}
if (-not $tag.StartsWith("v")) { $tag = "v$tag" }

$verNoV = $tag.TrimStart("v")
$assetName = "gkit_${verNoV}_windows_${arch}.zip"
$baseUrl = "https://github.com/$Repo/releases/download/$tag"
$downloadUrl = "$baseUrl/$assetName"
$checksumUrl = "$baseUrl/checksums.txt"

$tmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("gkit-install-" + [System.Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Force -Path $tmpDir | Out-Null

try {
    $checksumPath = Join-Path $tmpDir "checksums.txt"
    $zipPath = Join-Path $tmpDir $assetName
    Write-Host "[step] Downloading checksums.txt and $assetName ($tag)..." -ForegroundColor Cyan
    Invoke-WebRequest -Uri $checksumUrl -OutFile $checksumPath -UseBasicParsing
    Invoke-WebRequest -Uri $downloadUrl -OutFile $zipPath -UseBasicParsing

    $expectedHash = ""
    foreach ($line in Get-Content $checksumPath) {
        if ($line -match "^\s*([a-fA-F0-9]{64})\s+\*?(.+?)\s*$") {
            if ($Matches[2] -eq $assetName) {
                $expectedHash = $Matches[1].ToLowerInvariant()
                break
            }
        }
    }
    if (-not $expectedHash) {
        throw "Checksum entry for $assetName not found in checksums.txt."
    }
    $actualHash = (Get-FileHash -Path $zipPath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actualHash -ne $expectedHash) {
        throw "SHA256 mismatch for $assetName (expected $expectedHash, got $actualHash)."
    }
    Write-Host "[ok] SHA256 checksum verified." -ForegroundColor Green

    Write-Host "[step] Extracting to $InstallDir..." -ForegroundColor Cyan
    New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
    Expand-Archive -Path $zipPath -DestinationPath $tmpDir -Force

    $exeSrc = Get-ChildItem -Path $tmpDir -Filter "gkit.exe" -Recurse | Select-Object -First 1
    if (-not $exeSrc) {
        throw "gkit.exe not found inside $assetName"
    }

    # Atomic replace with rollback (safe even if another process holds gkit.exe).
    $stagedExe = Join-Path $InstallDir "gkit.exe.new"
    $oldExe = Join-Path $InstallDir "gkit.exe.old"
    Copy-Item -Path $exeSrc.FullName -Destination $stagedExe -Force
    if (Test-Path $oldExe) { Remove-Item -Path $oldExe -Force -ErrorAction SilentlyContinue }
    if (Test-Path $gkitBin) {
        Move-Item -Path $gkitBin -Destination $oldExe -Force
    }
    try {
        Move-Item -Path $stagedExe -Destination $gkitBin -Force
    } catch {
        if (Test-Path $oldExe) { Move-Item -Path $oldExe -Destination $gkitBin -Force -ErrorAction SilentlyContinue }
        throw
    }
    if (Test-Path $oldExe) { Remove-Item -Path $oldExe -Force -ErrorAction SilentlyContinue }
} finally {
    Remove-Item -Path $tmpDir -Recurse -Force -ErrorAction SilentlyContinue
}

# Add InstallDir to User PATH idempotently (case- and trailing-slash-insensitive).
$normTarget = $InstallDir.TrimEnd("\").ToLowerInvariant()
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
$pathParts = @()
if ($userPath) { $pathParts = $userPath -split ";" | Where-Object { $_ -ne "" } }
$alreadyInUserPath = $false
foreach ($part in $pathParts) {
    if ($part.TrimEnd("\").ToLowerInvariant() -eq $normTarget) {
        $alreadyInUserPath = $true
        break
    }
}
if (-not $alreadyInUserPath) {
    $newUserPath = ($pathParts + $InstallDir) -join ";"
    [Environment]::SetEnvironmentVariable("Path", $newUserPath, "User")
    Write-Host "[ok] Added $InstallDir to User PATH." -ForegroundColor Green
}
$alreadyInSession = $false
foreach ($part in ($env:Path -split ";")) {
    if ($part.TrimEnd("\").ToLowerInvariant() -eq $normTarget) {
        $alreadyInSession = $true
        break
    }
}
if (-not $alreadyInSession) {
    $env:Path = "$InstallDir;$env:Path"
}

if ($prevVer) {
    Write-Host "[ok] Updated $gkitBin ($prevVer -> $tag)." -ForegroundColor Green
} else {
    Write-Host "[ok] Installed $gkitBin ($tag)." -ForegroundColor Green
}

if (-not $SkipSetup) {
    $targetShell = if ($PSVersionTable.PSVersion.Major -ge 7) { "pwsh" } else { "powershell" }
    $cachePath = Join-Path (Split-Path -Parent $PROFILE) "gkit-init.ps1"
    if ($prevVer -and (Test-Path $cachePath)) {
        & $gkitBin setup --refresh
    } else {
        $setupArgs = @("setup", "--shell", $targetShell)
        if ($WithG) { $setupArgs += "--with-g" }
        if ($NoCamel) { $setupArgs += "--no-camel" }
        if ($MenuTab) { $setupArgs += "--menu-tab" }
        & $gkitBin @setupArgs
    }
}

Write-Host "[info] Useful commands: gkit list | gkit doctor | gkit upgrade | gkit setup --remove" -ForegroundColor Cyan
if (-not $prevVer) {
    Write-Host "[info] Using Git Bash too? Run: gkit setup --shell bash --with-g" -ForegroundColor Cyan
    if ($WithG) {
        Write-Host "[info] Short alias 'g' is enabled by default. To disable it anytime, run: gkit setup" -ForegroundColor Cyan
    }
}
Write-Host "[ok] Done. Restart your terminal to activate." -ForegroundColor Green
