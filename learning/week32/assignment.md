# Week 32 assignment · Persistent Raft state

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read the Raft persistence requirements and crash-recovery discussion. Classify current term, votes, and log entries.
- **Day 2 · 2h** — Trace a vote grant and a successful append. Label each state change, persistence barrier, and reply.
- **Day 3 · 2h** — Implement durable term and vote updates and restore them before the restarted node handles messages.
- **Day 4 · 2h** — Persist log changes and define when an AppendEntries response is allowed. Add controlled crashes around durable updates.
- **Day 5 · 2h** — Crash before and after vote persistence and retry a competing candidate's request in the same term.
- **Day 6 · 2h** — Repeat around log persistence and replies. Check that acknowledged durable entries survive the restart.
- **Day 7 · 1h** — Defend the required ordering and demonstrate the failure that forgetting a vote could permit.

</details>

## Reading and preparation

### Watch

- [ ] Revisit the server-restart scenario. Interrupt it immediately after a follower votes and again after an append response. Write what the follower must remember in each case. [MIT 6.824, Lecture 6 · Fault Tolerance, Raft (1)](https://www.youtube.com/watch?v=64Zp3tzNbpE)

  **My notes or work** — _Write here or link to the requested work._

### Read and annotate

- [ ] Read Figure 2, PDF p. 4, and §5.5, PDF p. 10. For RequestVote and AppendEntries, put the persistent update, reply, crash, and restart on a timeline. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=4)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read §3.7–3.8, printed pp. 26–27. Make a recovery table for current term, voted-for candidate, log entries, application state, and per-follower progress. [Ongaro, Consensus: Bridging Theory and Practice (Stanford dissertation, 2014)](https://ongardie.net/var/blurbs/pubs/dissertation.pdf#page=43)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read §2.5, printed pp. 7–8. List the information a Paxos acceptor must retain across a restart before it can safely send a response. [Lamport, Paxos Made Simple (2001)](https://lamport.azurewebsites.net/pubs/paxos-simple.pdf#page=10)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] For each RPC, identify the last safe crash point before acknowledging the request and what a restarted server can infer from durable state.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Define the durable representation of current term, vote, and entries, and restore it before accepting new work.

- [ ] Coordinate voting and append responses with the persistence of state changes they rely on.

- [ ] Expose crash points immediately before and after the durable updates and the associated reply so tests can exercise both sides.

### Starter files and interfaces

- [ ] [Persistence boundary](../../code/internal/raft/log/state.go) — Implement `Open`, `FileStore.Load`, and `FileStore.Save` for term, vote, and entries. The snapshot field is reserved for Week 36.
- [ ] [Restart entry point](../../code/internal/raft/node.go) — Wire `NewNode` to `log.Store`. Identify precisely when the restored replica can accept messages again.
- [ ] [Voting decisions](../../code/internal/raft/elections.go) — Order durable updates against vote replies. Make the same ordering explicit in the [append handler](../../code/internal/raft/append.go).
- [ ] [Crash-window tests](../../code/internal/raft/raft_test.go) — Complete `TestVoteAndAppendCrashBoundaries` with restarts before and after persistence and before and after peer-visible replies.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 32 evaluation record](../docs/benchmarks/week32.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Crash just before and after persisting a vote. Restart in the same term and present vote requests from both the original and a competing candidate.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Crash around term changes and log updates. Compare the recovered term, vote, and log with the replies peers actually received.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Check that no term yields two granted votes by one node to different candidates and that a successful durable append acknowledgment cannot be forgotten merely by restarting.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Which fields must survive a crash, and which RPC responses depend on them?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Draw the two elections an incorrectly forgotten vote might enable. Why is persisting the vote only after replying insufficient?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/architecture/week32-raft-persistence-ordering.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Persist current term, voted-for candidate, and log entries, order durable updates before their required RPC replies, and test crash/restart behavior.

- [ ] [learning/docs/architecture/week32-raft-persistence-ordering.md](../docs/architecture/week32-raft-persistence-ordering.md) — Specify durable Raft fields and the required order of persistence and replies for voting and log changes.

- [ ] [learning/docs/benchmarks/week32.md](../docs/benchmarks/week32.md) — Record crash points on either side of persistence and check one-vote-per-term and acknowledged-log retention after restart.

## Tutor record

[Week 32 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Durable term and vote | Unassessed | | |
| Append acknowledgment boundary | Unassessed | | |
| Restart ordering | Unassessed | | |
| Crash-window evidence | Unassessed | | |

### Evidence log

Add a row for each diagnostic, practice attempt, independent check, or later recall. Mark any help used. Record the prediction before the run and the observed result afterward. For oral checks, quote or summarize the reasoning the learner actually gave.

| ID and date | Skill and check type | Prompt or prediction | Observed answer, output, or link | Help used | Verdict or level change |
| --- | --- | --- | --- | --- | --- |
| | | | | | |

### Session handoff

| Field | Saved state |
| --- | --- |
| Session date, stage, and chosen target | |
| Current focus and material covered | |
| Latest answer and associated evidence ID | |
| Exact pending question and answer status | |
| Observed misconception or missing evidence | |
| Next action or later recall | |

### Assessment outcome

**Integrative problem and verdict** — _Link to the evidence log and record the result._

**Deliverables and critical checks** — _Point to the submitted artifacts and any outstanding check._

**Skills to revisit** — _Name the weakest area supported by the evidence and when to check it again._

## Submit for review

**Open items or feedback requested** — _Name a question or unfinished item, if any._

When ready, ask me to review your submission by sending “Review `learning/week32/assignment.md` and the linked work.”
