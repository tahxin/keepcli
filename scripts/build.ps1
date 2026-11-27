param(
  [string]$Version = ""
)

$ErrorActionPreference = "Stop"
if (-not $Version) {
  $tag = git describe --tags --always --dirty 2>$null
  if ($LASTEXITCODE -eq 0 -and $tag) { $Version = $tag } else { $Version = "dev" }
}

$dist = Join-Path $PSScriptRoot "..\dist"
New-Item -ItemType Directory -Force -Path $dist | Out-Null

$targets = @(
  @{ GOOS = "windows"; GOARCH = "amd64"; Ext = ".exe" },
  @{ GOOS = "linux"; GOARCH = "amd64"; Ext = "" },
  @{ GOOS = "darwin"; GOARCH = "amd64"; Ext = "" },
  @{ GOOS = "darwin"; GOARCH = "arm64"; Ext = "" }
)

foreach ($t in $targets) {
  $env:GOOS = $t.GOOS
  $env:GOARCH = $t.GOARCH
  $name = "keepcli-$Version-$($t.GOOS)-$($t.GOARCH)$($t.Ext)"
  $out = Join-Path $dist $name
  Write-Host "Building $out"
  go build -ldflags "-X github.com/tahxin/keepcli/internal/version.Value=$Version" -o $out ./cmd/keepcli
}

Remove-Item Env:GOOS -ErrorAction SilentlyContinue
Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
Write-Host "Done. Artifacts in dist/"
