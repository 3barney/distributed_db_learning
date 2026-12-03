# Week 23 assignment · MVCC and snapshot reads

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read CMU's MVCC lectures and Berenson et al. Identify what a fixed snapshot should see in a version history.
- **Day 2 · 2h** — Draw the key versions, sequence numbers, and tombstones for two writes and a deletion around a snapshot.
- **Day 3 · 2h** — Extend internal keys with sequence numbers and implement reads at a snapshot handle's logical version.
- **Day 4 · 2h** — Track the oldest active snapshot and use it when deciding which versions compaction may retire.
- **Day 5 · 2h** — Open a snapshot, overwrite and delete keys, then compare its reads with current reads.
- **Day 6 · 2h** — Repeat with compaction and concurrent mutations. Check old and current views and record the effect of releasing a snapshot.
- **Day 7 · 1h** — Explain why old snapshots delay garbage collection and distinguish snapshot isolation from serializability.

</details>

## Reading and preparation

### Watch

- [ ] Watch the version storage and garbage collection segments. Pause at a version chain and choose which versions remain reachable from two active snapshots. [CMU 15-445, Fall 2025, lecture 20 · Multi-Version Concurrency Control](https://www.youtube.com/watch?v=tUFha9-DuSk)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Berenson et al., “A Critique of ANSI SQL Isolation Levels,” linked MSR-TR-95-51 PDF, pp. 8–10. Focus on snapshot visibility and the read-skew/write-skew histories. List a behavior a stable view rules out and a behavior a transaction using snapshot isolation may still permit. [Technical report](https://arxiv.org/pdf/cs/0701157#page=8)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 7, printed pp. 237–242, “Snapshot Isolation and Repeatable Read,” stopping at “Preventing Lost Updates.” Recreate a snapshot visibility decision from the version history in the text. [O’Reilly, chapter 7](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch07.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Give one key an initial value, overwrite it, then delete it. Place a snapshot between each pair of writes and mark the visible value at each snapshot. Decide which versions compaction must retain while the oldest snapshot is active and after its release.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Specify internal key ordering, including how sequence numbers position different versions of one user key.

- [ ] Give snapshot handles a stable view and track their lifetimes. Use snapshot sequence numbers for lookup through the existing storage layers.

- [ ] Teach compaction to preserve versions needed by active snapshots, including values hidden from the current view by a tombstone.

### Starter files and interfaces

- [ ] Implement `DB.Snapshot` and a concrete handle satisfying `mvcc.Snapshot`. Use the `Registry` methods to pin and release the snapshot’s sequence. Keep the existing internal entries and point/scan read paths aware of that sequence. [Snapshot contract and registry](../../code/internal/storage/mvcc/snapshot.go) · [Engine snapshot entry point](../../code/internal/storage/engine/concurrent.go) · [Versioned reads](../../code/internal/storage/engine/read.go)
- [ ] Use `Registry.Oldest` when filling in `RetainVersions`. Run `TestSnapshotRetention` with overlapping snapshots before and after compaction and handle release. [Retention policy](../../code/internal/storage/compaction/plan.go) · [Snapshot test](../../code/internal/storage/engine/engine_test.go)

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 23 evaluation record](../docs/benchmarks/week23.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Open a snapshot, overwrite one key and delete another, and query both the snapshot and the current view before and after compaction.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Create overlapping snapshots at different logical versions. Release the older handle, compact again, and verify that the remaining view is preserved.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Exercise reads during concurrent mutations. Compare each snapshot read with the corresponding prefix of a known sequence history.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Why can an overwritten value still be live for a snapshot? Use a tombstone in your example.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] How do snapshot isolation and serializability differ? Which behavior did your snapshot-handle tests actually establish?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/architecture/week23-mvcc-snapshots.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Add sequence numbers to internal keys, implement snapshot handles, and make compaction respect the oldest active snapshot.

- [ ] [learning/docs/architecture/week23-mvcc-snapshots.md](../docs/architecture/week23-mvcc-snapshots.md) — Document version ordering, snapshot visibility, version retention, and the limits of the supported isolation guarantee.

- [ ] [learning/docs/benchmarks/week23.md](../docs/benchmarks/week23.md) — Show old and current reads before and after overwrites, deletes, and snapshot-aware compaction.

## Tutor record

[Week 23 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Snapshot visibility | Unassessed | | |
| Version ordering | Unassessed | | |
| Compaction retention | Unassessed | | |
| Snapshot lifetime | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week23/assignment.md` and the linked work.”
