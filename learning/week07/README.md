# Week 7 study checklist

**B-trees and B+ trees** · Phase I

**13 hours**

- [ ] **Day 1 · 2h** — Read Comer and CLRS. Compare disk-oriented tree nodes, BST nodes, and B+ tree leaves.
- [ ] **Day 2 · 2h** — Choose a logical page capacity and trace a leaf split followed by an internal split.
- [ ] **Day 3 · 2h** — Build fixed-size logical pages, point lookup, and insertion for an in-memory B+ tree.
- [ ] **Day 4 · 2h** — Complete parent split propagation and ordered scans through linked leaves.
- [ ] **Day 5 · 2h** — Check leaf order, separator routing, occupancy, and height after every insertion.
- [ ] **Day 6 · 2h** — Exercise ascending, descending, and random insertion orders and record representative split traces.
- [ ] **Day 7 · 1h** — Derive the page-visit bound using fanout and explain the path taken by a range scan.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Submit the in-memory B+ tree, linked-leaf scan, split implementation, and per-insert invariant checks.
- [B+ tree splits and page visits](../docs/algorithms/week07-bplus-tree.md) — Include a split trace, separator convention, occupancy rules, fanout derivation, and point-versus-range access explanation.
- [Week 7 evaluation record](../docs/benchmarks/week07.md) — Record checks for all three insertion orders, tree heights, and evidence of both leaf and internal splits.

[← Week 6](../week06/README.md) · [Year overview](../README.md) · [Week 8 →](../week08/README.md)
