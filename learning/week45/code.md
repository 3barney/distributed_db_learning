# Code · Observability and distributed debugging

> **Trace before building.** Which identifiers would let you correlate one client attempt with both replication and WAL events?

## Starter files

- [Metrics and request-event contracts](../../code/internal/cluster/observe/observe.go) — Implement `Recorder` in `Logger`. Collect client timings, correlated events, leader changes, replication lag, WAL and disk sizes, compaction durations, and interval request counts.
- [Slow-follower experiment](../../code/testkit/cluster_test.go) — Complete `TestSlowFollower` with the [cluster fixture](../../code/testkit/cluster.go). Compare ordinary and delayed-follower runs under the same workload.

## Build assignment

1. Collect request latency, Raft leader changes, replication lag, WAL size, compaction time, disk usage, and per-shard request rates. Specify units, sampling intervals, and the node or shard each measurement describes.
2. Link structured logs and traces to the corresponding request and shard. Ensure the test can distinguish an election from a slow persistence step.

## Expected result

Per-request and per-shard instrumentation with a reproducible slow-follower diagnosis. Exercise it with the cases in the [evaluation guide](evaluate.md).
