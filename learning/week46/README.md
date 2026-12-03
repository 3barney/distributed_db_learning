# Week 46 study checklist

**Performance engineering** · Phase VII

**13 hours**

- [ ] **Day 1 · 2h** — Revisit the LSM-tree and Bigtable papers and predict which operations dominate each workload.
- [ ] **Day 2 · 2h** — Define read-heavy, write-heavy, mixed, and scan-heavy workloads and record baseline settings.
- [ ] **Day 3 · 2h** — Build a repeatable runner with CPU and memory profiling.
- [ ] **Day 4 · 2h** — Make write batching, memtable size, and block size configurable. Plan one change per comparison.
- [ ] **Day 5 · 2h** — Run each experiment at least five times, retaining the individual measurements and profiles.
- [ ] **Day 6 · 2h** — Compare parameter effects and inspect profiles for the dominant bottleneck.
- [ ] **Day 7 · 1h** — Write a tuning decision that distinguishes an algorithmic cost from an implementation inefficiency.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- A repeatable workload runner, CPU and memory profiles, and configurable write batching, memtable size, and block size.
- [Workload and tuning decision](../docs/decisions/week46-engine-tuning.md) — Define each workload, the baseline, the parameter change, and the predicted effect. Cite the repeated measurements and CPU or memory profile behind the proposed tuning decision.
- [Week 46 evaluation record](../docs/benchmarks/week46.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

[← Week 45](../week45/README.md) · [Year overview](../README.md) · [Week 47 →](../week47/README.md)
