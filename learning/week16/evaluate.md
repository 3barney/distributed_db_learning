# Evaluate · Multi-table reads and merge iterators

> **Predict before checking.** For a history that deletes q and later reinserts it in another source, how many visible occurrences of q should the full scan return?

1. Generate several tables with overlapping key ranges, random overwrites, and deletions. Retain the write history and compute the latest expected value per key independently.
2. Check GET against that reference for every selected key, including one whose newest version is a tombstone.
3. Compare ordered scans against sorted visible reference keys and values. Check that duplicates do not leak and neither point reads nor scans revive older deleted values.

## Evidence to retain

Record overlapping-range workloads, randomized overwrite seeds, and exact point and ordered-scan comparisons against latest visible versions. Use the [Week 16 evaluation record](../docs/benchmarks/week16.md).

[Week checklist](README.md)
