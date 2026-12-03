# Evaluate · Observability and distributed debugging

> **Predict before checking.** If you slow the chosen follower, what shift do you expect in its lag relative to the baseline p99?

1. Measure an ordinary run, then slow one follower under the same workload. Compare its lag and the leader’s progress, client percentiles, and shard rates. Record if the client latency barely changes.
2. Use timestamped evidence to distinguish leader changes from slow disk writes. Identify which observations support or weaken each diagnosis.

Record the conditions, observations, and outcome in your [Week 45 evaluation record](../docs/benchmarks/week45.md).
