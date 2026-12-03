# Week 33 assignment · Commitment and state-machine application

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Raft sections 5.3–5.4. Trace direct commitment of an entry from the leader's current term.
- **Day 2 · 2h** — Compare an older-term entry on a majority with a current-term entry on a majority. Track which prefix the rules permit committing.
- **Day 3 · 2h** — Implement leader commit-index advancement using acknowledgments, replication progress, and the relevant entry terms.
- **Day 4 · 2h** — Apply committed commands in log order to an in-memory key-value state machine. Track commit index and last applied independently.
- **Day 5 · 2h** — Delay acknowledgments and create a minority partition. Check that the commit index never moves backward or advances unsafely.
- **Day 6 · 2h** — Replace the leader, heal the network, and compare state-machine contents and applied order across replicas.
- **Day 7 · 1h** — Explain older-term commitment and use two order-sensitive commands to defend applying the committed log in order.

</details>

## Reading and preparation

### Watch

- [ ] Use the discussion of log safety to predict the fate of an older-term entry seen on a majority. Record the additional evidence required to consider that entry committed. [MIT 6.824, Lecture 7 · Fault Tolerance, Raft (2)](https://www.youtube.com/watch?v=4r8Mz3MMivY)

  **My notes or work** — _Write here or link to the requested work._

### Read and annotate

- [ ] Read §§5.3–5.4, PDF pp. 6–9, especially Figure 8 on p. 8. Redraw the figure and mark which entry can advance the leader’s commit index directly at each stage. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=6)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read §3, printed pp. 8–11. Follow the use of successive consensus instances to order commands. Compare that sequence with the application order of a Raft log. [Lamport, Paxos Made Simple (2001)](https://lamport.azurewebsites.net/pubs/paxos-simple.pdf#page=11)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read printed pp. 348–351 on total-order broadcast. Relate delivery order to the behavior of replicas that execute the same sequence of commands. [Kleppmann, Designing Data-Intensive Applications, 1st ed. (2017), ch. 9](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch09.html)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Trace one old-term and one current-term majority. Write the replicated, committed, and applied prefix at each step and identify where client-visible effects occur.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Advance the leader's commit index using per-follower replication progress and the current-term rule. Communicate the resulting commit information to followers.

- [ ] Apply only committed commands, in index order, to an in-memory key-value state machine. Maintain a distinct last-applied index.

- [ ] Capture a trace of command, index, term, and observed state after application. Leave the LSM integration to Week 38.

### Starter files and interfaces

- [ ] [Commit and application boundary](../../code/internal/raft/commit.go) — Implement `AdvanceCommit`, `ApplyCommitted`, and `MemoryMachine.Apply`. Record the distinct committed and applied positions in [State](../../code/internal/raft/node.go).
- [ ] [Application scenarios](../../code/internal/raft/raft_test.go) — Complete `TestCommitAndApplyAcrossTerms`, retaining the actual term, index, command, and observed state after each application.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 33 evaluation record](../docs/benchmarks/week33.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Delay follower acknowledgments and isolate the leader in a minority. Trace the commit index after each event and check monotonicity.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Use a leader-replacement scenario with an older-term entry present on multiple replicas. Record when each entry may first be considered committed.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Heal the partition and compare applied entries in order and the resulting state for replicas that have applied the same prefix.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Why can a leader not count replicas and directly commit any older-term entry? Explain the distinction between direct and indirect commitment.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Why must a state machine apply commands in log order? Use two operations on the same key to demonstrate the consequence of swapping them.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/algorithms/week33-raft-commit-and-apply.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Implement Raft commit-index advancement and ordered application to a temporary in-memory key-value state machine.

- [ ] [learning/docs/algorithms/week33-raft-commit-and-apply.md](../docs/algorithms/week33-raft-commit-and-apply.md) — Document the commit rule, its treatment of older terms, and the in-order state-machine application contract.

- [ ] [learning/docs/benchmarks/week33.md](../docs/benchmarks/week33.md) — Record delayed acknowledgment, minority, and leader replacement traces, with commit and apply indexes across transitions.

## Tutor record

[Week 33 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Current-term commitment | Unassessed | | |
| Applied position | Unassessed | | |
| Agreement after catch-up | Unassessed | | |
| Minority progress | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week33/assignment.md` and the linked work.”
