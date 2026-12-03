# Week 49 study checklist

**Correctness testing** · Phase VIII

**13 hours**

- [ ] **Day 1 · 2h** — Read Elle’s motivation and draw a short history of overlapping single-key operations with distinct client identities.
- [ ] **Day 2 · 2h** — Specify the sequential behavior of GET, PUT, DELETE, and CAS. Define how the recorder will represent a timeout or missing completion.
- [ ] **Day 3 · 2h** — Build a history recorder that pairs each invocation with its response and preserves the operation arguments, result, client, and times.
- [ ] **Day 4 · 2h** — Check a small history by hand and with a linearizability checker. Include a stale read after an acknowledged write to exercise rejection.
- [ ] **Day 5 · 2h** — Run concurrent clients while stopping nodes, partitioning the local network, restarting followers, and changing leaders.
- [ ] **Day 6 · 2h** — Check larger histories with Porcupine or an equivalent established checker. Save the model, input, verdict, and fault schedule for replay.
- [ ] **Day 7 · 1h** — Write the evidence report and explain which executions your checks cover and which correctness claims still require an argument.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- **Build and verify.** A history recorder, a single-key model, and small- and large-history checker runs under the specified failures.
- [History format and sequential model](../docs/architecture/week49-history-model.md) — Specify observable operations, client/operation identities, timing, legal results, and the treatment of incomplete calls.
- [Week 49 history-checking evidence](../docs/benchmarks/week49.md) — Include the command, model version, fault schedule, raw history location, and verdict. Preserve a passing control, a failing control, and results from the larger runs.

[← Week 48](../week48/README.md) · [Year overview](../README.md) · [Week 50 →](../week50/README.md)
