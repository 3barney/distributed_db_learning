# Evaluate · Arrays, memory layouts, and amortized analysis

> **Predict before checking.** Starting from capacity one and doubling, what resize-copy total do you predict for the ten-append row of your experiment?

1. Record copy counts across 1, 10, 100, 1,000, and 100,000 appends, starting with the same initial capacity each time. Compare to the sequence of capacities you derived.
2. Check empty operations, indexing the last valid position, and crossing a growth boundary. Exercise insertion and removal at both ends.
3. Time equal numbers of visited elements for the vector and list. Report sizes, repeat counts, elapsed time, and whether setup was timed.

## Evidence to retain

Record copy totals at all five append counts, vector/list traversal timings on equivalent inputs, and any disagreement with your predictions. Use the [Week 2 evaluation record](../docs/benchmarks/week02.md).

[Week checklist](README.md)
