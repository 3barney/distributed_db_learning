# Evaluate · Client routing

> **Predict before checking.** Deliberately route one CAS first to the wrong group and then to the correct leader. What applied-effect counts do you predict in their respective traces?

1. Run clients while forcing a leader change. Record the request ID, computed shard, hinted leader, actual accepting leader, and final reply. Verify that requests reach the new leader once a majority is available.
2. Supply a stale hint, including a hint that reaches the wrong group. Inspect each group’s applied state and confirm that only the authoritative shard accepted the mutation.

Record the conditions, observations, and outcome in your [Week 40 evaluation record](../docs/benchmarks/week40.md).
