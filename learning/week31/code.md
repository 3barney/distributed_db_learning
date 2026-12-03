# Code · Log replication

> **Trace before building.** A term-6 leader probes B using predecessor (index 6, term 5). B’s sixth entry has term 4. Where would you look for the first usable predecessor?

Implement AppendEntries, prefix consistency checks, uncommitted conflict handling, and leader-side per-follower replication progress.

- Define AppendEntries requests and responses and their term handling. Check predecessor information before changing the follower log.
- Resolve conflicting uncommitted suffixes and record successful matches. Keep per-follower progress on the leader so lagging logs can catch up.
- Use the existing simulator for message delay, retries, and leader changes. Track the committed prefix separately from entries accepted by individual followers.

## Starter files

- [AppendEntries messages](../../code/internal/raft/replication/append.go) — Use `AppendEntries`, `AppendReply`, and `Progress` to represent the predecessor check, accepted prefix, and per-follower position.
- [Leader and follower handlers](../../code/internal/raft/append.go) — Implement `ReplicateTo`, `HandleAppend`, and `HandleAppendReply`. Use the original request to interpret a delayed response.
- [Divergent log scenario](../../code/internal/raft/raft_test.go) — Complete `TestConflictRepairPreservesCommittedPrefix`. Retain a trace of the prefix before and after each repair.
