# Retry budget

Backoff spaces retries out but does not limit how many there are. `TpsBudget`, a port of tower 0.5.3's budget, bounds them to a fraction of recent traffic.

`TpsBudget(now_ns, ttl_ns, min_per_sec, deposit_amount, withdraw_amount)`

- `ttl_ns`: the window over which deposits and withdrawals count, between 1 and 60 seconds (otherwise `ValueError`).
- `min_per_sec`: a reserve of retries per second that is allowed even with little traffic.
- `deposit_amount`, `withdraw_amount`: take them from `retry.compat.tps_amounts(ratio)`.

The `ratio` is retries per request, not a number out of 100: `0.2` allows one retry for every five requests, `1.0` one for every request. tower accepts 0 to 1000.

Call `deposit(now_ns)` once for each request and `withdraw(now_ns)` before each retry. Retry only when `withdraw` returns `True`.

```tigr
from retry import TpsBudget
from retry.compat import tps_amounts

def main() -> None:
    amounts = tps_amounts(0.2)          # [1, 5]
    budget = TpsBudget(0, 10000000000, 0, amounts[0], amounts[1])
    for i in range(10):
        budget.deposit(0)               # 10 requests
    print(budget.withdraw(0))           # True
    print(budget.withdraw(0))           # True
    print(budget.withdraw(0))           # False: budget spent

main()
```

`balance()` returns the current balance in deposit units, including the reserve. It does not expire old entries first; `deposit` and `withdraw` do.

See also: [circuit breaker](circuit-breaker.md).
