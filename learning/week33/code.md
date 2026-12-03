# Code · Commitment and state-machine application

> **Trace before building.** In term 5, a leader sees index 7 from term 3 on itself and B. Only the leader holds its term-5 entry at 8. Which evidence should your commitment code wait for before advancing directly to 8?

Implement Raft commit-index advancement and ordered application to a temporary in-memory key-value state machine.

- Advance the leader's commit index using per-follower replication progress and the current-term rule. Communicate the resulting commit information to followers.
- Apply only committed commands, in index order, to an in-memory key-value state machine. Maintain a distinct last-applied index.
- Capture a trace of command, index, term, and observed state after application. Leave the LSM integration to Week 38.

## Starter files

- [Commit and application boundary](../../code/internal/raft/commit.go) — Implement `AdvanceCommit`, `ApplyCommitted`, and `MemoryMachine.Apply`. Record the distinct committed and applied positions in [State](../../code/internal/raft/node.go).
- [Application scenarios](../../code/internal/raft/raft_test.go) — Complete `TestCommitAndApplyAcrossTerms`, retaining the actual term, index, command, and observed state after each application.
