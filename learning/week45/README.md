# Week 45 study checklist

**Observability and distributed debugging** · Phase VII

**13 hours**

- [ ] **Day 1 · 2h** — Read The Tail at Scale and examine how latency percentiles describe a request population.
- [ ] **Day 2 · 2h** — Trace one client request across routing, replication, WAL, and compaction. Choose correlation fields.
- [ ] **Day 3 · 2h** — Instrument request latency, leader changes, replication lag, and per-shard request rates.
- [ ] **Day 4 · 2h** — Add WAL size, compaction time, and disk-usage measurements. Connect logs and traces to the metrics.
- [ ] **Day 5 · 2h** — Introduce a slow follower and compare its replication progress and request latency with the baseline.
- [ ] **Day 6 · 2h** — Distinguish leader instability from slow disk writes using the timeline and observed metrics.
- [ ] **Day 7 · 1h** — Write the diagnosis and explain how p99 can worsen while the mean stays stable.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Per-request and per-shard instrumentation with a reproducible slow-follower diagnosis.
- [Tracing a slow follower](../docs/architecture/week45-observability.md) — Map each metric and correlated event to the component and question it describes. Build a short timeline and justify a diagnosis using observations from the normal and slow-follower runs.
- [Week 45 evaluation record](../docs/benchmarks/week45.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

[← Week 44](../week44/README.md) · [Year overview](../README.md) · [Week 46 →](../week46/README.md)
