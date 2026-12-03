# Week 20 study checklist

**Storage-engine integration and benchmarks** · Phase II

**13 hours**

- [ ] **Day 1 · 2h** — Review LevelDB's implementation notes. Map reads, writes, flushes, recovery, and compaction to the components of your engine.
- [ ] **Day 2 · 2h** — Specify Get, Put, Delete, ApplyBatch, Scan, and Close. Record the meanings of bounds, missing keys, and errors.
- [ ] **Day 3 · 2h** — Complete the integrated storage API and make the SSTable and manifest binary format specifications match their versioned encodings.
- [ ] **Day 4 · 2h** — Prepare repeatable benchmark commands for sequential and random writes, present and missing reads, and range scans.
- [ ] **Day 5 · 2h** — Run randomized reference-model tests and interrupt flush and compaction. Check acknowledged data after restart.
- [ ] **Day 6 · 2h** — Run the benchmark suite and measure recovery time, memory use, and physical bytes written per logical byte.
- [ ] **Day 7 · 1h** — Assemble the v0.2 evidence and defend the choice of LSM storage for the measured workload.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Prepare the atlasdb-v0.2 engine, stable storage API, benchmark commands, versioned format specifications, and milestone test evidence.
- [learning/docs/architecture/week20-storage-engine-v02.md](../docs/architecture/week20-storage-engine-v02.md) — Document the v0.2 API, versioned SSTable and manifest formats, and the workload tradeoff between LSM and B+ tree storage.
- [learning/docs/benchmarks/week20.md](../docs/benchmarks/week20.md) — Record the full benchmark suite, randomized model comparison, and flush/compaction restart results for v0.2.

## Milestone 2 · LSM storage engine

The release target is **atlasdb-v0.2**, a durable, ordered engine with compaction, WAL recovery, SSTables, Bloom filters, and atomic batches.

- [ ] Randomized reference-model tests pass.
- [ ] Restart after flush and compaction preserves acknowledged durable data.
- [ ] Every SSTable and manifest has a documented, versioned binary format.

[← Week 19](../week19/README.md) · [Year overview](../README.md) · [Week 21 →](../week21/README.md)
