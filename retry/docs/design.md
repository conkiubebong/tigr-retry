# Design, tests and performance

## Design

- **No clock and no sleep inside.** Go and Rust libraries sleep (`time.Sleep`, `tokio::time::sleep`) or read `time.Now()`. Here the policy only answers "wait this long" or "stop"; the caller owns the clock and the sleeping, so a year of failures can be simulated in milliseconds.
- **Integer core, float parity layer.** The `retry` import is integer-only. [`retry.compat`](compat.md) reproduces the float arithmetic of the originals.
- **Stale results are ignored** (gobreaker generations), see [circuit breaker](circuit-breaker.md).
- **Budget on top of backoff**, see [retry budget](retry-budget.md).
- **Added over the originals:** the combined `Retrier` (attempts, elapsed budget, absolute deadline, server hint) and a ratio-based trip rule for the breaker (in gobreaker it is a closure; here two integers).

## Running the tests

With `daomai` on PATH, from the repository root:

```sh
powershell -NoProfile -File tests/run_tests.ps1
```

## Equivalence tests

Goldens come from the original code over long pseudo-random schedules; each stores a rolling hash of every decision. `tests/gen/regen.ps1` rebuilds them; the sources are in `tests/gen/go` and `tests/gen/tower`. The Go libraries are patched copies with only the clock or the random source made injectable (see the "Patched by tigr_retry" lines).

| Reference | Cases | Steps compared |
|---|---|---|
| sony/gobreaker v1.0.0: state, counts and every transition, stale tokens, two trip rules | 6 | 130,000 |
| cenkalti/backoff v4.3.0 `ExponentialBackOff` with injected clock and random | 5 | 100,000 |
| jpillora/backoff v1.1.0 `Backoff` (`Duration`, `ForAttempt`, `Reset`, jitter) | 8 | 37,000 |
| tower 0.5.3 `ExponentialBackoff` (tokio paused clock) | 6 | 105,000 |
| tower 0.5.3 `TpsBudget` | 8 | 145,000 |

The jitter modes of `Backoff`, `Retrier`, `Deadline` and `run` come from the AWS article and from cenkalti's stop rule. They are tested by properties and hand-computed cases (`tests/test_units.tg`, 10,030 checks; `tests/test_run.tg`), not against a library.

## Performance

`tests/bench.tg`, built with `--release`, Windows x64, DaoMai 0.2.4. Figures depend on the machine and compiler version.

| Operation | Per second |
|---|---|
| `CircuitBreaker.allow` + `done` | 26.6 million |
| `TpsBudget.deposit` / `withdraw` | 52 million |
| `Backoff.next` (full jitter) | 3.4 million |

## Origin

- sony/gobreaker v1.0.0, <https://github.com/sony/gobreaker>, MIT, Copyright 2015 Sony Corporation.
- cenkalti/backoff v4.3.0, <https://github.com/cenkalti/backoff>, MIT, Copyright (c) 2014 Cenk Alti.
- jpillora/backoff v1.1.0, <https://github.com/jpillora/backoff>, MIT, Copyright (c) 2017 Jaime Pillora.
- tower 0.5.3 (`retry::backoff`, `retry::budget`), <https://github.com/tower-rs/tower>, MIT, Copyright (c) 2019 Tower Contributors.

The upstream licence texts are in [LICENSE-UPSTREAM](../LICENSE-UPSTREAM); keep it in every release.
