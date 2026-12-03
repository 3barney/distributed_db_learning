# Evaluate · LSM-tree theory and memtables

> **Predict before checking.** For a shuffled set containing one deleted key, what difference do you predict between the internal entry trace and the visible reference keys?

1. Generate random insertion sequences and verify ordering against sorted reference keys. Include overwrites, deletion markers, and lookups for absent keys.
2. Compare skip-list writes against both AVL and B+ tree prototypes using identical inputs and a declared timing boundary. Record key distribution, size, and repetitions.
3. Trace one key through replacement and deletion. Confirm point lookup and iteration obey their respective visibility contracts.

## Evidence to retain

Record the randomized ordering checks and matched write comparisons across the skip-list, AVL, and B+ tree implementations. Use the [Week 13 evaluation record](../docs/benchmarks/week13.md).

[Week checklist](README.md)
