# Code · Consistency models and CAP

> **Trace before building.** Which events must your recorder distinguish to show that a stale read began after a write returned?

Build an experimental two-replica store with asynchronous copying and capture stale-read and conflicting-write histories during partitions.

- Keep the naive two-replica experiment separate from the durable engine. Make local execution and asynchronous copying distinguishable in the log.
- Expose a way to hold replication messages to create a partition. Send clients to either replica so a conflicting write can be exercised.
- For each request capture invocation, return, value, replica, and any relevant replication event.

## Starter files

- [Two-replica store](../../code/internal/asyncstore/pair.go) — Implement `Pair.Put`, `Get`, `SetPartition`, `Pending`, and `Deliver`. Use `History` to distinguish client observations from asynchronous copies.
- [Partition scenarios](../../code/internal/asyncstore/pair_test.go) — Complete the stale-read and conflicting-write experiments. Keep the order of invocations, returns, and deliveries for the evidence sheet.
