# Week 50 study checklist

**Stress testing and benchmark report** · Phase VIII

**13 hours**

- [ ] **Day 1 · 2h** — Review the Week 45 metrics and Week 46 benchmark runner. Write down which durability promise applies to each configuration you will measure.
- [ ] **Day 2 · 2h** — Define the experiment matrix across concurrency, key distribution, payload size, and durability mode. Choose a baseline you can reproduce.
- [ ] **Day 3 · 2h** — Extend the benchmark suite to select these parameters and record both configuration and raw output for every run.
- [ ] **Day 4 · 2h** — Run the baseline and vary one workload dimension at a time. Capture throughput and p50, p95, and p99 latency.
- [ ] **Day 5 · 2h** — Repeat the selected workload with one replica down, restore the replica, and measure recovery time with a stated end condition.
- [ ] **Day 6 · 2h** — Collect memory, disk use, and write amplification. Compare timings with disk, CPU, lock, and consensus observations.
- [ ] **Day 7 · 1h** — Finish the benchmark report and defend the dominant cost of one read and one write workload from measurements.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- **Build and verify.** A repeatable benchmark suite with configurable concurrency, key distributions, payload sizes, and durability modes, plus the configuration and raw output behind each comparison.
- [Week 50 stress and benchmark report](../docs/benchmarks/week50.md) — Document how to reproduce every run, present throughput, p50/p95/p99, memory, disk, write amplification, and recovery time, and compare healthy and one-replica-failure results.

[← Week 49](../week49/README.md) · [Year overview](../README.md) · [Week 51 →](../week51/README.md)
