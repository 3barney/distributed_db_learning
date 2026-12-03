# Week 5 study checklist

**Heaps, priority queues, and external sorting** · Phase I

**13 hours**

- [ ] **Day 1 · 2h** — Read about heap invariants and compare bottom-up heap construction with repeated insertion.
- [ ] **Day 2 · 2h** — Trace a K-way merge and sketch the block reads and writes for external sorting.
- [ ] **Day 3 · 2h** — Implement a binary min-heap and heap sort.
- [ ] **Day 4 · 2h** — Implement the K-way merge over sorted iterators and use it to merge sorted file runs.
- [ ] **Day 5 · 2h** — Build the external sort and check that the output preserves order and all input records.
- [ ] **Day 6 · 2h** — Sort a 100 MB file under a smaller memory budget. Measure I/O, temporary files, and elapsed time.
- [ ] **Day 7 · 1h** — Derive heap construction and K-way merge costs. Explain the role of sequential I/O.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Submit the min-heap, heap sort, K-way merge iterator, bounded-memory external sort program, and ordering and record-preservation checks.
- [Heap construction and external merging](../docs/algorithms/week05-heaps-external-sort.md) — Show the heap construction and K-way merge derivations, the run layout, and the relationship between the memory budget and block I/O.
- [Week 5 evaluation record](../docs/benchmarks/week05.md) — Report the 100 MB experiment, memory budget, bytes read and written, temporary-file count, elapsed time, and output checks.

[← Week 4](../week04/README.md) · [Year overview](../README.md) · [Week 6 →](../week06/README.md)
