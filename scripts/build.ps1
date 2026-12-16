# PowerShell build script for Lightup Go SDK
param(
    [string]$Version = "dev"
)

$ErrorActionPreference = "Stop"

$Platforms = @(
    "linux/amd64",
    "linux/arm64",
    "darwin/amd64",
    "darwin/arm64",
    "windows/amd64",
    "windows/arm64"
)

# Create bin directory
if (!(Test-Path "bin")) {
    New-Item -ItemType Directory -Path "bin" | Out-Null
}

foreach ($Platform in $Platforms) {
    $GOOS, $GOARCH = $Platform -split "/"

    $Output = "bin/lightup-$GOOS-$GOARCH"
    if ($GOOS -eq "windows") {
        $Output += ".exe"
    }

    Write-Host "Building for $GOOS/$GOARCH..." -ForegroundColor Green

    if (Test-Path "examples/basic_usage") {
        $env:GOOS = $GOOS
        $env:GOARCH = $GOARCH

        go build -ldflags="-s -w" -o $Output ./examples/basic_usage
    } else {
        Write-Host "Warning: examples/basic_usage not found, skipping..." -ForegroundColor Yellow
        continue
    }

    if ($LASTEXITCODE -ne 0) {
        Write-Error "Build failed for $GOOS/$GOARCH"
        exit 1
    }
}

Write-Host "Build complete. Binaries in bin/" -ForegroundColor Cyan
