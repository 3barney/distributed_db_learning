# Evaluate · Recovery and atomic batches

> **Predict before checking.** For a crash after an acknowledged two-key batch but before any later write, which pair of values do you predict after restart?

- Use uniquely identifiable multi-key batches so the recovered values can be checked together. Log the seed, acknowledgments, and crash point.
- Repeat randomized crash/restart runs around flush and compaction, including the interval between publishing a replacement manifest and deleting superseded files.
- Check that all durably acknowledged batches are represented in full under the operation history and no batch appears partly applied. Record ambiguous, unacknowledged outcomes separately.

Use the [Week 19 evidence sheet](../docs/benchmarks/week19.md) to record the cases, observations, and conclusions.
