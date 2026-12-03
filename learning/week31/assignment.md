# Week 31 assignment · Log replication

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Raft section 5.3. Label a log by index, term, and command and state the log-matching property.
- **Day 2 · 2h** — Draw one follower behind the leader and another with a conflicting uncommitted suffix.
- **Day 3 · 2h** — Implement AppendEntries and its prefix consistency checks for followers.
- **Day 4 · 2h** — Track leader replication progress per follower and reconcile conflicts while preserving the committed prefix.
- **Day 5 · 2h** — Construct conflicting uncommitted logs and elect a new leader. Deliver replication messages in the simulator.
- **Day 6 · 2h** — Allow communication to resume. Check that the followers converge without overwriting committed entries.
- **Day 7 · 1h** — Explain log matching and distinguish a successful append at a replica from proof of commitment.

</details>

## Reading and preparation

### Watch

- [ ] Follow a client command from leader to follower. At the first disagreement about the existing log, draw the previous-index and previous-term pair the follower receives. [MIT 6.824, Lecture 6 · Fault Tolerance, Raft (1)](https://www.youtube.com/watch?v=64Zp3tzNbpE)

  **My notes or work** — _Write here or link to the requested work._

### Read and annotate

- [ ] Read §5.3, PDF pp. 6–8, with Figures 6 and 7. Choose a divergent follower in Figure 7 and draw the consistency checks needed to locate the last shared entry. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=6)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read §2.2, printed pp. 2–6. Trace a numbered proposal through prepare and accept and identify what an accept response tells the proposer. Compare that evidence with one AppendEntries success response. [Lamport, Paxos Made Simple (2001)](https://lamport.azurewebsites.net/pubs/paxos-simple.pdf#page=5)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read printed pp. 158–160 on replication-log representations. Identify what a Raft command records at the abstraction level used by your state machine. [Kleppmann, Designing Data-Intensive Applications, 1st ed. (2017), ch. 5](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch05.html)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Prepare a three-column trace for follower response, leader estimate of follower progress, and evidence of commitment. Mark the entries a follower may replace.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Define AppendEntries requests and responses and their term handling. Check predecessor information before changing the follower log.

- [ ] Resolve conflicting uncommitted suffixes and record successful matches. Keep per-follower progress on the leader so lagging logs can catch up.

- [ ] Use the existing simulator for message delay, retries, and leader changes. Track the committed prefix separately from entries accepted by individual followers.

### Starter files and interfaces

- [ ] [AppendEntries messages](../../code/internal/raft/replication/append.go) — Use `AppendEntries`, `AppendReply`, and `Progress` to represent the predecessor check, accepted prefix, and per-follower position.
- [ ] [Leader and follower handlers](../../code/internal/raft/append.go) — Implement `ReplicateTo`, `HandleAppend`, and `HandleAppendReply`. Use the original request to interpret a delayed response.
- [ ] [Divergent log scenario](../../code/internal/raft/raft_test.go) — Complete `TestConflictRepairPreservesCommittedPrefix`. Retain a trace of the prefix before and after each repair.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 31 evaluation record](../docs/benchmarks/week31.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Construct followers with a missing prefix match or conflicting uncommitted entries and a shared committed prefix.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Elect an eligible new leader, deliver AppendEntries to each follower, and record rejects, retries, and successes.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] After communication recovers, compare complete logs. At every step compare committed entries by index, term, and command with the original committed prefix.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] If two logs contain an entry with the same index and term, what earlier entries must match? Use a trace to defend the property.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] What does a successful follower append establish about replication, and what evidence is still needed before reporting commitment?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/algorithms/week31-raft-log-replication.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Implement AppendEntries, prefix consistency checks, uncommitted conflict handling, and leader-side per-follower replication progress.

- [ ] [learning/docs/algorithms/week31-raft-log-replication.md](../docs/algorithms/week31-raft-log-replication.md) — Describe AppendEntries consistency, conflict repair, and per-follower progress using a concrete divergent-log trace.

- [ ] [learning/docs/benchmarks/week31.md](../docs/benchmarks/week31.md) — Show eventual convergence after a leader change and the preservation of the committed prefix throughout repair.

## Tutor record

[Week 31 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Predecessor matching | Unassessed | | |
| Conflict repair | Unassessed | | |
| Per-follower progress | Unassessed | | |
| Committed-prefix checks | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week31/assignment.md` and the linked work.”
