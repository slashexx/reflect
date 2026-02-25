# Reflect — Windows installer (PowerShell)
# Usage: irm https://raw.githubusercontent.com/slashexx/reflect/main/install.ps1 | iex

$ErrorActionPreference = "Stop"

$Repo = "slashexx/reflect"
$BinaryName = "reflect"

Write-Host "==> Reflect Installer" -ForegroundColor Cyan
Write-Host ""

# Detect architecture
$arch = if ([System.Environment]::Is64BitOperatingSystem) {
    if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { "arm64" } else { "amd64" }
} else { "386" }

Write-Host "==> Detected: windows/$arch" -ForegroundColor Blue

# Get latest release
try {
    $release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -UseBasicParsing
    $version = $release.tag_name
    Write-Host "==> Latest version: $version" -ForegroundColor Blue
} catch {
    Write-Host "WARN: Could not fetch latest release. Falling back to 'go install'." -ForegroundColor Yellow
    Write-Host "==> Running: go install github.com/$Repo/cmd/reflect@latest" -ForegroundColor Blue
    go install "github.com/$Repo/cmd/reflect@latest"
    Write-Host "==> Installed via 'go install'." -ForegroundColor Green
    Write-Host "    Make sure $(go env GOPATH)\bin is in your PATH." -ForegroundColor Yellow
    exit 0
}

$verStripped = $version.TrimStart("v")
$filename = "${BinaryName}_${verStripped}_windows_${arch}.zip"
$url = "https://github.com/$Repo/releases/download/$version/$filename"

# Download
$tmpDir = Join-Path $env:TEMP "reflect-install"
New-Item -ItemType Directory -Path $tmpDir -Force | Out-Null
$zipPath = Join-Path $tmpDir $filename

Write-Host "==> Downloading $filename..." -ForegroundColor Blue
try {
    Invoke-WebRequest -Uri $url -OutFile $zipPath -UseBasicParsing
} catch {
    Write-Host "ERROR: Download failed from $url" -ForegroundColor Red
    Write-Host "       Check that release $version has a Windows asset." -ForegroundColor Red
    Remove-Item -Recurse -Force $tmpDir
    exit 1
}

# Extract
Write-Host "==> Extracting..." -ForegroundColor Blue
$extractDir = Join-Path $tmpDir "extract"
Expand-Archive -Path $zipPath -DestinationPath $extractDir -Force

# Find binary
$binary = Get-ChildItem -Path $extractDir -Recurse -Filter "${BinaryName}.exe" | Select-Object -First 1

if (-not $binary) {
    Write-Host "ERROR: Binary not found in archive." -ForegroundColor Red
    Remove-Item -Recurse -Force $tmpDir
    exit 1
}

# Install to user-local directory
$installDir = Join-Path $env:LOCALAPPDATA "Reflect"
New-Item -ItemType Directory -Path $installDir -Force | Out-Null
Copy-Item -Path $binary.FullName -Destination (Join-Path $installDir "${BinaryName}.exe") -Force

# Clean up temp
Remove-Item -Recurse -Force $tmpDir

# Add to PATH if not already present
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath -notlike "*$installDir*") {
    Write-Host "==> Adding $installDir to user PATH..." -ForegroundColor Blue
    [Environment]::SetEnvironmentVariable("Path", "$userPath;$installDir", "User")
    $env:Path = "$env:Path;$installDir"
}

Write-Host ""
Write-Host "==> Reflect $version installed to $installDir\${BinaryName}.exe" -ForegroundColor Green
Write-Host ""
Write-Host "    Restart your terminal, then run:" -ForegroundColor White
Write-Host "      reflect version" -ForegroundColor White
Write-Host ""
