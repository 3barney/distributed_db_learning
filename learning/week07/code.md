# Code · B-trees and B+ trees

> **Trace before building.** When a full leaf splits, where will an equality lookup for the new separator go under your routing convention?

## Starter files

- [In-memory B+ tree](../../code/internal/algolab/bptree/tree.go) — Implement `New`, `Put`, `Get`, and the linked-leaf `Scan`. Add your page representation and split helpers. Use `Height` and `Check` to observe the structure.
- [Split and scan tests](../../code/internal/algolab/bptree/tree_test.go) — Exercise ascending, descending, and random inserts, force both split types, and validate scans across leaves.

1. Build a simplified in-memory B+ tree using fixed-size logical pages. Support point lookup and insertion. Specify separator routing, including equality.
2. Implement leaf and internal splits, parent propagation, and root growth. Maintain linked leaves for ordered scans. The required scope ends at lookup, insertion, splits, and scans.
3. Build a checker for key order, separator ranges, occupancy, and equal leaf depth. Treat the root according to its own occupancy rule.

## Ready to evaluate

Submit the in-memory B+ tree, linked-leaf scan, split implementation, and per-insert invariant checks.

[Evaluation guide](evaluate.md) · [Week checklist](README.md)
