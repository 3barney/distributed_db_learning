# Week 33 study checklist

**Commitment and state-machine application** · Phase V

**13 hours**

- [ ] **Day 1 · 2h** — Read Raft sections 5.3–5.4. Trace direct commitment of an entry from the leader's current term.
- [ ] **Day 2 · 2h** — Compare an older-term entry on a majority with a current-term entry on a majority. Track which prefix the rules permit committing.
- [ ] **Day 3 · 2h** — Implement leader commit-index advancement using acknowledgments, replication progress, and the relevant entry terms.
- [ ] **Day 4 · 2h** — Apply committed commands in log order to an in-memory key-value state machine. Track commit index and last applied independently.
- [ ] **Day 5 · 2h** — Delay acknowledgments and create a minority partition. Check that the commit index never moves backward or advances unsafely.
- [ ] **Day 6 · 2h** — Replace the leader, heal the network, and compare state-machine contents and applied order across replicas.
- [ ] **Day 7 · 1h** — Explain older-term commitment and use two order-sensitive commands to defend applying the committed log in order.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Implement Raft commit-index advancement and ordered application to a temporary in-memory key-value state machine.
- [learning/docs/algorithms/week33-raft-commit-and-apply.md](../docs/algorithms/week33-raft-commit-and-apply.md) — Document the commit rule, its treatment of older terms, and the in-order state-machine application contract.
- [learning/docs/benchmarks/week33.md](../docs/benchmarks/week33.md) — Record delayed acknowledgment, minority, and leader replacement traces, with commit and apply indexes across transitions.

[← Week 32](../week32/README.md) · [Year overview](../README.md) · [Week 34 →](../week34/README.md)
