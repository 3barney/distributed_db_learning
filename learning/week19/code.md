# Code · Recovery and atomic batches

> **Trace before building.** What must your recovery path verify before making the first mutation from a batch visible?

Integrate WAL replay, memtables, SSTables, and manifest recovery, with an atomic write-batch record and randomized crash/restart tests.

- Specify the boundaries and validity checks of a batch record. Define what replay does with an incomplete tail.
- Integrate record acceptance with memtable reconstruction and the live SSTables named by the recovered manifest.
- Add controllable crashes around flush and compaction transitions. Record when the client learned its batch was durable.

## Starter files

- Define the on-disk representation behind `BatchRecord`, `EncodeBatch`, and `DecodeBatch`. Use the Week 11 WAL plus `DB.ApplyBatch`, `DB.Recover`, and the manifest to implement all-or-nothing replay. [Batch and recovery stubs](../../code/internal/storage/engine/recovery.go) · [Engine API](../../code/internal/storage/engine/engine.go) · [WAL](../../code/internal/storage/wal/log.go) · [Manifest](../../code/internal/storage/manifest/manifest.go)
- Extend `TestBatchRecovery` with recoveries on each side of flush and compaction publication. Save the failing seed and acknowledged batch IDs. [Engine tests](../../code/internal/storage/engine/engine_test.go) · [Crash harness](../../code/testkit/crash/faults.go)
