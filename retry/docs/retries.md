# Backoff and retries

## Delays: `Backoff`

`Backoff(min_ns, max_ns, jitter=JITTER_FULL, mult_num=2, mult_den=1)`. The delay without jitter for attempt `n` (0 first) is `min_ns * (mult_num / mult_den)^n`, capped at `max_ns`. It raises `ValueError` unless `1 <= min_ns <= max_ns` and the multiplier is greater than 1.

The jitter modes follow the AWS Architecture Blog article "Exponential Backoff And Jitter":

| Constant | Delay |
|---|---|
| `JITTER_NONE` | the plain value |
| `JITTER_FULL` | random in `[0, base]` |
| `JITTER_EQUAL` | `base / 2` plus a random part up to `base / 2` |
| `JITTER_DECORRELATED` | random from `min_ns` to 3 times the previous delay, capped at `max_ns`; the multiplier is not used |

- `next(rng)` returns the next delay and advances the attempt counter.
- `base_for(attempt)` returns the delay without jitter.
- `reset()` starts again from the first attempt.

`Rng(seed)` is a small xorshift32 generator for jitter. It is not for secrets. `below(n)` returns an integer in `[0, n)`, or 0 when `n <= 1`. A seed of 0 is replaced by the default seed.

```tigr
from retry import Backoff, Rng, JITTER_NONE

def main() -> None:
    rng = Rng(1)
    backoff = Backoff(1000000000, 5000000000, JITTER_NONE)
    for i in range(4):
        print(backoff.next(rng))        # 1 s, 2 s, 4 s, 5 s
    backoff.reset()
    print(backoff.next(rng))            # 1 s

main()
```

## Stop rules: `Retrier`

`Retrier(backoff, max_attempts=0, max_elapsed_ns=0, deadline=Deadline(-1), start_ns=0)` decides after each failed try whether to try again.

Call `start(now_ns)` before the first try; it also resets the backoff. After each failure call `next_delay(now_ns, rng, hint_ns=0)`. It returns the wait in nanoseconds, or `STOP` (-1) when:

- `max_attempts` tries were made (0 means no limit);
- the wait would take the total time since `start` past `max_elapsed_ns` (0 means no limit; this is the rule of cenkalti/backoff);
- the wait would pass the absolute `deadline`.

A server hint such as `Retry-After`, passed as `hint_ns`, raises the wait when it is longer than the backoff delay. It can exceed `max_ns`; the elapsed and deadline rules still apply.

## Deadlines: `Deadline`

`Deadline(at_ns)` is an absolute time on your clock; a negative value means none. `Deadline.after(now_ns, timeout_ns)` builds one. `expired(now_ns)` tests it, `remaining_ns(now_ns)` gives the time left (never negative, very large without a deadline), and `clamp(now_ns, d_ns)` shortens a wait so it does not pass the deadline.

```tigr
from retry import Backoff, Retrier, Deadline, Rng, STOP, JITTER_NONE

def main() -> None:
    now = 0
    retrier = Retrier(Backoff(1000000000, 8000000000, JITTER_NONE), 0, 0, Deadline.after(now, 10000000000))
    retrier.start(now)
    rng = Rng(1)
    while True:
        wait = retrier.next_delay(now, rng)     # call after a failed try
        if wait == STOP:
            break
        print("wait " + str(wait))              # 1 s, 2 s, 4 s
        now += wait
    print(retrier.deadline.remaining_ns(now))   # 3000000000

main()
```

## Loop helper: `run`

`run(op, retrier, clock, rng)` calls `op(attempt)` until it returns `True` or the retrier stops, and sleeps through `clock.sleep_ns` in between. It returns whether `op` succeeded. It calls `retrier.start` itself. It does not pass a server hint and does not consult a circuit breaker or a retry budget; write the loop yourself when you need those.

## Clocks

| Clock | Import | `sleep_ns` |
|---|---|---|
| `ManualClock(start_ns=0)` | `retry` | moves the fake time forward; `advance(d_ns)` does the same without the sign check |
| `SystemClock()` | `retry.system` | sleeps for real; `now_ns` is the monotonic clock |

A loop that uses the real clock, a [circuit breaker](circuit-breaker.md) and a retrier together:

```tigr
from retry import Backoff, Retrier, Deadline, Rng, CircuitBreaker, ERR_OPEN, ERR_TOO_MANY, STOP, JITTER_FULL
from retry.system import SystemClock

def main() -> None:
    clock = SystemClock()
    rng = Rng(12345)
    breaker = CircuitBreaker(clock.now_ns(), 1, 0, 30000000000)     # open for 30 s after 6 failures in a row
    deadline = Deadline.after(clock.now_ns(), 20000000000)
    retrier = Retrier(Backoff(1000000, 10000000, JITTER_FULL), 5, 0, deadline)
    retrier.start(clock.now_ns())
    attempt = 0
    while True:
        token = breaker.allow(clock.now_ns())
        if token == ERR_OPEN or token == ERR_TOO_MANY:
            print("breaker refused")
            break
        ok = attempt == 2                                          # ... do the request here ...
        breaker.done(token, ok, clock.now_ns())
        if ok:
            print("succeeded on attempt " + str(attempt))
            break
        wait = retrier.next_delay(clock.now_ns(), rng)
        if wait == STOP:
            print("gave up")
            break
        clock.sleep_ns(wait)
        attempt += 1

main()
```
