# Week 14 study checklist

**SSTable construction** · Phase II

**13 hours**

- [ ] **Day 1 · 2h** — Read Bigtable’s account of SSTables and tablet storage.
- [ ] **Day 2 · 2h** — Specify sorted records, data blocks, checksums, and a footer that points to metadata.
- [ ] **Day 3 · 2h** — Build the immutable table writer with length-prefixed records and checksummed blocks.
- [ ] **Day 4 · 2h** — Build the reader and handle keys at the first and last position of a block.
- [ ] **Day 5 · 2h** — Generate SSTables containing 100,000 keys. Verify order and exact key/value reads.
- [ ] **Day 6 · 2h** — Exercise reads across block boundaries and corrupt blocks to test checksum detection.
- [ ] **Day 7 · 1h** — Document the format and explain immutable-file reasoning and lookup cost before indexing.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Submit the SSTable writer, reader, file-format specification, format fixtures, exact-read tests, and block-corruption checks.
- [Immutable SSTable format](../docs/architecture/week14-sstable-format.md) — Specify the versioned record, block, checksum, and footer layout. Include an annotated file and explain the cost of unindexed reads.
- [Week 14 evaluation record](../docs/benchmarks/week14.md) — Report sortedness and exact reads for the 100,000-key tables, neighboring-block cases, and detection of deliberately damaged data.

[← Week 13](../week13/README.md) · [Year overview](../README.md) · [Week 15 →](../week15/README.md)
