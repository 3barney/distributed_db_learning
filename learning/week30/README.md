# Week 30 study checklist

**Leader election** · Phase V

**13 hours**

- [ ] **Day 1 · 2h** — Read Raft section 5.2 and the election safety properties. Trace a follower timing out and seeking a new term.
- [ ] **Day 2 · 2h** — Write vote eligibility and candidate log-freshness checks. Draw two simultaneous campaigns in the same term.
- [ ] **Day 3 · 2h** — Implement follower, candidate, and leader transitions and randomized election timeouts in the simulator.
- [ ] **Day 4 · 2h** — Add RequestVote and leader heartbeats, and specify the handling of delayed or older-term messages.
- [ ] **Day 5 · 2h** — Test simultaneous candidates, dropped votes, and delayed heartbeats under controlled delivery.
- [ ] **Day 6 · 2h** — Repeat elections, stop a leader, and inspect votes and roles across terms as the surviving majority responds.
- [ ] **Day 7 · 1h** — Explain what randomized timeouts contribute and why a voter checks the candidate's log.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Implement follower, candidate, and leader transitions, randomized election timeouts, RequestVote, and heartbeats in the deterministic simulator.
- [learning/docs/algorithms/week30-raft-leader-election.md](../docs/algorithms/week30-raft-leader-election.md) — Document election transitions, timeout behavior, vote eligibility, and the role of log freshness.
- [learning/docs/benchmarks/week30.md](../docs/benchmarks/week30.md) — Record simultaneous campaigns, dropped votes, delayed heartbeats, repeated elections, and leader failure with deterministic traces.

[← Week 29](../week29/README.md) · [Year overview](../README.md) · [Week 31 →](../week31/README.md)
