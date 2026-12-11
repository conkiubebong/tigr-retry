# Module map

## Capabilities

Distribution `tigr-retry` exposes `import retry`.

| Capability | Public API | Verified targets |
| --- | --- | --- |
| Backoff with jitter | `Backoff`, `Rng`, `JITTER_*` | windows-x64 |
| Retry policy, deadlines | `Retrier`, `Deadline`, `STOP`, `run` | windows-x64 |
| Circuit breaker | `CircuitBreaker`, `CLOSED`, `HALF_OPEN`, `OPEN`, `ERR_*`, `TRIP_*` | windows-x64, linux-x64 |
| Retry budget | `TpsBudget` | windows-x64 |
| Float parity ports | `retry.compat` | windows-x64 |
| Clocks | `ManualClock`, `retry.system.SystemClock` | windows-x64 |

## Source ownership

- `retry/_rng.tg`, `_backoff.tg`, `_retrier.tg`, `_breaker.tg`, `_budget.tg`, `_clock.tg`: integer core.
- `retry/compat.tg`: float ports. `retry/system.tg`: real clock. `retry/__init__.tg`: exports.
- `tests/`: unit, differential and benchmark programs; `tests/gen/`: golden generators (Go, Rust).

## Dependencies

- None besides the built-in `time` module (`retry/system.tg` only).