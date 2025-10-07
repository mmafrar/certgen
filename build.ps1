Param(
  [string]$AppName = "certgen",
  [string]$OutDir = "bin",
  [string]$Pkg = "."
)

$ErrorActionPreference = "Stop"
New-Item -ItemType Directory -Force -Path $OutDir | Out-Null
$Env:CGO_ENABLED = $null -ne $Env:CGO_ENABLED ? $Env:CGO_ENABLED : "0"

$targets = @(
  "windows/amd64",
  "linux/amd64",
  "darwin/arm64"
)

foreach ($t in $targets) {
  $parts = $t.Split("/")
  $goos = $parts[0]
  $goarch = $parts[1]
  $ext = $goos -eq "windows" ? ".exe" : ""
  $outfile = Join-Path $OutDir "$AppName-$goos-$goarch$ext"
  Write-Host "==> Building $outfile"
  $Env:GOOS = $goos; $Env:GOARCH = $goarch
  go build -trimpath -ldflags="-s -w" -o $outfile $Pkg
}

Write-Host "Done. See $OutDir"
