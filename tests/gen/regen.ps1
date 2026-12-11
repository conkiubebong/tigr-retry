# Regenerates tests/golden_retry.tg from the Go and Rust reference programs.
# Needs go, and cargo (set RUSTUP_HOME, CARGO_HOME and PATH for your toolchain first).
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
$sections = @{}
$cur = $null
$lines = @()
$lines += (& go -C "$PSScriptRoot/go" run .)
$lines += (& cargo run --quiet --manifest-path "$PSScriptRoot/tower/Cargo.toml")
foreach ($l in $lines) {
    if ($l -match '^[A-Z]+$') { $cur = $l; $sections[$cur] = @(); continue }
    $sections[$cur] += $l
}
$enc = New-Object Text.UTF8Encoding $false
$types = @{
    CENKALTI = 'tuple[int, float, float, int, int, int, int, int, int]'
    JPILLORA = 'tuple[int, int, float, int, int, int, int]'
    BACKOFF = 'tuple[int, int, float, int, int, int]'
    BUDGET = 'tuple[int, int, float, int, int, int, int]'
}
$names = @{ CENKALTI = 'CENKALTI'; JPILLORA = 'JPILLORA'; BACKOFF = 'TOWER_BACKOFF'; BUDGET = 'TOWER_BUDGET' }
$out = "# Golden vectors from cenkalti/backoff, jpillora/backoff and tower (see tests/gen). Do not edit.`n"
foreach ($k in 'CENKALTI', 'JPILLORA', 'BACKOFF', 'BUDGET') {
    $rows = $sections[$k] | ForEach-Object { $_.Replace('[', '(').Replace(']', ')') }
    $out += "$($names[$k]): list[$($types[$k])] = [`n" + ($rows -join "`n") + "`n]`n"
}
[IO.File]::WriteAllText("$root/tests/golden_backoff.tg", $out, $enc)
$out = "# Golden vectors from sony/gobreaker (see tests/gen/go). Do not edit.`n"
$out += "# [max_requests, interval_ns, timeout_ns, mode, p1, p2, steps, seed, maxgap_ns, success_pct, max_pending, hash, transitions]`n"
$out += "BREAKER: list[list[int]] = [`n" + ($sections['BREAKER'] -join "`n") + "`n]`n"
[IO.File]::WriteAllText("$root/tests/golden_breaker.tg", $out, $enc)