# Week 36 study checklist

**Raft snapshots and log truncation** · Phase V

**13 hours**

- [ ] **Day 1 · 2h** — Read Raft section 7 and draw the log boundary that a snapshot replaces.
- [ ] **Day 2 · 2h** — Describe the applied state, request deduplication data, last included index, and term captured together.
- [ ] **Day 3 · 2h** — Build snapshot creation and log truncation against the in-memory state machine.
- [ ] **Day 4 · 2h** — Add snapshot installation for a follower whose required prefix has been compacted.
- [ ] **Day 5 · 2h** — Disconnect a follower, commit more commands, and compact past its last known entry.
- [ ] **Day 6 · 2h** — Reconnect the follower. Compare its installed state and subsequent applied suffix with the leader’s.
- [ ] **Day 7 · 1h** — Write the snapshot contract and defend why its state and boundary must agree.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Snapshot creation, installation, and safe log truncation for the in-memory Raft state machine, plus a follower catch-up test.
- [Snapshot boundary and installation](../docs/architecture/week36-raft-snapshots.md) — Describe what state the snapshot covers and which log prefix the learner may remove. Trace the returning follower across the snapshot boundary and identify the first command it applies afterward.
- [Week 36 evaluation record](../docs/benchmarks/week36.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

[← Week 35](../week35/README.md) · [Year overview](../README.md) · [Week 37 →](../week37/README.md)
