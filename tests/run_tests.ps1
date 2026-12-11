# Runs every test of this module from a clean checkout. Needs only daomai.
# Usage: powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1 [-Daomai path\to\daomai.exe]
param([string]$Daomai = 'daomai')
$root = Split-Path $PSScriptRoot -Parent
Set-Location $root
$failed = 0
foreach ($t in 'test_sha2', 'test_sha3', 'test_legacy') {
    & $Daomai run --path . --path tests "tests/$t.tg"
    if ($LASTEXITCODE -ne 0) { $failed++ }
}
if ($failed -gt 0) { Write-Host "FAILED: $failed test file(s)"; exit 1 }
Write-Host 'ALL TEST FILES PASSED'

