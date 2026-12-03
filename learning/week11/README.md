# Week 11 study checklist

**Write-ahead logging and crash consistency** · Phase I

**13 hours**

- [ ] **Day 1 · 2h** — Read ARIES for motivation, redo and undo, and the recovery architecture.
- [ ] **Day 2 · 2h** — Map volatile and durable state, checkpoints, and persistence barriers onto a write acknowledgment.
- [ ] **Day 3 · 2h** — Build WAL append and flush operations using checksummed records.
- [ ] **Day 4 · 2h** — Add replay and truncated-tail detection. Define the contract at each failure boundary.
- [ ] **Day 5 · 2h** — Inject failures around header, payload, checksum, and flush writes. Reopen the log after each failure.
- [ ] **Day 6 · 2h** — Compare recovered records with acknowledged durable writes and verify incomplete records are skipped or rejected.
- [ ] **Day 7 · 1h** — Defend the acknowledgment rule and explain the assumptions behind fsync.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Submit the WAL append/flush/replay operations, checksum and truncated-tail handling, and deterministic failure-boundary tests.
- [WAL durability and replay](../docs/architecture/week11-wal-recovery.md) — Draw the persistence and acknowledgment sequence, state the failure assumptions, and document replay rules for a clean log and partial tail.
- [Week 11 evaluation record](../docs/benchmarks/week11.md) — Give a failure matrix spanning header, payload, checksum, and flush boundaries. Show that durable acknowledgments survive and incomplete records are never applied.

[← Week 10](../week10/README.md) · [Year overview](../README.md) · [Week 12 →](../week12/README.md)
