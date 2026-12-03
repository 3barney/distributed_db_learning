# Week 19 assignment · Recovery and atomic batches

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Revisit ARIES redo and checkpoints. Identify the evidence recovery needs to accept a complete batch.
- **Day 2 · 2h** — Trace a batch that updates multiple keys as it passes from the WAL into a memtable and an SSTable.
- **Day 3 · 2h** — Design and implement one record format for an atomic batch. Define how the decoder handles an incomplete record.
- **Day 4 · 2h** — Integrate batch replay with manifest selection, flushes, and compaction. Track which files the restart path trusts.
- **Day 5 · 2h** — Randomize crashes around flush transitions. Compare every recovered batch with its recorded acknowledgment.
- **Day 6 · 2h** — Repeat around compaction transitions and metadata publication. Check that every durably acknowledged batch is wholly visible.
- **Day 7 · 1h** — Document recovery authority and explain why deleting an old file too soon can break the recovery promise.

</details>

## Reading and preparation

### Watch

- [ ] Watch the ARIES restart walkthrough. Label the information needed at the start of analysis and redo. Then mark which steps correspond to the recovery responsibilities of your engine. [CMU 15-445, Fall 2025, lecture 22 · Database Recovery](https://www.youtube.com/watch?v=X2jc4qalNy0)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Mohan et al., *ARIES* (1992), printed pp. 121–126, covering the end of checkpoint processing and §§6–6.2 on restart, analysis, and redo. Trace how the last complete checkpoint limits the scan and how redo determines whether an update is already present. [ARIES paper](https://www.cs.cmu.edu/~15849g/readings/mohan92.pdf#page=28)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 7, printed pp. 223–232, “The Meaning of ACID” and “Single-Object and Multi-Object Operations.” Write separate definitions of atomicity and durability for one AtlasDB batch. [O’Reilly, chapter 7](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch07.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] For a batch that sets two keys, draw a failure before its complete WAL record, after the record is durable, and during a subsequent flush. List the legal recovered pairs. Name the evidence the WAL, manifest, and SSTables provide in each case.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Specify the boundaries and validity checks of a batch record. Define what replay does with an incomplete tail.

- [ ] Integrate record acceptance with memtable reconstruction and the live SSTables named by the recovered manifest.

- [ ] Add controllable crashes around flush and compaction transitions. Record when the client learned its batch was durable.

### Starter files and interfaces

- [ ] Define the on-disk representation behind `BatchRecord`, `EncodeBatch`, and `DecodeBatch`. Use the Week 11 WAL plus `DB.ApplyBatch`, `DB.Recover`, and the manifest to implement all-or-nothing replay. [Batch and recovery stubs](../../code/internal/storage/engine/recovery.go) · [Engine API](../../code/internal/storage/engine/engine.go) · [WAL](../../code/internal/storage/wal/log.go) · [Manifest](../../code/internal/storage/manifest/manifest.go)
- [ ] Extend `TestBatchRecovery` with recoveries on each side of flush and compaction publication. Save the failing seed and acknowledged batch IDs. [Engine tests](../../code/internal/storage/engine/engine_test.go) · [Crash harness](../../code/testkit/crash/faults.go)

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 19 evaluation record](../docs/benchmarks/week19.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Use uniquely identifiable multi-key batches so the recovered values can be checked together. Log the seed, acknowledgments, and crash point.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Repeat randomized crash/restart runs around flush and compaction, including the interval between publishing a replacement manifest and deleting superseded files.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Check that all durably acknowledged batches are represented in full under the operation history and no batch appears partly applied. Record ambiguous, unacknowledged outcomes separately.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Which durable structure identifies the live table set, and which supplies writes that still require replay?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Use a specific batch to show why the replacement manifest must survive restart before deleting the files it supersedes.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/architecture/week19-recovery-and-atomic-batches.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Integrate WAL replay, memtables, SSTables, and manifest recovery, with an atomic write-batch record and randomized crash/restart tests.

- [ ] [learning/docs/architecture/week19-recovery-and-atomic-batches.md](../docs/architecture/week19-recovery-and-atomic-batches.md) — Describe the batch record, its replay invariant, and the authority of the WAL and manifest at each recovery transition.

- [ ] [learning/docs/benchmarks/week19.md](../docs/benchmarks/week19.md) — Record randomized flush and compaction failures and check atomic visibility of acknowledged batches after restart.

## Tutor record

[Week 19 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Batch framing | Unassessed | | |
| Atomic recovery | Unassessed | | |
| Acknowledgment history | Unassessed | | |
| Crash reproduction | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week19/assignment.md` and the linked work.”
