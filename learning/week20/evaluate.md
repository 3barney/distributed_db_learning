# Evaluate · Storage-engine integration and benchmarks

> **Predict before checking.** If a batch deleting x and creating y is acknowledged before an interrupted flush, what would you predict for the recovered scan across both keys?

- Run randomized operations against the reference model, comparing point reads and ordered results. Check atomic batches.
- Restart after interruptions during flush and compaction and verify all acknowledged durable data. Check a table and manifest against their versioned format descriptions.
- Measure sequential writes, random writes, point reads, missing-key reads, range scans, recovery time, memory use, and physical bytes written per logical byte. State workload sizes, timing boundaries, and units.

Use the [Week 20 evidence sheet](../docs/benchmarks/week20.md) to record the cases, observations, and conclusions.
