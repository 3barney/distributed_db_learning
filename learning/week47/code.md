# Code · Backup, restore, and data integrity

> **Trace before building.** What capture metadata must the restore path record beside the backup contents?

## Starter files

- [Backup format and capture](../../code/internal/cluster/backup/backup.go) — Implement `Save`, `Verify`, and `Restore` against the `Shard` capture interface. Connect the operations to the [administrative client](../../code/cmd/atlasctl/main.go).
- [Backup integrity test](../../code/internal/cluster/backup/backup_test.go) — Prepare a corrupted capture and specify the expected restore error and resulting state.
- [Full restore test](../../code/testkit/cluster_test.go) — Fill in `TestClusterRestore` with per-shard reference data and verify each capture point separately.

## Build assignment

1. Capture a consistent state for each shard. Include enough metadata to identify the shard and captured point and to interpret and verify the backup.
2. Implement restore and an integrity checker. Define how the restore command reports a missing, corrupt, or incompatible captured state relevant to the backup contract.

## Expected result

Consistent per-shard backup, a restore command, an integrity checker, and a full cluster restore exercise. Exercise it with the cases in the [evaluation guide](evaluate.md).
