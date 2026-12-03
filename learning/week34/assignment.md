# Week 34 assignment · Linearizable reads

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Raft's linearizable-read discussion and the relevant parts of Ongaro's dissertation. Trace a former leader serving a read.
- **Day 2 · 2h** — Define the read contract in terms of real-time precedence, quorum commitment, and applied state.
- **Day 3 · 2h** — Implement a read command or barrier ordered through the replicated log using the existing state machine.
- **Day 4 · 2h** — Tie the returned value to the read's position in the committed order and handle a leadership change while a read waits.
- **Day 5 · 2h** — Issue writes and reads concurrently with leader failures, capturing invocation, completion, value, and leader.
- **Day 6 · 2h** — Check completed histories against the single-key specification. In particular, test a read begun after an acknowledged write.
- **Day 7 · 1h** — Defend the log-ordered read path and explain why directly reading a former leader's local storage is unsafe.

</details>

## Reading and preparation

### Watch

- [ ] Revisit the real-time ordering examples. Draw a completed write to a new leader followed by a read sent to the old leader. Decide which result would make the history impossible to linearize. [Martin Kleppmann, Distributed Systems 7.2 · Linearizability](https://www.youtube.com/watch?v=noUNH3jDLC0)

  **My notes or work** — _Write here or link to the requested work._

### Read and annotate

- [ ] Read §8, PDF p. 13. Underline the two checks the authors introduce for read-only operations and identify the stale-leader case each check addresses. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=13)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read §6.4, printed pp. 72–73, through the quorum-confirmed read procedure and before §6.4.1 on leases. Mark the read index, leadership confirmation, and wait for local state-machine application. [Ongaro, Consensus: Bridging Theory and Practice (Stanford dissertation, 2014)](https://ongardie.net/var/blurbs/pubs/dissertation.pdf#page=89)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Draw the project’s first implementation, a read ordered in the log, beside the quorum-confirmed optimization. For each, show which event permits a reply after an earlier acknowledged write.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Order a read command or barrier through the replicated log. Define which applied state supplies the reply and how the result is associated with the waiting client.

- [ ] Use the temporary state machine from Week 33. Document the response behavior when the leader changes while a read is outstanding.

- [ ] Keep the initial implementation log ordered. Treat quorum-confirmed ReadIndex as a later optimization discussed in the reading.

### Starter files and interfaces

- [ ] [Read entry point](../../code/internal/raft/reads.go) — Implement `Node.Read` with a replicated read command or log-ordered barrier and specify when the waiting client may receive the result.
- [ ] [Command and result types](../../code/internal/raft/commit.go) — Connect the client call to ordered application via `Propose`, `ApplyCommitted`, and `Result`.
- [ ] [Stale-leader scenario](../../code/internal/raft/raft_test.go) — Complete `TestReadAcrossLeaderChange` for both overlapping calls and a read that begins after a completed write.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 34 evaluation record](../docs/benchmarks/week34.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Record invocations and completions while a writer and readers overlap with a leader failure. Track keys, values, terms, and client-visible replies.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] After a write completes, issue a read before any subsequent write. Check that it cannot return the earlier value, including on a former leader.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] For overlapping writes and reads, construct a legal sequential order that respects real-time precedence or record a counterexample. Do not mistake an overlapping operation for one that completed earlier.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] How can a former leader return stale data even when its local storage works correctly?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Where can a successful log-ordered read be placed in the operation history? Which guarantees would be missing from a direct local LSM read?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/architecture/week34-raft-linearizable-reads.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Route reads through replicated log commands or log-ordered barriers and check their results during writes and leader failures.

- [ ] [learning/docs/architecture/week34-raft-linearizable-reads.md](../docs/architecture/week34-raft-linearizable-reads.md) — Specify the linearizable read contract and justify the log ordering, quorum evidence, and applied state used for replies.

- [ ] [learning/docs/benchmarks/week34.md](../docs/benchmarks/week34.md) — Record overlapping reads, writes, and leader failures and check real-time precedence for the resulting histories.

## Tutor record

[Week 34 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Real-time read histories | Unassessed | | |
| Log-ordered reads | Unassessed | | |
| Former-leader behavior | Unassessed | | |
| Matching requests to results | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week34/assignment.md` and the linked work.”
