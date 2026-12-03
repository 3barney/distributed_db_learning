# Code · Atomic batches and isolation

> **Trace before building.** Which publication boundary should a snapshot use when a batch changes two keys?

Finish atlasdb-v0.3 with concurrent clients, atomic CAS, snapshot reads, and recoverable atomic write batches inside one engine.

- Write a per-operation contract for GET, PUT, CAS, DELETE, and BATCH. Define their interaction with concurrent readers and snapshot handles.
- Connect all-or-nothing batch publication to the serialized mutation path and to durable batch replay.
- Assemble the v0.3 release evidence from the race, conditional-update, snapshot, and recovery tests.

## Starter files

- Complete the existing `DB.ApplyBatch` method alongside GET, PUT, DELETE, and CAS under one concurrency contract. Reuse `BatchRecord` for recovery and `Snapshot` when making an atomic observation of multiple keys. [Engine methods](../../code/internal/storage/engine/engine.go) · [CAS and snapshot entry points](../../code/internal/storage/engine/concurrent.go) · [Batch recovery](../../code/internal/storage/engine/recovery.go)
- Fill in `TestBatchIsolation` to observe batches across publication and restart. Rerun the CAS, snapshot, and concurrent workload tests for the milestone. [Integration test stubs](../../code/internal/storage/engine/engine_test.go)
