# Code · Stress testing and benchmark report

> **Trace before building.** Which paired configurations would isolate the effect of losing one replica?

## Starter files

- [Stress settings and measurements](../../code/benchmarks/workload.go) — Extend `Run` and `RunWithFailure` with workload dimensions, durability settings, latency percentiles, throughput inputs, storage/heap sizes, write amplification, and recovery time.
- [Repeatable experiment entry points](../../code/benchmarks/workload_test.go) — Use `BenchmarkReplicaFailure` with the same seed, topology, and workload as the baseline. Wire [atlasbench](../../code/cmd/atlasbench/main.go) and complete the [run script](../../code/benchmarks/run.sh).
- [Performance report](../docs/benchmarks/week50.md) — Fill in the report from the measured outputs and record the recovery end condition.

## Build assignment

Turn the Week 46 runner into a repeatable stress suite under `code/benchmarks/` and `code/cmd/atlasbench/`. Provide parameters for concurrency, key distribution, payload size, and durability mode. Record a run identifier, configuration, cluster topology, elapsed measurement interval, and location of raw results.

Define the healthy baseline and the one-replica-failure run in the same suite. Include a way to record when the failure is introduced and when recovery reaches your defined condition. Document what an acknowledgement means in each durability mode.

[Week 50 checklist and deliverables](README.md)
