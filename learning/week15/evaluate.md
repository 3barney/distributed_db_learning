# Evaluate · Sparse indexes and Bloom filters

> **Predict before checking.** Across the same absent queries, how should data-block reads compare with the filter enabled and disabled under your stated cache conditions?

1. For known-present and known-absent keys, verify exact results with filtering enabled and disabled. Include boundary and between-block keys.
2. Measure data-block reads for hits and misses separately in both modes. Keep the table, query sets, and cache assumptions consistent.
3. Repeat for several bits-per-key settings. Report the size of each filter, false positives, and block reads per class of lookup.

## Evidence to retain

Report exact lookup checks and block reads for present and absent keys with filtering on and off across several bits-per-key settings. Use the [Week 15 evaluation record](../docs/benchmarks/week15.md).

[Week checklist](README.md)
