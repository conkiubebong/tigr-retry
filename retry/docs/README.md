# tigr_retry documentation

- [Backoff and retries](retries.md): delays, jitter, stop rules, deadlines, clocks.
- [Circuit breaker](circuit-breaker.md): failing fast while a dependency is down.
- [Retry budget](retry-budget.md): bounding retries to a fraction of traffic.
- [Ports with exact parity](compat.md): `retry.compat`, for matching cenkalti, jpillora or tower.
- [Design, tests and performance](design.md): for people who change the module.

All times are integer nanoseconds. You pass the current time in; the policy objects do not sleep or read a clock. The exceptions are `run`, which sleeps through the clock you give it, and `retry.system.SystemClock`, which is that real clock.

## Platforms

With DaoMai 0.2.7 the four test programs pass on Windows x64 and on Linux x64 (cross-built with `--target=linux` and run in WSL). Other targets have not been verified. DaoMai 0.2.4 could build only the circuit breaker test for Linux: its Linux back end did not yet compile floating point, tuples, closures or stores to module globals.

## Where the code is

The [module map](../MODULE_MAP.md) lists each capability and file.
