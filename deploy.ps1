param(
    [string]$Target = "F:\Programs\stitch",
    [switch]$Build
)

$ErrorActionPreference = "Stop"

$Root = Split-Path -Parent $MyInvocation.MyCommand.Path
$BuiltExe = Join-Path $Root "build\bin\stitch-gui.exe"

if ($Build -or -not (Test-Path $BuiltExe)) {
    $Wails = (Get-Command wails -ErrorAction SilentlyContinue).Source
    if (-not $Wails) {
        $Wails = Join-Path (go env GOPATH) "bin\wails.exe"
    }
    if (-not (Test-Path $Wails)) {
        throw "Wails CLI not found. Install with: go install github.com/wailsapp/wails/v2/cmd/wails@latest"
    }
    Write-Host "Building LfStitchGui with Wails..." -ForegroundColor Cyan
    Push-Location $Root
    try {
        & $Wails build -tags native_webview2loader
        if ($LASTEXITCODE -ne 0) {
            throw "wails build failed with exit code $LASTEXITCODE"
        }
    } finally {
        Pop-Location
    }
}

if (-not (Test-Path $Target)) {
    New-Item -ItemType Directory -Path $Target -Force | Out-Null
}

$TargetExe = Join-Path $Target "stitch-gui.exe"
Copy-Item $BuiltExe $TargetExe -Force
Write-Host "Deployed to $TargetExe" -ForegroundColor Green

if (-not (Test-Path (Join-Path $Target "stitch.exe"))) {
    Write-Warning "stitch.exe was not found in $Target"
}
