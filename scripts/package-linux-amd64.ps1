$ErrorActionPreference = 'Stop'

$Root = Split-Path -Parent $PSScriptRoot
$PackageName = 'ikuaipasser-linux-amd64'
$OutputRoot = Join-Path $Root 'dist'
$PackageRoot = Join-Path $OutputRoot $PackageName
$Archive = Join-Path $OutputRoot "$PackageName.tar.gz"

Push-Location (Join-Path $Root 'frontend')
try {
  npm run build
} finally {
  Pop-Location
}

if (Test-Path -LiteralPath $PackageRoot) {
  Remove-Item -LiteralPath $PackageRoot -Recurse -Force
}
New-Item -ItemType Directory -Path $PackageRoot | Out-Null

$OldGOOS = $env:GOOS
$OldGOARCH = $env:GOARCH
$OldCGO = $env:CGO_ENABLED
try {
  $env:GOOS = 'linux'
  $env:GOARCH = 'amd64'
  $env:CGO_ENABLED = '0'
  go build -trimpath -ldflags '-s -w' -o (Join-Path $PackageRoot 'ikuaipasser') ./cmd/server
} finally {
  $env:GOOS = $OldGOOS
  $env:GOARCH = $OldGOARCH
  $env:CGO_ENABLED = $OldCGO
}

New-Item -ItemType Directory -Path (Join-Path $PackageRoot 'frontend') | Out-Null
Copy-Item -LiteralPath (Join-Path $Root 'frontend/dist') -Destination (Join-Path $PackageRoot 'frontend') -Recurse
Copy-Item -LiteralPath (Join-Path $Root 'deploy/install.sh') -Destination $PackageRoot
Copy-Item -LiteralPath (Join-Path $Root 'deploy/ikuaipasser.service') -Destination $PackageRoot
Copy-Item -LiteralPath (Join-Path $Root 'deploy/README.txt') -Destination $PackageRoot

if (Test-Path -LiteralPath $Archive) {
  Remove-Item -LiteralPath $Archive -Force
}
tar -czf $Archive -C $OutputRoot $PackageName

$Hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $Archive).Hash.ToLowerInvariant()
Write-Host "Package: $Archive"
Write-Host "SHA256:  $Hash"
