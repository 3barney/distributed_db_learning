# Code · Performance engineering

> **Trace before building.** How will the runner hold input generation constant when only the batch size changes?

## Starter files

- [Workload runner](../../code/benchmarks/workload.go) — Implement `Run` and apply `Settings` to batching, memtable/block sizes and profile capture. Preserve raw observations for each repetition.
- [Benchmark entry point](../../code/cmd/atlasbench/main.go) — Expose the workload settings through the command and exercise all four mixes in [BenchmarkParameterSweep](../../code/benchmarks/workload_test.go).
- [Run script starter](../../code/benchmarks/run.sh) — Record the exact command, controls, and raw output paths for at least five repetitions.

## Build assignment

1. Build a benchmark runner with repeatable workloads and recorded settings. Add CPU and memory profiling and controls for write batching, memtable size, and block size.
2. Keep key generation and workload mix reproducible across parameter comparisons. Save the run configuration with each profile.

## Expected result

A repeatable workload runner, CPU and memory profiles, and configurable write batching, memtable size, and block size. Exercise it with the cases in the [evaluation guide](evaluate.md).
