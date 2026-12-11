# Runs every test of tigr-retry with the interpreter. Usage: powershell -File tests/run_tests.ps1 [-Daomai path]
param([string]$Daomai = 'daomai')
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root
$failed = 0
foreach ($t in 'test_units', 'test_run', 'test_golden_breaker', 'test_golden_backoff') {
    & $Daomai run --path . "tests/$t.tg"
    if ($LASTEXITCODE -ne 0) { Write-Host "FAILED: $t"; $failed++ }
}
if ($failed -gt 0) { exit 1 }
Write-Host 'tigr-retry: all tests passed'
