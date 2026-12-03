# Week 24 assignment · Atomic batches and isolation

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read CMU's transaction and logging lectures and revisit Berenson et al. Distinguish four guarantees using one batch history.
- **Day 2 · 2h** — Specify observable concurrency behavior for GET, PUT, CAS, DELETE, and BATCH on a single engine.
- **Day 3 · 2h** — Integrate batch publication with the mutation path so observers respect the chosen operation contract.
- **Day 4 · 2h** — Coordinate batch publication with durability and recovery. Identify the outcomes a crash can leave at each boundary.
- **Day 5 · 2h** — Interleave readers with batches. Use observations that can distinguish partial visibility from separate reads that straddle a commit.
- **Day 6 · 2h** — Test crash recovery and run the v0.3 gate for races, CAS increments, snapshots, and atomic batches.
- **Day 7 · 1h** — Defend the single-node contract and explain what guarantees an atomic write batch supplies.

</details>

## Reading and preparation

### Watch

- [ ] Watch CMU’s transaction properties and schedule examples, then revisit the WAL portion of its logging lecture. For one two-key batch, mark the moment of visibility separately from the durability barrier. [CMU 15-445, Fall 2025, lecture 17 · Concurrency Control Theory](https://www.youtube.com/watch?v=tMFAgvDViAI) · [CMU 15-445, Fall 2025, lecture 21 · Database Logging](https://www.youtube.com/watch?v=CedEy54pe3g)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Berenson et al., “A Critique of ANSI SQL Isolation Levels,” linked MSR-TR-95-51 PDF, pp. 2–4 and 9. Decode the paper’s history notation, then inspect the read-skew example A5A on PDF p. 9. Write an example where two independent reads straddle an atomic batch. [Technical report](https://arxiv.org/pdf/cs/0701157#page=2)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 7, printed pp. 223–232, focusing on multi-object updates. Distinguish what a concurrent reader can observe from what the database can recover after a crash. [O’Reilly, chapter 7](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch07.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Make a contract table for GET, PUT, CAS, DELETE, and BATCH. Give the expected old/new values for a snapshot spanning a batch and for a reader making two independent GETs. Identify the observation that would establish partial publication or partial recovery.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Write a per-operation contract for GET, PUT, CAS, DELETE, and BATCH. Define their interaction with concurrent readers and snapshot handles.

- [ ] Connect all-or-nothing batch publication to the serialized mutation path and to durable batch replay.

- [ ] Assemble the v0.3 release evidence from the race, conditional-update, snapshot, and recovery tests.

### Starter files and interfaces

- [ ] Complete the existing `DB.ApplyBatch` method alongside GET, PUT, DELETE, and CAS under one concurrency contract. Reuse `BatchRecord` for recovery and `Snapshot` when making an atomic observation of multiple keys. [Engine methods](../../code/internal/storage/engine/engine.go) · [CAS and snapshot entry points](../../code/internal/storage/engine/concurrent.go) · [Batch recovery](../../code/internal/storage/engine/recovery.go)
- [ ] Fill in `TestBatchIsolation` to observe batches across publication and restart. Rerun the CAS, snapshot, and concurrent workload tests for the milestone. [Integration test stubs](../../code/internal/storage/engine/engine_test.go)

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 24 evaluation record](../docs/benchmarks/week24.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Interleave concurrent reads and a batch that changes two related values. Use a single snapshot or other declared atomic observation when judging the pair.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Crash around the batch durability and publication boundaries. Restart and check that acknowledged batches recover in full and no recovered state contains half a batch.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Run the race detector, contended CAS counter, and snapshot-under-concurrent-mutation scenarios as part of the release gate.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Distinguish atomicity from durability for one batch that is visible before a crash. Explain where isolation and linearizability enter your operation contract.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Why does this batch API give fewer guarantees than arbitrary multi-statement serializable transactions?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/architecture/week24-single-node-operation-contracts.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Finish atlasdb-v0.3 with concurrent clients, atomic CAS, snapshot reads, and recoverable atomic write batches inside one engine.

- [ ] [learning/docs/architecture/week24-single-node-operation-contracts.md](../docs/architecture/week24-single-node-operation-contracts.md) — Write the concurrency and crash contract for each v0.3 operation and distinguish the four correctness properties with an example.

- [ ] [learning/docs/benchmarks/week24.md](../docs/benchmarks/week24.md) — Record the concurrent batch-visibility and crash-recovery results and the four v0.3 exit checks.

## Milestone 3 · Concurrent single-node database

- [ ] The release target is **atlasdb-v0.3**, with concurrent clients, atomic conditional operations, snapshot reads, and recoverable atomic batches.

- [ ] Race-detector tests pass.

- [ ] CAS increments have no lost updates.

- [ ] Snapshots preserve their view during concurrent mutations.

- [ ] Atomic batches recover according to the documented contract.

**Demonstration and critical checks** — _Link to the results that satisfy this checkpoint and identify any outstanding check._

The [assessment rubric](../docs/milestones.md#what-to-score) requires at least 80/100 and passing results on every critical correctness test.

## Tutor record

[Week 24 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Batch observation | Unassessed | | |
| Concurrent publication | Unassessed | | |
| Batch recovery | Unassessed | | |
| Release evidence | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week24/assignment.md` and the linked work.”
