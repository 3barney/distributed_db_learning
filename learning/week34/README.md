# Week 34 study checklist

**Linearizable reads** · Phase V

**13 hours**

- [ ] **Day 1 · 2h** — Read Raft's linearizable-read discussion and the relevant parts of Ongaro's dissertation. Trace a former leader serving a read.
- [ ] **Day 2 · 2h** — Define the read contract in terms of real-time precedence, quorum commitment, and applied state.
- [ ] **Day 3 · 2h** — Implement a read command or barrier ordered through the replicated log using the existing state machine.
- [ ] **Day 4 · 2h** — Tie the returned value to the read's position in the committed order and handle a leadership change while a read waits.
- [ ] **Day 5 · 2h** — Issue writes and reads concurrently with leader failures, capturing invocation, completion, value, and leader.
- [ ] **Day 6 · 2h** — Check completed histories against the single-key specification. In particular, test a read begun after an acknowledged write.
- [ ] **Day 7 · 1h** — Defend the log-ordered read path and explain why directly reading a former leader's local storage is unsafe.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Route reads through replicated log commands or log-ordered barriers and check their results during writes and leader failures.
- [learning/docs/architecture/week34-raft-linearizable-reads.md](../docs/architecture/week34-raft-linearizable-reads.md) — Specify the linearizable read contract and justify the log ordering, quorum evidence, and applied state used for replies.
- [learning/docs/benchmarks/week34.md](../docs/benchmarks/week34.md) — Record overlapping reads, writes, and leader failures and check real-time precedence for the resulting histories.

[← Week 33](../week33/README.md) · [Year overview](../README.md) · [Week 35 →](../week35/README.md)
