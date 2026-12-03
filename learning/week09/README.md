# Week 9 study checklist

**Bloom filters, bitsets, and probabilistic analysis** · Phase I

**13 hours**

- [ ] **Day 1 · 2h** — Read Bloom and study how multiple hashes map keys to bit positions.
- [ ] **Day 2 · 2h** — Derive a predicted false-positive rate and distinguish a positive result from a membership guarantee.
- [ ] **Day 3 · 2h** — Build a bitset-backed filter with configurable bit count and hash count.
- [ ] **Day 4 · 2h** — Add serialization and deserialization. Check membership before and after a round trip.
- [ ] **Day 5 · 2h** — Insert 100,000 keys and test them for false negatives. Query 100,000 known absent keys.
- [ ] **Day 6 · 2h** — Compare measured false-positive rates against predictions for the chosen parameters.
- [ ] **Day 7 · 1h** — Explain the membership guarantee, the assumptions of the rate estimate, and the risk of clearing bits.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Submit the configurable filter, serialization round-trip tests, and the present/absent query experiment.
- [Bloom filter membership and error probability](../docs/algorithms/week09-bloom-filter.md) — State the membership guarantee, derive or motivate the rate estimate, and trace a deletion that would violate membership.
- [Week 9 evaluation record](../docs/benchmarks/week09.md) — List m, n, and k, false negatives on the inserted set, and observed and predicted false-positive rates on the 100,000 absent queries.

[← Week 8](../week08/README.md) · [Year overview](../README.md) · [Week 10 →](../week10/README.md)
