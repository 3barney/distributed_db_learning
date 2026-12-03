# Week 28 study checklist

**Deterministic distributed simulation** · Phase IV

**13 hours**

- [ ] **Day 1 · 2h** — Read MIT 6.5840's testing and lab guidance and selected FoundationDB architecture material on testing.
- [ ] **Day 2 · 2h** — Specify simulated time, process identity, queued messages, and which choices the pseudo-random seed controls.
- [ ] **Day 3 · 2h** — Implement configurable message delay, loss, duplication, partition rules, and manual delivery of queued messages.
- [ ] **Day 4 · 2h** — Support disconnect, process-model restart, and partition healing. Distinguish durable model state from volatile state.
- [ ] **Day 5 · 2h** — Generate a failure history and replay it from the same seed. Compare event order and client-visible outcomes.
- [ ] **Day 6 · 2h** — Exercise disconnect, delayed delivery, restart, and partition healing. Replay a stale read from Week 27's two-replica experiment.
- [ ] **Day 7 · 1h** — Write the laboratory handoff and explain delivery, execution, and durable acknowledgment using one request trace.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Build a seeded simulated network with delay, loss, duplication, partitions, manual delivery, and process-model restart, and provide replayable scenarios.
- [learning/docs/architecture/week28-deterministic-simulator.md](../docs/architecture/week28-deterministic-simulator.md) — Specify the simulator's event model, failure controls, replay contract, and relationship to the single-node RPC database.
- [learning/docs/benchmarks/week28.md](../docs/benchmarks/week28.md) — Record a same-seed replay, controlled failures, and a concrete stale-read history for the distributed systems laboratory.

## Milestone 4 · Distributed systems laboratory

The laboratory combines a network-accessible single-node database and a simulator for controlled failures.

- [ ] Explain one concrete stale-read history.
- [ ] Reproduce a network partition.
- [ ] Distinguish message delivery, operation execution, and durable acknowledgment in the trace.

[← Week 27](../week27/README.md) · [Year overview](../README.md) · [Week 29 →](../week29/README.md)
