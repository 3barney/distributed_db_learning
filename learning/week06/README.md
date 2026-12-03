# Week 6 study checklist

**Skip lists and randomized algorithms** · Phase I

**13 hours**

- [ ] **Day 1 · 2h** — Read Pugh and draw the search path through a small multi-level list.
- [ ] **Day 2 · 2h** — Study randomized height selection and set up an expected-cost argument.
- [ ] **Day 3 · 2h** — Implement ordered search, insertion, and updates for byte-array keys.
- [ ] **Day 4 · 2h** — Add deletion, lower-bound lookup, and range iteration. Check the ordering at each level.
- [ ] **Day 5 · 2h** — Run 100 seeds and collect maximum height, search comparisons, and node counts per level.
- [ ] **Day 6 · 2h** — Compare search and insertion costs against the Week 4 AVL tree on matching workloads.
- [ ] **Day 7 · 1h** — Defend expected and worst-case search costs and explain the implications of concurrent access.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Submit the byte-key skip list, lower-bound and range iterators, ordering checks, and seeded AVL comparison.
- [Probabilistic skip-list search](../docs/algorithms/week06-skip-list.md) — State the ordering invariant, derive expected search cost, give a worst case, and identify what concurrent access would change.
- [Week 6 evaluation record](../docs/benchmarks/week06.md) — Record all 100 seeds or a reproducible way to obtain them, the height and level distributions, mean search comparisons, and the matched AVL comparison.

[← Week 5](../week05/README.md) · [Year overview](../README.md) · [Week 7 →](../week07/README.md)
