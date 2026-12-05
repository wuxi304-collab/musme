# Build the NetEase helper into this plugin's bin directory.
# Run from the repository root: powershell -File plugins/musicdl-netease/build.ps1
$ErrorActionPreference = "Stop"
$root = Resolve-Path (Join-Path $PSScriptRoot "../..")
$module = Join-Path $root "cmd/musicdl-netease"
$bin = Join-Path $PSScriptRoot "bin"
New-Item -ItemType Directory -Force -Path $bin | Out-Null

Push-Location $module
try {
    $targets = @(
        @{ GOOS = "windows"; GOARCH = "amd64"; Ext = ".exe" },
        @{ GOOS = "darwin"; GOARCH = "amd64"; Ext = "" },
        @{ GOOS = "darwin"; GOARCH = "arm64"; Ext = "" },
        @{ GOOS = "linux"; GOARCH = "amd64"; Ext = "" },
        @{ GOOS = "linux"; GOARCH = "arm64"; Ext = "" }
    )
    foreach ($target in $targets) {
        $env:GOOS = $target.GOOS
        $env:GOARCH = $target.GOARCH
        $out = Join-Path $bin "musicdl-netease-$($target.GOOS)-$($target.GOARCH)$($target.Ext)"
        go build -trimpath -ldflags "-s -w" -o $out .
        if ($LASTEXITCODE -ne 0) { throw "go build failed for $($target.GOOS)/$($target.GOARCH)" }
    }
}
finally {
    Remove-Item Env:GOOS -ErrorAction SilentlyContinue
    Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
    Pop-Location
}
Write-Host "Built musicdl-netease helpers in $bin"
