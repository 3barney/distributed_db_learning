# Code · Partitioning and consistent hashing

> **Trace before building.** For one fixed list of keys, what two before-and-after comparisons would separate logical reassignment from physical movement?

## Starter files

- [Three partitioning strategies](../../code/internal/cluster/routing/partition.go) — Fill in `Modulo`, `ConsistentRing`, and `FixedShards`. Use `Compare` to count changed logical assignments separately from changed physical owners.
- [Distribution and movement experiment](../../code/internal/cluster/routing/routing_test.go) — Build the seeded million-key comparison in `TestPartitionDistribution` and retain the per-owner counts for your plot.

## Build assignment

1. Build a deterministic mapping from keys to logical shards. Model modulo hashing, a consistent-hash ring, and fixed logical shards with a separate placement map.
2. Keep the generated keys and before/after node sets available across runs so reassignment results can be compared directly.

## Expected result

A deterministic key-to-shard mapping and a simulator comparison of modulo hashing, consistent hashing, and fixed logical shards. Exercise it with the cases in the [evaluation guide](evaluate.md).
