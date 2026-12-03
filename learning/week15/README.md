# Week 15 study checklist

**Sparse indexes and Bloom filters** · Phase II

**13 hours**

- [ ] **Day 1 · 2h** — Revisit Bloom’s membership model and Bigtable’s use of SSTables.
- [ ] **Day 2 · 2h** — Trace sparse index entries and locate candidate blocks at boundary keys.
- [ ] **Day 3 · 2h** — Add the sparse block index and use it to select a candidate data block.
- [ ] **Day 4 · 2h** — Integrate a serialized Bloom filter into each SSTable and exercise positive and negative lookups.
- [ ] **Day 5 · 2h** — Compare exact lookup results with filtering enabled and disabled for present and absent keys.
- [ ] **Day 6 · 2h** — Measure block reads across several bits-per-key settings and record false positives.
- [ ] **Day 7 · 1h** — Explain why a sparse index suffices and when filters save data-block reads.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Submit the per-table sparse index and Bloom filter, lookup path, format updates, boundary checks, and block-read measurements.
- [SSTable block index and Bloom filter](../docs/architecture/week15-sstable-lookup.md) — Document the sparse-index convention, filter and metadata layout, lookup sequence, and the space/read tradeoff.
- [Week 15 evaluation record](../docs/benchmarks/week15.md) — Report exact lookup checks and block reads for present and absent keys with filtering on and off across several bits-per-key settings.

[← Week 14](../week14/README.md) · [Year overview](../README.md) · [Week 16 →](../week16/README.md)
