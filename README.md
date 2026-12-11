# tigr-retry

Retry with exponential backoff and jitter, deadlines, a retry budget and a circuit breaker for
network programs. Everything is a state machine over integer nanoseconds that the caller supplies;
nothing sleeps or reads a clock by itself, so behavior is deterministic and testable.

## Install

```sh
daomai install tigr-retry
```

## Example

```python
from retry import Backoff, Retrier, Deadline, Rng, CircuitBreaker, ERR_OPEN, JITTER_FULL
from retry.system import SystemClock

clock = SystemClock()
rng = Rng(12345)
breaker = CircuitBreaker(clock.now_ns(), 1, 0, 30000000000)       # open for 30 s after 6 failures in a row
retrier = Retrier(Backoff(100000000, 10000000000, JITTER_FULL), 5, 0, Deadline.after(clock.now_ns(), 20000000000))
retrier.start(clock.now_ns())
attempt = 0
while True:
    token = breaker.allow(clock.now_ns())
    if token == ERR_OPEN:
        break                                   # fail fast while the dependency is down
    ok = False                                  # ... do the request here ...
    breaker.done(token, ok, clock.now_ns())
    if ok:
        break
    wait = retrier.next_delay(clock.now_ns(), rng)
    if wait < 0:
        break                                   # attempts, elapsed budget or deadline used up
    clock.sleep_ns(wait)
```

## API

| Name | Purpose |
| --- | --- |
| `Backoff(min_ns, max_ns, jitter, mult_num=2, mult_den=1)` | `next(rng)`, `base_for(attempt)`, `reset()`. Jitter: `JITTER_NONE`, `JITTER_FULL`, `JITTER_EQUAL`, `JITTER_DECORRELATED` (AWS "Exponential Backoff And Jitter"). |
| `Retrier(backoff, max_attempts, max_elapsed_ns, deadline)` | `start(now)`, `next_delay(now, rng, hint_ns=0)` returns the wait or `STOP` (-1). A `Retry-After` hint raises the wait. |
| `Deadline(at_ns)` | `Deadline.after(now, timeout)`, `expired`, `remaining_ns`, `clamp(now, wait)`. |
| `run(op, retrier, clock, rng)` | Loop helper: `op(attempt) -> bool`; sleeps through `clock.sleep_ns`. |
| `CircuitBreaker(now, max_requests, interval_ns, timeout_ns, trip_mode, p1, p2)` | gobreaker semantics: `allow(now)` returns a token or `ERR_OPEN` / `ERR_TOO_MANY`; `done(token, success, now)`; `state`, `counts`, `drain_transitions`. `TRIP_CONSECUTIVE` (failures > p1) or `TRIP_RATIO` (requests >= p1 and failure percent >= p2). |
| `TpsBudget(now, ttl_ns, min_per_sec, deposit, withdraw)` | tower's retry budget: `deposit(now)` per request, `withdraw(now)` per retry. |
| `Rng(seed)` | xorshift32 for jitter (not for secrets): `below(n)`. |
| `retry.compat` | Float ports with exact parity: `CenkaltiBackoff`, `JpilloraBackoff`, `TowerBackoff`, `tps_amounts(percent)`, `FloatSource`. |
| `ManualClock`, `retry.system.SystemClock` | Fake clock (sleeping advances it) and the real monotonic clock. |

## Design

- **Sans clock, sans sleep.** Go and Rust libraries sleep (`time.Sleep`, `tokio::time::sleep`) or read
  `time.Now()`. Tigr has no threads or async, so the policy only answers "wait this long" or "stop"; the caller
  owns the clock and the sleeping. A year of failures is simulated in milliseconds.
- **Integer core, float parity layer.** `retry` is integer-only (it also compiles for linux-x64 in the cases
  listed under Targets). `retry.compat` reproduces the float arithmetic of the originals bit for bit, including
  the details that matter: tower multiplies by `2_u32.saturating_pow(n)` (so it plateaus at `min * 4294967295`),
  cenkalti's randomization caps the interval, not the randomized value, jpillora draws a random number only when
  jitter is on.
- **Stale results are ignored** (gobreaker generations), so a slow request that finishes after the breaker
  changed state cannot corrupt the new state.
- **Budget on top of backoff.** A `TpsBudget` bounds retries to a fraction of recent traffic, which backoff
  alone does not: put `budget.withdraw(now)` before every retry.
- Added over the originals: the combined `Retrier` (attempts + elapsed budget + absolute deadline + server
  hint) and a ratio-based trip rule for the breaker (in gobreaker it is a closure; here two integers).

## Equivalence tests

Goldens come from the original code over long pseudo-random schedules; each stores a rolling hash of every
decision (`tests/gen/regen.ps1` rebuilds them; sources in `tests/gen/go` and `tests/gen/tower`). The Go libraries
are patched copies with only the clock or the random source made injectable (`tests/gen/go/*`, see the
"Patched by tigr-retry" lines).

| Reference | Cases | Steps compared |
| --- | --- | --- |
| sony/gobreaker v1.0.0: state, counts and every transition, stale tokens, two trip rules | 6 | 130,000 |
| cenkalti/backoff v4.3.0 `ExponentialBackOff` with injected clock and random | 5 | 100,000 |
| jpillora/backoff v1.1.0 `Backoff` (`Duration`, `ForAttempt`, `Reset`, jitter) | 8 | 35,000 |
| tower 0.5.3 `ExponentialBackoff` (tokio paused clock) | 6 | 105,000 |
| tower 0.5.3 `TpsBudget` | 8 | 145,000 |

Backoff with jitter modes, `Retrier`, `Deadline` and `run` come from the AWS article and from cenkalti's
stop rule; they are tested by properties and hand-computed cases (10,030 checks), not against a library.

Run all tests: `powershell -NoProfile -File tests/run_tests.ps1` (needs `daomai` on PATH).

## Performance (DaoMai 0.2.4, `--release`, Windows x64, `tests/bench.tg`)

| Operation | Per second |
| --- | --- |
| `CircuitBreaker.allow` + `done` | 26.6 million |
| `TpsBudget.deposit` / `withdraw` | 52 million |
| `Backoff.next` (full jitter) | 3.4 million |

## Targets

Windows x64: all tests. Linux x64 (cross-built, run in WSL Debian): `test_golden_breaker`. The Linux back end of
DaoMai 0.2.4 does not yet compile floating point, tuples, closures or stores to module globals, so
`retry.compat`, `run` and the other test programs are Windows-only today.

## Origin

- sony/gobreaker v1.0.0, https://github.com/sony/gobreaker, MIT, Copyright 2015 Sony Corporation.
- cenkalti/backoff v4.3.0, https://github.com/cenkalti/backoff, MIT, Copyright (c) 2014 Cenk Alti.
- jpillora/backoff v1.1.0, https://github.com/jpillora/backoff, MIT, Copyright (c) 2017 Jaime Pillora.
- tower 0.5.3 (`retry::backoff`, `retry::budget`), https://github.com/tower-rs/tower, MIT, Copyright (c) 2019 Tower Contributors.

The upstream license texts are in `LICENSE-UPSTREAM`; keep it in every release.