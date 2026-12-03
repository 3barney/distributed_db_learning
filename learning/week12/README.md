# Week 12 study checklist

**Your first persistent database** · Phase I

**13 hours**

- [ ] **Day 1 · 2h** — Review your hash index, record codec, and WAL notes. Define the v0.1 durability and single-writer contract.
- [ ] **Day 2 · 2h** — Trace put, overwrite, delete, and restart using record offsets. Write the expected replay rules.
- [ ] **Day 3 · 2h** — Build append-only PUT, GET, and DELETE with an in-memory index of the latest record offsets.
- [ ] **Day 4 · 2h** — Add RESTART and reconstruct the index by replaying the log. Connect the database commands to an executable.
- [ ] **Day 5 · 2h** — Run 10,000 random operations against a reference map, restarting after every 100 operations.
- [ ] **Day 6 · 2h** — Corrupt and truncate final records, check deletions and durable acknowledgments, and capture release benchmarks.
- [ ] **Day 7 · 1h** — Assemble the v0.1 milestone and defend append-only storage against the B+ tree prototype.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- For milestone 1, produce the `atlasdb-v0.1` executable, reference-model and restart tests, corruption tests, and benchmarks.
- [AtlasDB v0.1 storage and recovery design](../docs/architecture/week12-persistent-kv.md) — Write the short design document comparing append-only logging with B+ tree storage. Document single-writer behavior, the offset index, and restart semantics.
- [Week 12 evaluation record](../docs/benchmarks/week12.md) — Record the 10,000-operation run with restarts every 100, durable-write and deletion checks, corrupt/truncated-tail outcomes, and release benchmarks.
- [Record-format specification](../docs/architecture/week10-record-format.md) — Finalize the on-disk layout, record types, checksum coverage, and recovery interpretation used by the v0.1 executable.

## Milestone 1 · Persistent KV database

Release `atlasdb-v0.1`. Demonstrate a working single-process database that survives restart and reconstructs its index. Present the executable, record-format specification, recovery tests, benchmarks, and short design comparison.

[← Week 11](../week11/README.md) · [Year overview](../README.md) · [Week 13 →](../week13/README.md)
