# Week 24 study checklist

**Atomic batches and isolation** · Phase III

**13 hours**

- [ ] **Day 1 · 2h** — Read CMU's transaction and logging lectures and revisit Berenson et al. Distinguish four guarantees using one batch history.
- [ ] **Day 2 · 2h** — Specify observable concurrency behavior for GET, PUT, CAS, DELETE, and BATCH on a single engine.
- [ ] **Day 3 · 2h** — Integrate batch publication with the mutation path so observers respect the chosen operation contract.
- [ ] **Day 4 · 2h** — Coordinate batch publication with durability and recovery. Identify the outcomes a crash can leave at each boundary.
- [ ] **Day 5 · 2h** — Interleave readers with batches. Use observations that can distinguish partial visibility from separate reads that straddle a commit.
- [ ] **Day 6 · 2h** — Test crash recovery and run the v0.3 gate for races, CAS increments, snapshots, and atomic batches.
- [ ] **Day 7 · 1h** — Defend the single-node contract and explain what guarantees an atomic write batch supplies.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Finish atlasdb-v0.3 with concurrent clients, atomic CAS, snapshot reads, and recoverable atomic write batches inside one engine.
- [learning/docs/architecture/week24-single-node-operation-contracts.md](../docs/architecture/week24-single-node-operation-contracts.md) — Write the concurrency and crash contract for each v0.3 operation and distinguish the four correctness properties with an example.
- [learning/docs/benchmarks/week24.md](../docs/benchmarks/week24.md) — Record the concurrent batch-visibility and crash-recovery results and the four v0.3 exit checks.

## Milestone 3 · Concurrent single-node database

The release target is **atlasdb-v0.3**, with concurrent clients, atomic conditional operations, snapshot reads, and recoverable atomic batches.

- [ ] Race-detector tests pass.
- [ ] CAS increments have no lost updates.
- [ ] Snapshots preserve their view during concurrent mutations.
- [ ] Atomic batches recover according to the documented contract.

[← Week 23](../week23/README.md) · [Year overview](../README.md) · [Week 25 →](../week25/README.md)
