# Code · Multiple Raft groups

> **Trace before building.** How will you keep two groups hosted by one process from opening the same durable state?

## Starter files

- [Per-process replica host](../../code/internal/cluster/groups.go) — Implement `Open`, `HandlePeer`, `Handle` and `Status`. Keep each shard’s Raft state, log, and storage independent.
- [Local process harness](../../code/testkit/cluster.go) — Implement process start, stop, status, and restart; wire the node in the [server entry point](../../code/cmd/atlasd/main.go).
- [Six-node placement fixture](../../code/configs/local.example.json) — Use the four groups of three distinct replicas as input for [TestIndependentGroups](../../code/testkit/cluster_test.go). Observe actual leaders at runtime.

## Build assignment

1. Start four independent Raft groups, one for each logical shard. Place each group’s three replicas on different nodes in the six-node local cluster. Keep persistent state and messages identifiable by group.
2. Route writes to all four shards and expose enough state to identify each group’s members, leader, and progress independently.

## Expected result

A six-node local cluster running four independent Raft groups with three replicas per shard, plus per-group failure observations. Exercise it with the cases in the [evaluation guide](evaluate.md).
