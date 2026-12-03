# Week 18 study checklist

**Compaction algorithms** · Phase II

**13 hours**

- [ ] **Day 1 · 2h** — Read the LSM-tree paper on merging and size ratios. Sketch two overlapping runs with an overwrite and a deletion.
- [ ] **Day 2 · 2h** — Study leveled compaction in LevelDB or RocksDB. Mark the relevant ranges, input levels, and possible older versions.
- [ ] **Day 3 · 2h** — Select overlapping input SSTables and merge them in key and version order.
- [ ] **Day 4 · 2h** — Publish compaction output, retire obsolete files, and define when superseded versions or tombstones may be dropped.
- [ ] **Day 5 · 2h** — Run 100,000 updates against a smaller working set. Check the resulting logical state against the update history.
- [ ] **Day 6 · 2h** — Measure live data, total disk usage, and read and write amplification. Relate the observations to the chosen compaction policy.
- [ ] **Day 7 · 1h** — Compare leveled and size-tiered compaction and defend a tombstone retention decision from your run.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Implement simplified leveled compaction with overlap selection, version resolution, safe tombstone handling, and obsolete-file management.
- [learning/docs/algorithms/week18-leveled-compaction.md](../docs/algorithms/week18-leveled-compaction.md) — Explain how the implementation chooses overlapping runs, removes versions safely, and trades write cost for lookup cost.
- [learning/docs/benchmarks/week18.md](../docs/benchmarks/week18.md) — Report the 100,000-update workload, resulting live and total sizes, measured amplification, and correctness checks.

[← Week 17](../week17/README.md) · [Year overview](../README.md) · [Week 19 →](../week19/README.md)
