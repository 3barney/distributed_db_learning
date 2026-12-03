# Week 38 study checklist

**Integrate Raft with your LSM engine** · Phase V

**13 hours**

- [ ] **Day 1 · 2h** — Review replicated state-machine application and the storage engine’s WAL recovery contract.
- [ ] **Day 2 · 2h** — Trace recovery using committed indices, the local last-applied index, and client deduplication records.
- [ ] **Day 3 · 2h** — Connect committed Raft entries to the LSM engine through its atomic batch path.
- [ ] **Day 4 · 2h** — Persist each mutation, its applied Raft index, and its deduplication result in one atomic batch.
- [ ] **Day 5 · 2h** — Crash between commit and apply, then between apply and response. Restart and retry each request.
- [ ] **Day 6 · 2h** — Exercise the three-replica release gates and check recorded single-key histories for linearizability.
- [ ] **Day 7 · 1h** — Write the recovery decision and defend how both logs participate in atlasdb-v0.5.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- The atlasdb-v0.5 three-replica release candidate with replicated writes, leader election, snapshots, LSM-backed application, and repeatable recovery tests.
- [Raft and LSM recovery decision](../docs/decisions/week38-replicated-recovery.md) — Draw the commit, local batch, and reply boundaries and list the data that becomes durable at each one. Explain each crash window with a concrete request and record the evidence supporting the choice to keep both logs.
- [Week 38 evaluation record](../docs/benchmarks/week38.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

## Milestone 5 · Replicated database

Release target **atlasdb-v0.5**. Demonstrate progress with two of three replicas, refusal to commit in a minority, catch-up of a recovered follower, persistence of acknowledged writes under supported crashes, and passing linearizability checks.

[← Week 37](../week37/README.md) · [Year overview](../README.md) · [Week 39 →](../week39/README.md)
