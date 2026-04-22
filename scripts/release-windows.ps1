param(
    [string]$Version = "0.1.0"
)

$ErrorActionPreference = "Stop"

$projectRoot = Split-Path -Parent $PSScriptRoot
$distDir = Join-Path $projectRoot "dist"
$packageDir = Join-Path $distDir "windows"

if (Test-Path $packageDir) {
    Remove-Item $packageDir -Recurse -Force
}

New-Item -ItemType Directory -Path $packageDir -Force | Out-Null

$exePath = Join-Path $packageDir "dupliscan.exe"
$zipPath = Join-Path $packageDir "dupliscan_${Version}_windows_amd64.zip"
$checksumPath = Join-Path $packageDir "dupliscan_${Version}_windows_amd64.sha256"

Write-Host "Building DupliScan $Version for Windows..."
Push-Location $projectRoot
try {
    $env:GOOS = "windows"
    $env:GOARCH = "amd64"
    go build -o $exePath .

    Write-Host "Creating zip package..."
    Compress-Archive -Path $exePath -DestinationPath $zipPath -Force

    Write-Host "Generating SHA256 checksum..."
    $hash = (Get-FileHash -Path $zipPath -Algorithm SHA256).Hash.ToUpper()
    Set-Content -Path $checksumPath -Value "$hash  $(Split-Path -Leaf $zipPath)"

    Write-Host "Done."
    Write-Host "Zip: $zipPath"
    Write-Host "SHA256: $hash"
}
finally {
    Remove-Item Env:GOOS -ErrorAction SilentlyContinue
    Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
    Pop-Location
}
