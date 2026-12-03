# Week 39 study checklist

**Partitioning and consistent hashing** · Phase VI

**13 hours**

- [ ] **Day 1 · 2h** — Read Chord and Dynamo’s partitioning section. Distinguish keys, logical shards, and physical nodes.
- [ ] **Day 2 · 2h** — Sketch range, modulo, and consistent-hash placements. Trace a skewed set of keys and the effect of virtual nodes.
- [ ] **Day 3 · 2h** — Implement deterministic key placement and the three comparison strategies.
- [ ] **Day 4 · 2h** — Generate one million keys and count their placement under each strategy.
- [ ] **Day 5 · 2h** — Plot the distributions, then add or remove a node while reusing the same keys.
- [ ] **Day 6 · 2h** — Measure which keys change assignment. Separate changes in logical shard from changes in physical ownership.
- [ ] **Day 7 · 1h** — Write the tradeoff analysis and explain which key orders each strategy preserves.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- A deterministic key-to-shard mapping and a simulator comparison of modulo hashing, consistent hashing, and fixed logical shards.
- [Partitioning comparison](../docs/algorithms/week39-partitioning.md) — Illustrate one key’s assignment under each strategy and explain how configuration changes affect it. Use the measured distributions and remapping fractions to defend a strategy and discuss ordered scans.
- [Week 39 evaluation record](../docs/benchmarks/week39.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

[← Week 38](../week38/README.md) · [Year overview](../README.md) · [Week 40 →](../week40/README.md)
