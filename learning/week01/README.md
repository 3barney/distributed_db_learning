# Week 1 study checklist

**Go, computational thinking, and correctness** · Phase I

**13 hours**

- [ ] **Day 1 · 2h** — Set up Go, Git, tests, benchmarks, and the repository. Implement linear search.
- [ ] **Day 2 · 2h** — Study asymptotic complexity and loop invariants. Analyze linear and binary search.
- [ ] **Day 3 · 2h** — Implement binary search from memory. Test boundaries, duplicates, and absent values.
- [ ] **Day 4 · 2h** — Study divide-and-conquer recurrences. Implement merge sort and derive O(n log n).
- [ ] **Day 5 · 2h** — Write randomized tests and compare algorithms against standard-library reference results.
- [ ] **Day 6 · 2h** — Run benchmarks at several input sizes, record results, and investigate unexpected behavior.
- [ ] **Day 7 · 1h** — Write a short report and explain binary search correctness and merge-sort complexity without notes.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

Complete the three outlines below. Each path starts at the repository root.

| File | What your submission should contain |
| --- | --- |
| [learning/docs/algorithms/binary-search.md](../docs/algorithms/binary-search.md) | Describe the algorithm and its loop invariant. Justify termination, analyze complexity, and explain how your implementation handles edge cases. |
| [learning/docs/algorithms/merge-sort.md](../docs/algorithms/merge-sort.md) | Derive `T(n) = 2T(n/2) + O(n)`. Explain how it gives `O(n log n)` and document the space your implementation uses. |
| [learning/docs/benchmarks/week01.md](../docs/benchmarks/week01.md) | Record the input sizes, benchmark methodology, and measured results. Compare the observed growth with your analysis and explain any deviations you can account for. |

Keep these reports in the repository. They will supply evidence for the final architecture report.

Your implementation work for the full Week 1 roadmap is an `code/internal/algolab/` package with linear search, binary search, insertion sort, and merge sort. Include table-driven and randomized tests, benchmarks, and a plot of search comparisons against input size. The [Code](code.md) and [Evaluate](evaluate.md) guides fit these assignments into the seven sessions above.

[Year overview](../README.md) · [Week 2 →](../week02/README.md)
