# Week 13 study checklist

**LSM-tree theory and memtables** · Phase II

**13 hours**

- [ ] **Day 1 · 2h** — Read the original LSM-tree paper for its motivation, component structure, and write-cost model.
- [ ] **Day 2 · 2h** — Review the LevelDB implementation notes and trace how writes and tombstones enter an ordered memtable.
- [ ] **Day 3 · 2h** — Integrate the Week 6 skip list in place of the append-only database’s hash index.
- [ ] **Day 4 · 2h** — Add point lookups, overwrites, ordered iteration, and deletion tombstones to the memtable.
- [ ] **Day 5 · 2h** — Generate random insertion sequences and compare memtable ordering and visible values with a reference.
- [ ] **Day 6 · 2h** — Compare skip-list writes with the AVL and B+ tree prototypes on matching key sequences.
- [ ] **Day 7 · 1h** — Explain the LSM write tradeoff using the measurements and sketch the later read and compaction costs.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Submit the skip-list-backed memtable integrated with the database, point and iteration checks, and comparative prototype benchmarks.
- [LSM write path and ordered memtables](../docs/architecture/week13-lsm-memtable.md) — Draw the write path, specify tombstone and overwrite semantics, and explain the model linking write efficiency to read and compaction costs.
- [Week 13 evaluation record](../docs/benchmarks/week13.md) — Record the randomized ordering checks and matched write comparisons across the skip-list, AVL, and B+ tree implementations.

[← Week 12](../week12/README.md) · [Year overview](../README.md) · [Week 14 →](../week14/README.md)
