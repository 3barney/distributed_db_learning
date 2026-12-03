# Code · MVCC and snapshot reads

> **Trace before building.** What versions of k must remain readable across compaction when k=A at 2, k=B at 5, k is deleted at 9, and snapshots at 3 and 7 are open?

Add sequence numbers to internal keys, implement snapshot handles, and make compaction respect the oldest active snapshot.

- Specify internal key ordering, including how sequence numbers position different versions of one user key.
- Give snapshot handles a stable view and track their lifetimes. Use snapshot sequence numbers for lookup through the existing storage layers.
- Teach compaction to preserve versions needed by active snapshots, including values hidden from the current view by a tombstone.

## Starter files

- Implement `DB.Snapshot` and a concrete handle satisfying `mvcc.Snapshot`. Use the `Registry` methods to pin and release the snapshot’s sequence. Keep the existing internal entries and point/scan read paths aware of that sequence. [Snapshot contract and registry](../../code/internal/storage/mvcc/snapshot.go) · [Engine snapshot entry point](../../code/internal/storage/engine/concurrent.go) · [Versioned reads](../../code/internal/storage/engine/read.go)
- Use `Registry.Oldest` when filling in `RetainVersions`. Run `TestSnapshotRetention` with overlapping snapshots before and after compaction and handle release. [Retention policy](../../code/internal/storage/compaction/plan.go) · [Snapshot test](../../code/internal/storage/engine/engine_test.go)
