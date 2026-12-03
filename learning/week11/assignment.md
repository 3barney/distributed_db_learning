# Week 11 assignment · Write-ahead logging and crash consistency

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read ARIES for motivation, redo and undo, and the recovery architecture.
- **Day 2 · 2h** — Map volatile and durable state, checkpoints, and persistence barriers onto a write acknowledgment.
- **Day 3 · 2h** — Build WAL append and flush operations using checksummed records.
- **Day 4 · 2h** — Add replay and truncated-tail detection. Define the contract at each failure boundary.
- **Day 5 · 2h** — Inject failures around header, payload, checksum, and flush writes. Reopen the log after each failure.
- **Day 6 · 2h** — Compare recovered records with acknowledged durable writes and verify incomplete records are skipped or rejected.
- **Day 7 · 1h** — Defend the acknowledgment rule and explain the assumptions behind fsync.

</details>

## Reading and preparation

### Watch

- [ ] Watch the write-ahead logging and checkpoint portions of [CMU 15-445, Fall 2025, Lecture 21 · Database Logging](https://www.youtube.com/watch?v=CedEy54pe3g). Draw a timeline with log append, sync, data update, and acknowledgment. Mark what each crash boundary could leave on disk.

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Read Mohan et al. (1992), *ARIES*, PDF pp. 1–3 for the problem and pp. 16–19 for §3, the recovery overview. Distinguish the jobs of analysis, redo, and undo. Circle the parts that apply to AtlasDB’s append-and-replay WAL. [ARIES paper](https://web.eecs.umich.edu/~prabal/teaching/resources/eecs582/mohan92aries.pdf)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read [OSTEP v1.10, “Interlude: Files and Directories”](https://pages.cs.wisc.edu/~remzi/OSTEP/file-intro.pdf), chapter 39, chapter-PDF pp. 11–13, focusing on §39.7 and the fsync example. Identify the persistence barrier and the assumption the authors make about the storage stack.

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Trace a torn final record alongside a complete flushed record. State the replay decision for both and distinguish a process kill from a loss of power. Record which boundary your failure-injection tests exercise and which durability assumptions they leave untested.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Build WAL append, flush, and replay operations with record checksums. Specify when an append can be acknowledged as durable.

- [ ] Detect a truncated final record. Define how replay distinguishes a clean end, an incomplete tail, and a checksum failure.

- [ ] Expose controllable failure points in test I/O around the header, payload, checksum, and flush barrier so that the same recovery case can be replayed.

### Starter files and interfaces

- [ ] [WAL and injectable file](../../code/internal/storage/wal/log.go) — Implement `Open`, `OpenFile`, `Append`, `Flush`, and `Replay`. `ReplayResult` records the valid prefix. `File` lets your test substitute a failing writer or sync barrier.
- [ ] [Record codec](../../code/internal/storage/codec/record.go) — Reuse the Week 10 format and its validation when appending and replaying.
- [ ] [Crash cases](../../code/internal/storage/wal/log_test.go) — Add a test double for `File` and exercise each write and flush boundary. Compare the recovered prefix with acknowledged records.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 11 evaluation record](../docs/benchmarks/week11.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Inject failures after header writes, payload writes, checksum writes, and immediately before and after flush completion. Reopen a fresh instance for each case.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Track acknowledged durable records separately from unacknowledged records. Verify that all acknowledged records survive according to the failure model and that incomplete records are never applied.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Record the injected position, acknowledgment status, expected recovery behavior, and replayed records. State the limitations of a process-restart test for power-failure claims.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

Prepare each answer using your implementation and results, then rehearse with your notes closed.

- [ ] What does a successful `fsync` let your implementation promise, and which assumptions concern the OS or storage hardware?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Why must a durable acknowledgment follow its required barrier? Show a failure trace where reversing those events breaks the promise.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] How do checksums and tail detection guide redo during replay?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Submit the WAL append/flush/replay operations, checksum and truncated-tail handling, and deterministic failure-boundary tests.

- [ ] [WAL durability and replay](../docs/architecture/week11-wal-recovery.md) — Draw the persistence and acknowledgment sequence, state the failure assumptions, and document replay rules for a clean log and partial tail.

- [ ] [Week 11 evaluation record](../docs/benchmarks/week11.md) — Give a failure matrix spanning header, payload, checksum, and flush boundaries. Show that durable acknowledgments survive and incomplete records are never applied.

## Tutor record

[Week 11 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Appending and flush barriers | Unassessed | | |
| Replay of the valid prefix | Unassessed | | |
| Checksum and tail policies | Unassessed | | |
| Failure injection | Unassessed | | |
| Interpreting recovery evidence | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week11/assignment.md` and the linked work.”
