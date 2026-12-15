# Module map

## Capabilities

Distribution `tigr_retry` exposes `import retry`.

| Capability | Public API | Verified targets |
| --- | --- | --- |
| Backoff with jitter | `Backoff`, `Rng`, `JITTER_*` | windows-x64, linux-x64 |
| Retry policy, deadlines | `Retrier`, `Deadline`, `STOP`, `run` | windows-x64, linux-x64 |
| Circuit breaker | `CircuitBreaker`, `CLOSED`, `HALF_OPEN`, `OPEN`, `ERR_*`, `TRIP_*` | windows-x64, linux-x64 |
| Retry budget | `TpsBudget` | windows-x64, linux-x64 |
| Float parity ports | `retry.compat` | windows-x64, linux-x64 |
| Clocks | `ManualClock`, `retry.system.SystemClock` | windows-x64, linux-x64 |

Linux was checked with DaoMai 0.2.7 (cross-built, run in WSL).

## Source ownership

Paths are relative to the repository root.

- `retry/_rng.tg`, `_backoff.tg`, `_retrier.tg`, `_breaker.tg`, `_budget.tg`, `_clock.tg`: integer core.
- `retry/compat.tg`: float ports. `retry/system.tg`: real clock. `retry/__init__.tg`: exports.
- `retry/docs/`: user documentation, indexed in [docs/README.md](docs/README.md).
- `tests/`: unit, differential and benchmark programs; `tests/gen/`: golden generators (Go, Rust).

## Dependencies

- None besides the built-in `time` module (`retry/system.tg` only).
