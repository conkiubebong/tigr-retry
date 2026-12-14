# Circuit breaker

`CircuitBreaker` behaves like sony/gobreaker v1.0.0, with the clock passed in by you. It stops calls to a dependency that keeps failing and later lets a few probes through.

## Construction

`CircuitBreaker(now_ns, max_requests=1, interval_ns=0, timeout_ns=60000000000, trip_mode=TRIP_CONSECUTIVE, p1=5, p2=0)`

| Parameter | Meaning |
|---|---|
| `max_requests` | probes allowed while half-open (0 is treated as 1) |
| `interval_ns` | how often a closed breaker clears its counts (0 or less: never) |
| `timeout_ns` | time spent open before probing (0 or less: 60 s) |
| `trip_mode`, `p1`, `p2` | when a closed breaker opens, see below |

| `trip_mode` | Opens when |
|---|---|
| `TRIP_CONSECUTIVE` | consecutive failures are more than `p1` |
| `TRIP_RATIO` | requests are at least `p1` and the failure percentage is at least `p2` |

## Use

Call `allow(now_ns)` before each request. It returns a token (1 or more), `ERR_OPEN` while the breaker is open, or `ERR_TOO_MANY` when the half-open probes are used up. After the request, report it with `done(token, success, now_ns)`.

- Half-open: after `max_requests` consecutive successes the breaker closes; one failure opens it again.
- A `done` whose token is from before the last state change (or interval reset) is ignored, so a slow request that finishes late cannot corrupt the new state.

```tigr
from retry import CircuitBreaker, CLOSED, HALF_OPEN, OPEN, ERR_OPEN, TRIP_CONSECUTIVE

def main() -> None:
    breaker = CircuitBreaker(0, 1, 0, 30000000000, TRIP_CONSECUTIVE, 2)
    for i in range(3):
        token = breaker.allow(i)
        breaker.done(token, False, i)
    print(breaker.state(3) == OPEN)                 # True: 3 failures > 2
    print(breaker.allow(3) == ERR_OPEN)             # True
    later = 31000000000
    print(breaker.state(later) == HALF_OPEN)        # True
    probe = breaker.allow(later)
    breaker.done(probe, True, later)
    print(breaker.state(later) == CLOSED)           # True
    print(breaker.drain_transitions())              # [2, 7, 3]

main()
```

## Inspection

- `state(now_ns)`: `CLOSED` (0), `HALF_OPEN` (1) or `OPEN` (2). Time-based changes happen when you call `state`, `allow` or `done`.
- `counts()`: `[requests, total_successes, total_failures, consecutive_successes, consecutive_failures]`.
- `drain_transitions()`: the state changes since the last call, each coded `from * 3 + to`. They accumulate until you drain them, so call it from time to time in a long-running program.

See also: [retry budget](retry-budget.md), [backoff and retries](retries.md).
