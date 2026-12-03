# Code · Integrate Raft with your LSM engine

> **Trace before building.** At index 26 a CAS succeeds. What should share one local engine batch so restart can decide whether to reapply it and what to return?

1. Replace the in-memory state machine with the LSM engine on each replica. Keep the Raft log and the local engine WAL. Persist the mutations, their last-applied Raft index, and the corresponding client deduplication result in the same engine batch.
2. Define restart behavior from the recovered batch boundary. Account for committed entries that still require application and for a retry after local application succeeded.

## Expected result

The atlasdb-v0.5 three-replica release candidate with replicated writes, leader election, snapshots, LSM-backed application, and repeatable recovery tests. Exercise it with the cases in the [evaluation guide](evaluate.md).

## Starter files

- [Engine-backed state machine](../../code/internal/raft/lsm.go) — Implement `LSMMachine`, `AppliedBatch`, and `RecoverApplication`. Persist the user mutations, last-applied index and term, and retry outcome together through `storage.Engine.ApplyBatch`.
- [Raft and state-machine entry points](../../code/internal/raft/node.go) — Bind one `NewNode` to each replica’s own Raft store and LSM machine. Keep the Raft log and the engine WAL in their distinct roles.
- [Release and crash-window tests](../../code/internal/raft/raft_test.go) — Complete `TestDurableApplicationCrashWindows` and `TestThreeReplicaRelease`, including minority behavior, rejoining followers, and checkable client histories.
