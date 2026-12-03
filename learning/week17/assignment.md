# Week 17 assignment · Flushes and metadata manifests

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read the LSM-tree paper on component transitions. Draw the states of one memtable from its first write through retirement.
- **Day 2 · 2h** — Trace LevelDB's MANIFEST and recovery design. Identify which record or file lets a restart find each acknowledged write.
- **Day 3 · 2h** — Add a memtable-size threshold and rotate a full memtable while retaining it for reads and flushing.
- **Day 4 · 2h** — Write and synchronize the SSTable, publish its membership in the manifest, and specify when the old log can be reclaimed.
- **Day 5 · 2h** — Interrupt a flush before SSTable completion and after file synchronization. Compare recovered keys with acknowledged writes.
- **Day 6 · 2h** — Interrupt manifest replacement and obsolete-log cleanup. Record which files recovery chooses and which can be retired.
- **Day 7 · 1h** — Defend the order of flush, metadata publication, and cleanup with a restart trace.

</details>

## Reading and preparation

### Watch

- [ ] Watch the write-ahead logging and checkpoint segments. Draw the points where memory state, synchronized data, and recovery metadata can disagree after a crash. [CMU 15-445, Fall 2025, lecture 21 · Database Logging](https://www.youtube.com/watch?v=CedEy54pe3g)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] O’Neil et al., *The Log-Structured Merge-Tree* (1996), PDF pp. 5–7, especially §2.1 and its rolling-merge example. Follow one entry from the memory component to a disk block. [Paper](https://dsf.berkeley.edu/cs286/papers/lsm-acta1996.pdf#page=5)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read “Manifest,” “Current,” “Level 0,” and “Recovery” in the LevelDB implementation notes. Record the filename or metadata record that recovery consults at each step. [LevelDB implementation notes](https://github.com/google/leveldb/blob/main/doc/impl.md#manifest)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 3, printed pp. 77–79. Locate the discussion of flushing memtables and rebuilding the in-memory table after a crash. Mark which artifact preserves each outstanding write. [O’Reilly, chapter 3](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Draw a flush timeline with columns for a running reader and a restarting process. Stop the timeline before SSTable completion, after file sync, during manifest publication, and before old-log cleanup. For each stop, identify the recoverable representation of an acknowledged write.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Choose the size measure and threshold that make a flush reproducible on a small input.

- [ ] Keep an immutable memtable available while the new writable memtable accepts updates. Specify how readers resolve a key present in both.

- [ ] Write the table, publish the new live-file set durably, and tie log cleanup to that sequence. Put a controllable interruption point at each transition.

### Starter files and interfaces

- [ ] Use `Table.SizeBytes`, `Options.MemtableBytes`, `DB.RotateMemtable`, and `DB.Flush` for threshold selection, rotation, and flush. Mark persistence transitions with `Options.OnBoundary`. [Memtable](../../code/internal/storage/memtable/memtable.go) · [Engine options](../../code/internal/storage/engine/engine.go) · [Flush entry points](../../code/internal/storage/engine/maintenance.go)
- [ ] Implement `Manifest` encoding, loading, and publication to record live SSTables and WALs needed for replay. Exercise the four interruptions in `TestFlushInterruption`. [Manifest](../../code/internal/storage/manifest/manifest.go) · [Crash harness](../../code/testkit/crash/faults.go) · [Engine tests](../../code/internal/storage/engine/engine_test.go)

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 17 evaluation record](../docs/benchmarks/week17.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Write a mix of overwrites and deletes, and label which operations the engine acknowledged as durable before each interruption.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Restart separately before SSTable completion, after file synchronization, during manifest replacement, and before obsolete-log cleanup.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Record the selected manifest, live tables, and replayed log. Compare recovered reads against the acknowledged history and check that deleted keys stay deleted.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] What would the engine read after restarting with a complete SSTable that its manifest does not yet name?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Which durable event makes the old log dispensable? Explain how a stale or partial metadata update could otherwise lose a key.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/architecture/week17-flush-and-manifest.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Extend the engine with threshold-triggered rotation, SSTable flushes, a live-file manifest, recovery, and crash tests at publication boundaries.

- [ ] [learning/docs/architecture/week17-flush-and-manifest.md](../docs/architecture/week17-flush-and-manifest.md) — Draw the publication sequence and justify the earliest safe point for retiring the memtable and its log.

- [ ] [learning/docs/benchmarks/week17.md](../docs/benchmarks/week17.md) — Record four interrupted flushes and the data and file set observed after each restart.

## Tutor record

[Week 17 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Memtable rotation | Unassessed | | |
| Persistent file selection | Unassessed | | |
| Manifest publication | Unassessed | | |
| Crash experiment | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week17/assignment.md` and the linked work.”
