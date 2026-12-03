# Code · Distributed integration testing

> **Trace before building.** How will the harness associate a reply with the owning shard and expected logical effect?

## Starter files

- [Process fixture](../../code/testkit/cluster.go) — Connect the real client/server entry points to `StartLocal`, `Call`, `Status`, node lifecycle, and migration.
- [Distributed release scenario](../../code/testkit/cluster_test.go) — Fill in `TestShardedRelease` to keep an acknowledged-operation history across a replica failure, restart, and shard move.
- [Local topology](../../code/configs/local.example.json) — Supply the same placement to all six processes and separate their data directories.

## Build assignment

1. Complete client and server integration for routing, independent leaders, crash recovery, and planned migration. Build a reproducible run with six processes, four logical shards, and three replicas per shard.
2. Record each successful write with its request ID and intended shard. Retain the placement and configuration epoch used for the run.

## Expected result

The atlasdb-v0.7 sharded client/server release candidate and a reproducible six-process integration and maintenance-migration scenario. Exercise it with the cases in the [evaluation guide](evaluate.md).
