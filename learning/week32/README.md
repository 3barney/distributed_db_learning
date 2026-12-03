# Week 32 study checklist

**Persistent Raft state** · Phase V

**13 hours**

- [ ] **Day 1 · 2h** — Read the Raft persistence requirements and crash-recovery discussion. Classify current term, votes, and log entries.
- [ ] **Day 2 · 2h** — Trace a vote grant and a successful append. Label each state change, persistence barrier, and reply.
- [ ] **Day 3 · 2h** — Implement durable term and vote updates and restore them before the restarted node handles messages.
- [ ] **Day 4 · 2h** — Persist log changes and define when an AppendEntries response is allowed. Add controlled crashes around durable updates.
- [ ] **Day 5 · 2h** — Crash before and after vote persistence and retry a competing candidate's request in the same term.
- [ ] **Day 6 · 2h** — Repeat around log persistence and replies. Check that acknowledged durable entries survive the restart.
- [ ] **Day 7 · 1h** — Defend the required ordering and demonstrate the failure that forgetting a vote could permit.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Persist current term, voted-for candidate, and log entries, order durable updates before their required RPC replies, and test crash/restart behavior.
- [learning/docs/architecture/week32-raft-persistence-ordering.md](../docs/architecture/week32-raft-persistence-ordering.md) — Specify durable Raft fields and the required order of persistence and replies for voting and log changes.
- [learning/docs/benchmarks/week32.md](../docs/benchmarks/week32.md) — Record crash points on either side of persistence and check one-vote-per-term and acknowledged-log retention after restart.

[← Week 31](../week31/README.md) · [Year overview](../README.md) · [Week 33 →](../week33/README.md)
