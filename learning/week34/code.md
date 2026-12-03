# Code · Linearizable reads

> **Trace before building.** The committed order is PUT x=4 at index 8 then a read at 9. Your state machine has applied through 7. Which future event should wake the waiting reader?

Route reads through replicated log commands or log-ordered barriers and check their results during writes and leader failures.

- Order a read command or barrier through the replicated log. Define which applied state supplies the reply and how the result is associated with the waiting client.
- Use the temporary state machine from Week 33. Document the response behavior when the leader changes while a read is outstanding.
- Keep the initial implementation log ordered. Treat quorum-confirmed ReadIndex as a later optimization discussed in the reading.

## Starter files

- [Read entry point](../../code/internal/raft/reads.go) — Implement `Node.Read` with a replicated read command or log-ordered barrier and specify when the waiting client may receive the result.
- [Command and result types](../../code/internal/raft/commit.go) — Connect the client call to ordered application via `Propose`, `ApplyCommitted`, and `Result`.
- [Stale-leader scenario](../../code/internal/raft/raft_test.go) — Complete `TestReadAcrossLeaderChange` for both overlapping calls and a read that begins after a completed write.
