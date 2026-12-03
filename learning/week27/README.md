# Week 27 study checklist

**Consistency models and CAP** · Phase IV

**13 hours**

- [ ] **Day 1 · 2h** — Read Gilbert and Lynch on CAP and revisit Herlihy and Wing. Write the single-key sequential specification.
- [ ] **Day 2 · 2h** — Compare linearizability, sequential consistency, eventual consistency, and quorum reads and writes on a two-replica timeline.
- [ ] **Day 3 · 2h** — Build a deliberately naive two-replica store that returns local results and copies writes asynchronously.
- [ ] **Day 4 · 2h** — Control replication delivery and partition the replicas. Record client invocations, responses, and the replica used.
- [ ] **Day 5 · 2h** — Produce a stale read following a completed write and test whether any allowed linearization explains the history.
- [ ] **Day 6 · 2h** — Accept conflicting writes across a partition. Record the history and which requests completed under the chosen availability behavior.
- [ ] **Day 7 · 1h** — Defend the CAP argument using the partition history and explain why replication alone cannot provide strong consistency.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Build an experimental two-replica store with asynchronous copying and capture stale-read and conflicting-write histories during partitions.
- [learning/docs/architecture/week27-replica-histories-and-cap.md](../docs/architecture/week27-replica-histories-and-cap.md) — Use a partition history to define the consistency and availability tradeoff in the naive two-replica store.
- [learning/docs/benchmarks/week27.md](../docs/benchmarks/week27.md) — Record a stale read and conflicting writes, including the event sequence that violates linearizability.

[← Week 26](../week26/README.md) · [Year overview](../README.md) · [Week 28 →](../week28/README.md)
