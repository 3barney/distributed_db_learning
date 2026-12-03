# Code · Skip lists and randomized algorithms

> **Trace before building.** A key already has a three-level tower when it is updated. What shape does your chosen update rule leave behind?

## Starter files

- [Seeded skip list](../../code/internal/algolab/skiplist/list.go) — Implement `List[V]` with byte keys, repeatable heights, point operations, `LowerBound`, and `Range`. `Check` and `Stats` expose the evidence needed for the seeded experiment.
- [Ordering and seed experiment](../../code/internal/algolab/skiplist/list_test.go) — Fill in the reference comparisons and level checks, then compare 100 seeds with the [Week 4 AVL tree](../../code/internal/algolab/avl/tree.go).

1. Build an ordered skip list with byte-array keys and repeatable randomized height selection. Support insertion and update of an existing key.
2. Add deletion, lower-bound search, and range iteration. Specify ordering and the range endpoints your iterator includes.
3. Check that each level is ordered and that every higher-level node appears below. Keep this implementation for the Week 13 memtable.

## Ready to evaluate

Submit the byte-key skip list, lower-bound and range iterators, ordering checks, and seeded AVL comparison.

[Evaluation guide](evaluate.md) · [Week checklist](README.md)
