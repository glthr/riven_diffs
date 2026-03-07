# run.ps1 – Windows-native entry point for Riven Diffs Explorer
#
# Usage:  .\scripts\run.ps1 [command]
#
# Commands:
#   check-deps      Check required tools and install them if missing
#   diffs           Run the full diff pipeline (prompts for ISO path)
#   navigator       Build and start the image navigator (opens browser)
#   stop-navigator  Stop a running navigator process
#   clean           Remove build artifacts and output
#   help            Show this message (default)
#
# Requires PowerShell 5.1+ (built into Windows 10 / 11).

param(
    [string]$Command = "help"
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$REQUIRED_GO = [Version]"1.24.5"

# ── helpers ───────────────────────────────────────────────────────────────────

function Write-Ok([string]$msg)      { Write-Host "  [ok] $msg" -ForegroundColor Green }
function Write-Missing([string]$msg) { Write-Host "  [!!] $msg" -ForegroundColor Yellow }
function Write-Step([string]$msg)    { Write-Host "`n==> $msg" }

function Refresh-Path {
    $env:PATH = [System.Environment]::GetEnvironmentVariable("PATH", "Machine") + ";" +
                [System.Environment]::GetEnvironmentVariable("PATH", "User")
}

# ── Go ───────────────────────────────────────────────────────────────────────

function Test-GoVersion {
    $go = Get-Command go -ErrorAction SilentlyContinue
    if (-not $go) { return $false }
    if ((go version) -match 'go([0-9]+\.[0-9]+(?:\.[0-9]+)?)') {
        try { return [Version]$Matches[1] -ge $REQUIRED_GO } catch { return $false }
    }
    return $false
}

function Install-Go {
    Write-Missing "Go >= $REQUIRED_GO not found. Attempting automatic installation..."

    $installed = $false

    # winget (Windows 10 1709+ / Windows 11)
    if (Get-Command winget -ErrorAction SilentlyContinue) {
        Write-Host "    Using winget..."
        winget install GoLang.Go --silent `
            --accept-source-agreements --accept-package-agreements
        $installed = $true
    }
    # Chocolatey
    elseif (Get-Command choco -ErrorAction SilentlyContinue) {
        Write-Host "    Using Chocolatey..."
        choco install golang -y
        $installed = $true
    }

    if ($installed) {
        Refresh-Path
        if (Test-GoVersion) { return }
        # Go was installed but current session PATH not updated yet
        Write-Host ""
        Write-Host "  Go was installed but is not yet visible in this session."
        Write-Host "  Please open a new terminal and re-run: .\scripts\run.ps1 $Command"
        exit 1
    }

    Write-Host ""
    Write-Host "  Automatic installation failed."
    Write-Host "  Please install Go >= $REQUIRED_GO from: https://go.dev/dl/"
    Write-Host "  Then open a new terminal and re-run: .\scripts\run.ps1 $Command"
    exit 1
}

function Invoke-CheckDeps {
    Write-Step "Checking dependencies"

    if (Test-GoVersion) {
        if ((go version) -match 'go([0-9]+\.[0-9]+(?:\.[0-9]+)?)') {
            Write-Ok "Go $($Matches[1])"
        }
    } else {
        Install-Go
        if ((go version) -match 'go([0-9]+\.[0-9]+(?:\.[0-9]+)?)') {
            Write-Ok "Go $($Matches[1]) (just installed)"
        }
    }

    Write-Host ""
    Write-Host "  All dependencies satisfied."
}

# ── commands ──────────────────────────────────────────────────────────────────

function Invoke-Help {
    Write-Host @"

Riven Diffs Explorer - Windows launcher

Usage:  .\scripts\run.ps1 <command>

Commands:
  check-deps      Check required tools and install them if missing
  diffs           Run the full diff pipeline (prompts for ISO path)
  navigator       Build and start the image navigator (opens browser)
  stop-navigator  Stop a running navigator process
  clean           Remove build artifacts and output
  help            Show this message

"@
}

function Invoke-Diffs {
    Invoke-CheckDeps
    New-Item -ItemType Directory -Force -Path bin | Out-Null
    go build -o bin/extractall.exe ./cmd/extractall
    go build -o bin/diffextractor.exe ./cmd/diffextractor
    & .\bin\extractall.exe --full
}

function Invoke-Navigator {
    Invoke-CheckDeps

    if (-not (Test-Path "output")) {
        Write-Error "output/ is missing. Run '.\scripts\run.ps1 diffs' first."
        exit 1
    }
    if (-not (Get-ChildItem -Path "output/html" -Filter "*.html" -Recurse -ErrorAction SilentlyContinue | Select-Object -First 1)) {
        Write-Error "output/html has no HTML files. Run '.\scripts\run.ps1 diffs' first."
        exit 1
    }
    if (-not (Get-ChildItem -Path "output/images" -Filter "*.png" -Recurse -ErrorAction SilentlyContinue | Select-Object -First 1)) {
        Write-Error "output/images has no PNG files. Run '.\scripts\run.ps1 diffs' first."
        exit 1
    }

    Write-Host "Building navigator..."
    New-Item -ItemType Directory -Force -Path bin | Out-Null
    go build -o bin/navigator.exe ./cmd/navigator

    Write-Host "Starting navigator at http://localhost:8080 ..."
    Write-Host "Press Ctrl+C to stop."
    Start-Process "http://localhost:8080"
    try {
        & .\bin\navigator.exe
    } finally {
        Get-Process -Name "navigator" -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
    }
}

function Invoke-StopNavigator {
    $procs = Get-Process -Name "navigator" -ErrorAction SilentlyContinue
    if ($procs) {
        $procs | Stop-Process -Force
        Write-Host "Navigator stopped."
    } else {
        Write-Host "No running navigator found."
    }
}

function Invoke-Clean {
    $targets = @("bin/navigator.exe", "output", "logs")
    foreach ($t in $targets) {
        if (Test-Path $t) { Remove-Item -Recurse -Force $t }
    }
    Get-ChildItem -Recurse -Include "*.NAME","*.CARD","*.bin" | Remove-Item -Force
    Write-Host "Cleaned."
}

# ── dispatch ──────────────────────────────────────────────────────────────────

switch ($Command.ToLower()) {
    "help"           { Invoke-Help }
    "check-deps"     { Invoke-CheckDeps }
    "diffs"          { Invoke-Diffs }
    "navigator"      { Invoke-Navigator }
    "stop-navigator" { Invoke-StopNavigator }
    "clean"          { Invoke-Clean }
    default {
        Write-Host "Unknown command: $Command"
        Invoke-Help
        exit 1
    }
}
