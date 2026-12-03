# Week 19 study checklist

**Recovery and atomic batches** · Phase II

**13 hours**

- [ ] **Day 1 · 2h** — Revisit ARIES redo and checkpoints. Identify the evidence recovery needs to accept a complete batch.
- [ ] **Day 2 · 2h** — Trace a batch that updates multiple keys as it passes from the WAL into a memtable and an SSTable.
- [ ] **Day 3 · 2h** — Design and implement one record format for an atomic batch. Define how the decoder handles an incomplete record.
- [ ] **Day 4 · 2h** — Integrate batch replay with manifest selection, flushes, and compaction. Track which files the restart path trusts.
- [ ] **Day 5 · 2h** — Randomize crashes around flush transitions. Compare every recovered batch with its recorded acknowledgment.
- [ ] **Day 6 · 2h** — Repeat around compaction transitions and metadata publication. Check that every durably acknowledged batch is wholly visible.
- [ ] **Day 7 · 1h** — Document recovery authority and explain why deleting an old file too soon can break the recovery promise.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Integrate WAL replay, memtables, SSTables, and manifest recovery, with an atomic write-batch record and randomized crash/restart tests.
- [learning/docs/architecture/week19-recovery-and-atomic-batches.md](../docs/architecture/week19-recovery-and-atomic-batches.md) — Describe the batch record, its replay invariant, and the authority of the WAL and manifest at each recovery transition.
- [learning/docs/benchmarks/week19.md](../docs/benchmarks/week19.md) — Record randomized flush and compaction failures and check atomic visibility of acknowledged batches after restart.

[← Week 18](../week18/README.md) · [Year overview](../README.md) · [Week 20 →](../week20/README.md)
