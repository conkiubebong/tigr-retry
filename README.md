# tigr_retry

Retry with exponential backoff and jitter, deadlines, a retry budget and a circuit breaker for network programs. The policies are state machines over integer nanoseconds that the caller supplies: they only answer "wait this long" or "stop", so behaviour is deterministic and testable. Tested on Windows x64 and Linux x64.

## Install

```sh
daomai install tigr_retry
```

## Quick start

```tigr
from retry import Backoff, Retrier, Rng, ManualClock, run, JITTER_FULL

def attempt_request(attempt: int) -> bool:
    print("attempt " + str(attempt))
    return attempt == 2                 # ... do the request here ...

def main() -> None:
    clock = ManualClock(0)              # fake clock; use retry.system.SystemClock to really wait
    retrier = Retrier(Backoff(100000000, 10000000000, JITTER_FULL), 5)    # 100 ms to 10 s, 5 attempts
    print(run(attempt_request, retrier, clock, Rng(12345)))

main()
```

## Imports

| Import | Gives | Page |
|---|---|---|
| `retry` | `Backoff`, `Retrier`, `Deadline`, `run`, `Rng`, `ManualClock` | [Backoff and retries](retry/docs/retries.md) |
| `retry` | `CircuitBreaker` | [Circuit breaker](retry/docs/circuit-breaker.md) |
| `retry` | `TpsBudget` | [Retry budget](retry/docs/retry-budget.md) |
| `retry.system` | `SystemClock`, the real monotonic clock | [Backoff and retries](retry/docs/retries.md#clocks) |
| `retry.compat` | float ports of cenkalti/backoff, jpillora/backoff and tower | [Ports with exact parity](retry/docs/compat.md) |

Full index: [retry/docs/README.md](retry/docs/README.md).

Licence: MIT or Apache-2.0. The licence texts of the ported libraries are in [retry/LICENSE-UPSTREAM](retry/LICENSE-UPSTREAM); keep that file in every release.
