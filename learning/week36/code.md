# Code · Raft snapshots and log truncation

> **Trace before building.** The live state machine has applied through 18, but your image was captured at 15. Which log entry should supply the image’s boundary term?

1. Continue with the in-memory state machine. Define the snapshot contents at a specific applied index, including client retry state. Decide when the log prefix may be discarded.
2. Handle a follower that needs a compacted prefix. Specify how snapshot installation and later log replication agree on the next entry to apply.

## Expected result

Snapshot creation, installation, and safe log truncation for the in-memory Raft state machine, plus a follower catch-up test. Exercise it with the cases in the [evaluation guide](evaluate.md).

## Starter files

- [Snapshot format and transfer](../../code/internal/raft/snapshot/image.go) — Define `Image.Data` and its encoding for applied KV state and client outcomes. Track the last included index and term.
- [Snapshot handlers](../../code/internal/raft/snapshots.go) — Implement `Checkpoint`, `Restore`, `Compact`, `HandleInstall`, and `HandleInstallReply`. Use the [persistent log state](../../code/internal/raft/log/state.go) to coordinate publication and prefix truncation.
- [Follower recovery scenario](../../code/internal/raft/raft_test.go) — Complete `TestFollowerCatchupAfterSnapshot`, including a post-install log entry and a retry across the snapshot boundary.
