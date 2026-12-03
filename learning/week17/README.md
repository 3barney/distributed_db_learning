# Week 17 study checklist

**Flushes and metadata manifests** · Phase II

**13 hours**

- [ ] **Day 1 · 2h** — Read the LSM-tree paper on component transitions. Draw the states of one memtable from its first write through retirement.
- [ ] **Day 2 · 2h** — Trace LevelDB's MANIFEST and recovery design. Identify which record or file lets a restart find each acknowledged write.
- [ ] **Day 3 · 2h** — Add a memtable-size threshold and rotate a full memtable while retaining it for reads and flushing.
- [ ] **Day 4 · 2h** — Write and synchronize the SSTable, publish its membership in the manifest, and specify when the old log can be reclaimed.
- [ ] **Day 5 · 2h** — Interrupt a flush before SSTable completion and after file synchronization. Compare recovered keys with acknowledged writes.
- [ ] **Day 6 · 2h** — Interrupt manifest replacement and obsolete-log cleanup. Record which files recovery chooses and which can be retired.
- [ ] **Day 7 · 1h** — Defend the order of flush, metadata publication, and cleanup with a restart trace.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Extend the engine with threshold-triggered rotation, SSTable flushes, a live-file manifest, recovery, and crash tests at publication boundaries.
- [learning/docs/architecture/week17-flush-and-manifest.md](../docs/architecture/week17-flush-and-manifest.md) — Draw the publication sequence and justify the earliest safe point for retiring the memtable and its log.
- [learning/docs/benchmarks/week17.md](../docs/benchmarks/week17.md) — Record four interrupted flushes and the data and file set observed after each restart.

[← Week 16](../week16/README.md) · [Year overview](../README.md) · [Week 18 →](../week18/README.md)
