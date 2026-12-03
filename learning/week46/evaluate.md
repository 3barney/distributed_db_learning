# Evaluate · Performance engineering

> **Predict before checking.** What result across your five repetitions would weaken your predicted tuning benefit?

1. Benchmark read-heavy, write-heavy, mixed, and scan-heavy workloads. Run each experiment at least five times. Change one parameter per comparison and keep the individual results so run-to-run variation is visible.
2. Use the profiles and measured throughput or latency to identify a dominant bottleneck. Compare the cost expected from the data structure with costs attributable to the implementation.

Record the conditions, observations, and outcome in your [Week 46 evaluation record](../docs/benchmarks/week46.md).
