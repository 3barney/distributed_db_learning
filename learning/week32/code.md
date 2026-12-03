# Code · Persistent Raft state

> **Trace before building.** A receives its first eligible term-8 request from B while durable state still says term 7. Where can a crash interrupt your vote path without contradicting a reply B received?

Persist current term, voted-for candidate, and log entries, order durable updates before their required RPC replies, and test crash/restart behavior.

- Define the durable representation of current term, vote, and entries, and restore it before accepting new work.
- Coordinate voting and append responses with the persistence of state changes they rely on.
- Expose crash points immediately before and after the durable updates and the associated reply so tests can exercise both sides.

## Starter files

- [Persistence boundary](../../code/internal/raft/log/state.go) — Implement `Open`, `FileStore.Load`, and `FileStore.Save` for term, vote, and entries. The snapshot field is reserved for Week 36.
- [Restart entry point](../../code/internal/raft/node.go) — Wire `NewNode` to `log.Store`. Identify precisely when the restored replica can accept messages again.
- [Voting decisions](../../code/internal/raft/elections.go) — Order durable updates against vote replies. Make the same ordering explicit in the [append handler](../../code/internal/raft/append.go).
- [Crash-window tests](../../code/internal/raft/raft_test.go) — Complete `TestVoteAndAppendCrashBoundaries` with restarts before and after persistence and before and after peer-visible replies.
