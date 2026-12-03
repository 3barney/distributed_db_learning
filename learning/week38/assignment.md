# Week 38 assignment · Integrate Raft with your LSM engine

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Review replicated state-machine application and the storage engine’s WAL recovery contract.
- **Day 2 · 2h** — Trace recovery using committed indices, the local last-applied index, and client deduplication records.
- **Day 3 · 2h** — Connect committed Raft entries to the LSM engine through its atomic batch path.
- **Day 4 · 2h** — Persist each mutation, its applied Raft index, and its deduplication result in one atomic batch.
- **Day 5 · 2h** — Crash between commit and apply, then between apply and response. Restart and retry each request.
- **Day 6 · 2h** — Exercise the three-replica release gates and check recorded single-key histories for linearizability.
- **Day 7 · 1h** — Write the recovery decision and defend how both logs participate in atlasdb-v0.5.

</details>

## Reading and preparation

### Watch

- [ ] At the replicated-state-machine example, trace one command through ordered delivery and application. Add a disk write under each replica and mark what would be visible immediately after a crash. [Martin Kleppmann, Distributed Systems 5.3 · State Machine Replication](https://www.youtube.com/watch?v=mlWOQuO55PE)

  **My notes or work** — _Write here or link to the requested work._

### Read and annotate

- [ ] Read §2, PDF pp. 1–2, and review Figure 2 on p. 4. On your drawing, label the committed Raft order, last applied index, and resulting application state. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=1)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read §5.2, printed pp. 57–58, then §5.3.3, printed pp. 60–61. Compare the author’s disk-backed state machine with your local LSM/WAL. Identify which local updates must become durable together to support replay. [Ongaro, Consensus: Bridging Theory and Practice (Stanford dissertation, 2014)](https://ongardie.net/var/blurbs/pubs/dissertation.pdf#page=74)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Reopen your Week 19 report’s recovery authority and batch rules. Choose one committed mutation and place it, the applied Raft index, and its client deduplication result in the same local durability boundary. [Week 19 recovery design](../docs/architecture/week19-recovery-and-atomic-batches.md)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Trace a crash after commitment but before application, and another after application but before reply. Label the durable evidence for replay and for returning the result of a retry.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Replace the in-memory state machine with the LSM engine on each replica. Keep the Raft log and the local engine WAL. Persist the mutations, their last-applied Raft index, and the corresponding client deduplication result in the same engine batch.

- [ ] Define restart behavior from the recovered batch boundary. Account for committed entries that still require application and for a retry after local application succeeded.

### Starter files and interfaces

- [ ] [Engine-backed state machine](../../code/internal/raft/lsm.go) — Implement `LSMMachine`, `AppliedBatch`, and `RecoverApplication`. Persist the user mutations, last-applied index and term, and retry outcome together through `storage.Engine.ApplyBatch`.
- [ ] [Raft and state-machine entry points](../../code/internal/raft/node.go) — Bind one `NewNode` to each replica’s own Raft store and LSM machine. Keep the Raft log and the engine WAL in their distinct roles.
- [ ] [Release and crash-window tests](../../code/internal/raft/raft_test.go) — Complete `TestDurableApplicationCrashWindows` and `TestThreeReplicaRelease`, including minority behavior, rejoining followers, and checkable client histories.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 38 evaluation record](../docs/benchmarks/week38.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Use one mutation with an observable repeated effect. Crash after the Raft entry commits and before state-machine application. On a separate run, crash after application and before the client reply. Recover, retry, and compare the applied index, client result, and logical state in both runs.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] In a three-replica group, stop one replica and check that the other two progress. Isolate a minority and verify it cannot commit. Rejoin the failed follower, verify catch-up, check acknowledged data after supported restarts, and run the linearizability checker on recorded histories.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Draw the commit, local batch, and reply boundaries and list the data that becomes durable at each one.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Explain each crash window with a concrete request and record the evidence supporting the choice to keep both logs.

  **My answer or report section** — _Write here or link to your explanation._

### Defend without notes

- [ ] What different recovery question does each log answer?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] How do the last-applied index and deduplication result prevent a missed or repeated effect after a crash?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] The atlasdb-v0.5 three-replica release candidate with replicated writes, leader election, snapshots, LSM-backed application, and repeatable recovery tests.

- [ ] [Raft and LSM recovery decision](../docs/decisions/week38-replicated-recovery.md) — Draw the commit, local batch, and reply boundaries and list the data that becomes durable at each one. Explain each crash window with a concrete request and record the evidence supporting the choice to keep both logs.

- [ ] [Week 38 evaluation record](../docs/benchmarks/week38.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

## Milestone 5 · Replicated database

- [ ] Release target **atlasdb-v0.5**. Demonstrate progress with two of three replicas, refusal to commit in a minority, catch-up of a recovered follower, persistence of acknowledged writes under supported crashes, and passing linearizability checks.

**Demonstration and critical checks** — _Link to the results that satisfy this checkpoint and identify any outstanding check._

The [assessment rubric](../docs/milestones.md#what-to-score) requires at least 80/100 and passing results on every critical correctness test.

## Tutor record

[Week 38 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Consensus and local durability | Unassessed | | |
| Atomic application batch | Unassessed | | |
| Recovery and retry identity | Unassessed | | |
| Release evidence under failure | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week38/assignment.md` and the linked work.”
