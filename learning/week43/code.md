# Code · Planned shard migration

> **Trace before building.** Where would you place the cutover boundary relative to the verification record?

## Starter files

- [Shard migration contracts](../../code/internal/cluster/migration/migration.go) — Fill in `Move` against `Source`, `Destination`, and `Cutover`. Supply the agreed treatment of aborted transfers and writes during maintenance.
- [Cutover tests](../../code/internal/cluster/migration/migration_test.go) — Complete the successful and interrupted-transfer tests. Compare logical values as well as counts and checksums.
- [Epoch publication](../../code/internal/cluster/placement/config.go) — Reuse the durable `Publish` boundary when implementing `Cutover.Activate`.

## Build assignment

1. Stop writes to the affected shard, capture a consistent snapshot, and transfer it to the proposed placement. Define the verification step before activation of the new epoch.
2. Track source and target authority during transfer failure and cutover. Make the status of a paused shard visible to the migration test.

## Expected result

A maintenance-mode migration procedure with verification, a versioned cutover, and tests covering incomplete transfers. Exercise it with the cases in the [evaluation guide](evaluate.md).
