# Week 3 study checklist

**Hash tables from scratch** · Phase I

**13 hours**

- [ ] **Day 1 · 2h** — Read the hashing chapter and trace collision handling under chaining and open addressing.
- [ ] **Day 2 · 2h** — Study universal hashing and trace a probe sequence through a collision, deletion, and reinsertion.
- [ ] **Day 3 · 2h** — Implement open-addressed lookup and insertion for byte-string keys.
- [ ] **Day 4 · 2h** — Complete deletion, tombstone reuse, and resizing. Check probe behavior across a resize.
- [ ] **Day 5 · 2h** — Compare 10,000 randomized operation sequences with a Go map and exercise forced collisions.
- [ ] **Day 6 · 2h** — Measure probes at load factors 0.5, 0.7, and 0.9 for successful and unsuccessful searches.
- [ ] **Day 7 · 1h** — Explain the measurements, tombstone behavior, and the limits of hash indexes.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Submit the open-addressed byte-key table, resize and deletion tests, map-based randomized checks, and probe-count experiment.
- [Probing, tombstones, and load factor](../docs/algorithms/week03-hash-tables.md) — Document the probe rule, collision assumptions, tombstone invariant, resize behavior, and a workload poorly served by hashing.
- [Week 3 evaluation record](../docs/benchmarks/week03.md) — Report the 10,000 sequences, forced-collision cases, and hit/miss probes at each assigned load factor.

[← Week 2](../week02/README.md) · [Year overview](../README.md) · [Week 4 →](../week04/README.md)
