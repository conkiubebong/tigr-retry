# Ports with exact parity: `retry.compat`

Use these when a program must produce the same delays as the Go or Rust library it replaces. For new code, the integer [`Backoff` and `Retrier`](retries.md) are enough. Values are nanoseconds; the arithmetic is floating point, as in the originals.

Random numbers come from you, floats in `[0, 1)`, drawn at the same points as in the originals. `JpilloraBackoff` and `TowerBackoff` take a `FloatSource`: subclass it and override `next_float` (the base class always returns 0.5). `CenkaltiBackoff` takes the float itself.

| Class | Original | Methods |
|---|---|---|
| `CenkaltiBackoff(now_ns, initial_ns=500000000, factor=0.5, mult=1.5, max_interval_ns=60000000000, max_elapsed_ns=900000000000)` | cenkalti/backoff v4.3.0 `ExponentialBackOff` | `next_backoff(now_ns, u)` returns the delay or -1 for stop; `reset(now_ns)` |
| `JpilloraBackoff(min_ns=100000000, max_ns=10000000000, factor=2.0, jitter=False)` | jpillora/backoff v1.1.0 `Backoff` | `duration(src)`, `for_attempt(attempt, src)`, `reset()` |
| `TowerBackoff(min_ns, max_ns, jitter)` | tower 0.5.3 `ExponentialBackoff` | `next_backoff(src)`, `base()`, `restart()` |

`tps_amounts(ratio)` converts tower's `retry_percent` for the [retry budget](retry-budget.md).

Details that are reproduced on purpose:

- tower multiplies by `2_u32.saturating_pow(n)`, so the delay stops growing at `min_ns * 4294967295`.
- cenkalti's randomization caps the interval, not the randomized value, so a delay can be above `max_interval_ns`.
- jpillora draws a random number only when jitter is on.

`TowerBackoff` raises `ValueError` if `min_ns > max_ns`, `max_ns` is 0, or `jitter` is outside 0 to 100.

```tigr
from retry.compat import CenkaltiBackoff, JpilloraBackoff, TowerBackoff, FloatSource

def main() -> None:
    src = FloatSource()
    cenkalti = CenkaltiBackoff(0)
    print(cenkalti.next_backoff(0, 0.5))            # about 500 ms
    jpillora = JpilloraBackoff()
    print(jpillora.duration(src))                   # 100000000
    print(jpillora.duration(src))                   # 200000000
    tower = TowerBackoff(50000000, 1000000000, 0.0)
    print(tower.next_backoff(src))                  # 50000000
    print(tower.next_backoff(src))                  # 100000000

main()
```

The upstream licence texts are in [LICENSE-UPSTREAM](../LICENSE-UPSTREAM).
