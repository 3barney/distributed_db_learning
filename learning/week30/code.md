# Code · Leader election

> **Trace before building.** A has only its own vote in term 5. B’s granted reply to A’s term-4 campaign now arrives. What will your handler record for term 5?

Implement follower, candidate, and leader transitions, randomized election timeouts, RequestVote, and heartbeats in the deterministic simulator.

- Build role transitions, term advancement, vote requests and replies, heartbeat handling, and randomized election deadlines.
- Run the logic against simulated time and message delivery. Use the simulator seed or manual actions to reproduce competing candidates.
- Handle stale replies and higher-term messages. Track term-labeled votes so delayed messages cannot win a later election.

## Starter files

- [Election handlers](../../code/internal/raft/elections.go) — Implement `Tick`, `HandleRequestVote`, and `HandleVoteReply` using simulated time and seeded election deadlines.
- [Election protocol](../../code/internal/raft/election/vote.go) — Use `Role`, `RequestVote`, and `VoteReply` for transitions and stale-message tests.
- [Raft simulator adapter](../../code/testkit/simulator/raft_peer.go) — Connect `RaftPeer` and `RaftTransport` to logical ticks and queued messages. Use the [memory store](../../code/internal/raft/log/state.go) while working on elections.
- [Heartbeat path](../../code/internal/raft/append.go) — Connect an empty append request to the heartbeat handlers. Extend the same path for entry payloads in Week 31.
- [Election scenarios](../../code/internal/raft/raft_test.go) — Complete `TestElectionWithDelayedVotes` using the [simulator](../../code/testkit/simulator/network.go).
