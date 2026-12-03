# Week 31 study checklist

**Log replication** · Phase V

**13 hours**

- [ ] **Day 1 · 2h** — Read Raft section 5.3. Label a log by index, term, and command and state the log-matching property.
- [ ] **Day 2 · 2h** — Draw one follower behind the leader and another with a conflicting uncommitted suffix.
- [ ] **Day 3 · 2h** — Implement AppendEntries and its prefix consistency checks for followers.
- [ ] **Day 4 · 2h** — Track leader replication progress per follower and reconcile conflicts while preserving the committed prefix.
- [ ] **Day 5 · 2h** — Construct conflicting uncommitted logs and elect a new leader. Deliver replication messages in the simulator.
- [ ] **Day 6 · 2h** — Allow communication to resume. Check that the followers converge without overwriting committed entries.
- [ ] **Day 7 · 1h** — Explain log matching and distinguish a successful append at a replica from proof of commitment.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Implement AppendEntries, prefix consistency checks, uncommitted conflict handling, and leader-side per-follower replication progress.
- [learning/docs/algorithms/week31-raft-log-replication.md](../docs/algorithms/week31-raft-log-replication.md) — Describe AppendEntries consistency, conflict repair, and per-follower progress using a concrete divergent-log trace.
- [learning/docs/benchmarks/week31.md](../docs/benchmarks/week31.md) — Show eventual convergence after a leader change and the preservation of the committed prefix throughout repair.

[← Week 30](../week30/README.md) · [Year overview](../README.md) · [Week 32 →](../week32/README.md)
