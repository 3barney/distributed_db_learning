# Code · Replicated state machines and Raft theory

> **Trace before building.** All three replicas applied index 1. Only A appended index 2 before it lost contact. Which Raft positions would you mark for A on paper?

Define the Raft state structures and produce hand-worked election, leader-change, and conflicting-log traces before adding networked behavior.

- Define the state needed for current term, candidate voted for in this term, and log entries carrying their term and command.
- Define commit index and last applied, then define the leader's per-follower replication progress. Choose index conventions and record their boundary cases.
- State the target single-shard contracts before implementation, including the failure assumptions, when a write may be acknowledged, and which operations a minority can complete.

## Starter files

- [Node, configuration, and observed state](../../code/internal/raft/node.go) — Annotate `Config`, `State`, and `Node` for a three-member group. Write down your index convention before changing a handler.
- [Durable fields and log entries](../../code/internal/raft/log/state.go) — Use `State` and `Entry` to label the term, vote, and command history in each paper trace. Implement persistence in Week 32.
- [Roles and vote messages](../../code/internal/raft/election/vote.go) — Mark each node’s role and identify the term and last-log position in its election.
- [Leader progress and append messages](../../code/internal/raft/replication/append.go) — Fill in `Progress` for each follower on paper and distinguish accepted entries from the committed prefix.
