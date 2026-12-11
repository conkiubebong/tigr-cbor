# Builds and runs the CBOR differential harness: Tigr against Rust ciborium and Go fxamacker/cbor.
# Usage: powershell -NoProfile -ExecutionPolicy Bypass -File tests/diff/run_diff.ps1
# Overrides: DAOMAI, CARGO, RUSTUP_HOME, CARGO_HOME, MINGW_BIN. Needs `go` on PATH.
$ErrorActionPreference = 'Stop'
$here = Split-Path -Parent $MyInvocation.MyCommand.Path
$module = (Resolve-Path (Join-Path $here '..\..')).Path
$workspace = Split-Path -Parent $module
$binformat = if ($env:BINFORMAT_PATH) { $env:BINFORMAT_PATH } else { Join-Path $workspace 'tigr-binformat' }
$daomai = if ($env:DAOMAI) { $env:DAOMAI } else { 'e:\github\Tigr\work\release\v0.2.4\payload\daomai.exe' }
if (-not $env:RUSTUP_HOME) { $env:RUSTUP_HOME = 'e:\github\Tigr\work\rust\rustup' }
if (-not $env:CARGO_HOME) { $env:CARGO_HOME = 'e:\github\Tigr\work\rust\cargo' }
$cargo = if ($env:CARGO) { $env:CARGO } else { Join-Path $env:CARGO_HOME 'bin\cargo.exe' }
$mingw = if ($env:MINGW_BIN) { $env:MINGW_BIN } else { 'E:\github\stream_version_2_AI\.toolchain\mingw\bin' }
if (Test-Path $mingw) { $env:PATH = "$mingw;$env:PATH" }
$work = Join-Path $here 'work'
New-Item -ItemType Directory -Force $work | Out-Null
Get-ChildItem $work -File | Remove-Item -Force

function Invoke-Step([string]$Name, [scriptblock]$Block) {
    Write-Host "== $Name"
    & $Block
    if ($LASTEXITCODE -ne 0) { Write-Host "step '$Name' failed ($LASTEXITCODE)"; $script:failed = $true }
}
$script:failed = $false
$paths = @('--path', $module, '--path', $binformat)

Invoke-Step 'appendix A' { & $daomai run @paths (Join-Path $module 'tests\test_appendix_a.tg') }
Invoke-Step 'generate' { Push-Location $here; try { & $daomai run @paths gen.tg work } finally { Pop-Location } }
Invoke-Step 'cargo build' { Push-Location (Join-Path $here 'rust'); try { & $cargo build --release --quiet } finally { Pop-Location } }
Invoke-Step 'rust' { & (Join-Path $here 'rust\target\release\diff_rs.exe') $work }
Invoke-Step 'go build' { Push-Location (Join-Path $here 'go'); try { go build -o diffgo.exe . } finally { Pop-Location } }
Invoke-Step 'go' { & (Join-Path $here 'go\diffgo.exe') $work }
Invoke-Step 'check' { Push-Location $here; try { & $daomai run @paths check.tg work } finally { Pop-Location } }
if ($script:failed) { Write-Host 'DIFF FAILED'; exit 1 }
Write-Host 'DIFF OK'
