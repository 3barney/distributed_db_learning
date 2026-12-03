# Week 8 study checklist

**Disk pages and buffer pools** · Phase I

**13 hours**

- [ ] **Day 1 · 2h** — Read about fixed-size and slotted pages. Draw a page layout with identifiers, lengths, and offsets.
- [ ] **Day 2 · 2h** — Trace pin counts, dirty state, replacement, and a reload under LRU and Clock.
- [ ] **Day 3 · 2h** — Implement a pager for 4 KiB pages and a bounded LRU page cache.
- [ ] **Day 4 · 2h** — Adapt the B+ tree to the pager and exercise lookups and splits across page boundaries.
- [ ] **Day 5 · 2h** — Force clean-page eviction and reload. Check that reloaded pages still produce the correct keys.
- [ ] **Day 6 · 2h** — Measure hit rates on random and sequential lookups with a small cache.
- [ ] **Day 7 · 1h** — Complete the Month 2 checkpoint and explain dirty eviction and recovery ordering.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Submit the 4 KiB pager, bounded LRU cache, pager-backed B+ tree prototype, eviction/reload tests, and hit-rate comparison.
- [Paged B+ tree and bounded buffer pool](../docs/architecture/week08-pager-buffer-pool.md) — Draw the page layout, define pin and dirty state, trace an eviction, and explain the effect of page size and write ordering.
- [Week 8 evaluation record](../docs/benchmarks/week08.md) — Record the small-cache reload checks and hit rates for random and sequential lookups. Include evidence for the Month 2 checkpoint.

## Month 2 checkpoint · Data structures II

Demonstrate a B+ tree split, prove the skip-list ordering invariant, and explain how page size changes tree height and I/O cost.

[← Week 7](../week07/README.md) · [Year overview](../README.md) · [Week 9 →](../week09/README.md)
