# Week 37 study checklist

**Raft fault-injection campaign** · Phase V

**13 hours**

- [ ] **Day 1 · 2h** — Revisit the Raft safety argument and the MIT 6.5840 testing material.
- [ ] **Day 2 · 2h** — Express election safety, log matching, committed-prefix preservation, and state-machine agreement as checks.
- [ ] **Day 3 · 2h** — Extend the simulator with seeded elections, replication delays, and partitions.
- [ ] **Day 4 · 2h** — Combine restarts and snapshot events with the existing seeded scenarios.
- [ ] **Day 5 · 2h** — Run hundreds of deterministic seeds. Capture enough history to replay each failure.
- [ ] **Day 6 · 2h** — Replay failing seeds or inspect a run that stalled. Check whether safety or progress was affected.
- [ ] **Day 7 · 1h** — Write up the checked properties and explain one execution from its trace.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- A seeded Raft simulation campaign with election, replication, partition, restart, and snapshot events and four explicit safety checks.
- [Raft safety properties](../docs/algorithms/week37-raft-safety.md) — Define each of the four properties and the observations needed to check it. Annotate a trace at a decision point and distinguish a safety failure from a temporary loss of progress.
- [Week 37 evaluation record](../docs/benchmarks/week37.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

[← Week 36](../week36/README.md) · [Year overview](../README.md) · [Week 38 →](../week38/README.md)
