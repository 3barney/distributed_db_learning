# Week 29 study checklist

**Replicated state machines and Raft theory** · Phase V

**13 hours**

- [ ] **Day 1 · 2h** — Read Raft sections 2–5.4 and write the state-machine, quorum, and failure assumptions for a three-replica shard.
- [ ] **Day 2 · 2h** — Trace terms, election votes, log matching, and the leader's commit rule. Identify the relevant safety property at each step.
- [ ] **Day 3 · 2h** — Define current term, voted-for candidate, and log entry structures, labeling state that must survive restart.
- [ ] **Day 4 · 2h** — Define commit index, last applied index, and per-follower leader progress. State the meaning of each position.
- [ ] **Day 5 · 2h** — Work an election and leader-change trace on paper, including a delayed message from an older term.
- [ ] **Day 6 · 2h** — Work a conflicting-log trace and identify which prefixes may be committed. Compare the role of quorums in the assigned Paxos reading.
- [ ] **Day 7 · 1h** — Explain how quorum intersection and Raft's election and commit rules protect one history, and why terms matter.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Define the Raft state structures and produce hand-worked election, leader-change, and conflicting-log traces before adding networked behavior.
- [learning/docs/architecture/week29-raft-state-and-invariants.md](../docs/architecture/week29-raft-state-and-invariants.md) — Document the Raft state model, term and index conventions, guarantees, and assumptions behind quorum safety.
- [learning/docs/benchmarks/week29.md](../docs/benchmarks/week29.md) — Record hand-worked election, leader-change, and conflicting-log traces with terms and committed prefixes.

[← Week 28](../week28/README.md) · [Year overview](../README.md) · [Week 30 →](../week30/README.md)
