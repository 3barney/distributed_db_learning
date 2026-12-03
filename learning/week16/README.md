# Week 16 study checklist

**Multi-table reads and merge iterators** · Phase II

**13 hours**

- [ ] **Day 1 · 2h** — Read LevelDB’s notes on reads, sequence numbers, and table organization.
- [ ] **Day 2 · 2h** — Trace overlapping tables by hand with duplicate keys, overwrites, and a tombstone.
- [ ] **Day 3 · 2h** — Define version ordering and build a merged iterator over the memtable and multiple SSTables.
- [ ] **Day 4 · 2h** — Reuse the Week 5 K-way merge heap and resolve duplicates and deletes in GET and scans.
- [ ] **Day 5 · 2h** — Generate overlapping key ranges and randomized overwrites and compare point reads with a reference.
- [ ] **Day 6 · 2h** — Compare ordered scans with the latest visible key/value sequence, including covered old values.
- [ ] **Day 7 · 1h** — Explain version priority, tombstones, and why older versions may remain on disk.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Submit the multi-source read path, merged iterator using the Week 5 heap, and reference-based GET and ordered-scan checks.
- [Versioned reads and merged iteration](../docs/architecture/week16-merge-iterators.md) — Specify key and version order, tombstone handling, and the agreement between point reads and scans. Include an overlapping-table trace.
- [Week 16 evaluation record](../docs/benchmarks/week16.md) — Record overlapping-range workloads, randomized overwrite seeds, and exact point and ordered-scan comparisons against latest visible versions.

[← Week 15](../week15/README.md) · [Year overview](../README.md) · [Week 17 →](../week17/README.md)
