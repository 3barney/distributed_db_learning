# Code · Retries, request identity, and idempotency

> **Trace before building.** M/12 changes x from red to blue and loses its reply. Another client later sets x to green. What would your new leader need in order to answer M/12 again?

1. Specify the scope and ordering of request sequence numbers, how many requests a client may have outstanding, and how long it may retry. Decide what a retry must receive when the first reply was lost.
2. Give each logical request one identity across attempts. In the state machine, associate the deduplication record with the applied result. Include the result of a conditional update so a retry can recover its original outcome.

## Expected result

An AtlasDB client that retries mutations with a stable identity and a replicated state machine that records the outcomes needed for deduplication. Exercise it with the cases in the [evaluation guide](evaluate.md).

## Starter files

- [Client retry and outcome types](../../code/internal/raft/retries.go) — Fill in `Client.Prepare`, `Client.Submit`, and `MemoryMachine.LookupOutcome`. Define what identity and result survive a change of leader.
- [Replicated operation](../../code/internal/raft/commit.go) — Use `Command.Request` and `Result.Swapped` to represent a CAS and its original outcome during application.
- [Lost-reply scenario](../../code/internal/raft/raft_test.go) — Complete `TestRetryAfterCommitAndLostReply`, distinguishing a retry of a committed CAS from a new operation with the same arguments.
