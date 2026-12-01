# Builds the standalone MGUI player into dist/player with its assets.
$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
$out = Join-Path $root "dist\player"
$exe = Join-Path $out "mgui-player.exe"

Push-Location $root
try {
    if (Test-Path $out) {
        Remove-Item -Recurse -Force $out
    }
    New-Item -ItemType Directory -Path $out | Out-Null

    $env:CGO_ENABLED = "1"
    if (-not $env:CC) {
        $gcc = Get-Command gcc -ErrorAction SilentlyContinue
        if ($gcc) {
            $env:CC = $gcc.Source
        } elseif (Test-Path "C:\msys64\mingw64\bin\gcc.exe") {
            $env:CC = "C:/msys64/mingw64/bin/gcc.exe"
            $env:Path = "C:\msys64\mingw64\bin;" + $env:Path
        }
    }
    if (-not $env:CC) {
        throw "gcc not found. Install MinGW-w64 (MSYS2) and put gcc in PATH."
    }

    go build -trimpath -ldflags "-s -w" -o $exe ./cmd/player
    if (-not (Test-Path $exe)) {
        throw "player executable was not created"
    }

    $assets = Join-Path $out "assets"
    New-Item -ItemType Directory -Path $assets | Out-Null
    foreach ($sub in @("images", "fonts", "shaders")) {
        $src = Join-Path $root "engine\assets\$sub"
        if (Test-Path $src) {
            Copy-Item -Recurse -Force $src (Join-Path $assets $sub)
        }
    }
    foreach ($save in @("platformer.json", "level2.json", "demo.json")) {
        $src = Join-Path $root "engine\saves\$save"
        if (Test-Path $src) {
            Copy-Item -Force $src (Join-Path $out $save)
        }
    }

    @"
MGUI Player
===========

Run:
  mgui-player.exe
  mgui-player.exe -scene platformer.json
  mgui-player.exe -scene level2.json
  mgui-player.exe -scene demo.json

Controls:
  A/D or arrows  move
  Space/W/Up     jump
  R              restart
  Esc            pause
  Ctrl+Q         quit

The player looks for assets next to the executable (assets/) and falls back to
engine/assets when launched from the repository root. Use -assets <dir> to
point it elsewhere.
"@ | Set-Content -Encoding UTF8 (Join-Path $out "README.txt")

    Write-Host "Player build: $exe"
    Write-Host "Assets:       $(Join-Path $out 'assets')"
} finally {
    Pop-Location
}
