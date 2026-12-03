# Week 23 study checklist

**MVCC and snapshot reads** · Phase III

**13 hours**

- [ ] **Day 1 · 2h** — Read CMU's MVCC lectures and Berenson et al. Identify what a fixed snapshot should see in a version history.
- [ ] **Day 2 · 2h** — Draw the key versions, sequence numbers, and tombstones for two writes and a deletion around a snapshot.
- [ ] **Day 3 · 2h** — Extend internal keys with sequence numbers and implement reads at a snapshot handle's logical version.
- [ ] **Day 4 · 2h** — Track the oldest active snapshot and use it when deciding which versions compaction may retire.
- [ ] **Day 5 · 2h** — Open a snapshot, overwrite and delete keys, then compare its reads with current reads.
- [ ] **Day 6 · 2h** — Repeat with compaction and concurrent mutations. Check old and current views and record the effect of releasing a snapshot.
- [ ] **Day 7 · 1h** — Explain why old snapshots delay garbage collection and distinguish snapshot isolation from serializability.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Add sequence numbers to internal keys, implement snapshot handles, and make compaction respect the oldest active snapshot.
- [learning/docs/architecture/week23-mvcc-snapshots.md](../docs/architecture/week23-mvcc-snapshots.md) — Document version ordering, snapshot visibility, version retention, and the limits of the supported isolation guarantee.
- [learning/docs/benchmarks/week23.md](../docs/benchmarks/week23.md) — Show old and current reads before and after overwrites, deletes, and snapshot-aware compaction.

[← Week 22](../week22/README.md) · [Year overview](../README.md) · [Week 24 →](../week24/README.md)
