# Week 16 assignment · Multi-table reads and merge iterators

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read LevelDB’s notes on reads, sequence numbers, and table organization.
- **Day 2 · 2h** — Trace overlapping tables by hand with duplicate keys, overwrites, and a tombstone.
- **Day 3 · 2h** — Define version ordering and build a merged iterator over the memtable and multiple SSTables.
- **Day 4 · 2h** — Reuse the Week 5 K-way merge heap and resolve duplicates and deletes in GET and scans.
- **Day 5 · 2h** — Generate overlapping key ranges and randomized overwrites and compare point reads with a reference.
- **Day 6 · 2h** — Compare ordered scans with the latest visible key/value sequence, including covered old values.
- **Day 7 · 1h** — Explain version priority, tombstones, and why older versions may remain on disk.

</details>

## Reading and preparation

### Watch

- [ ] Watch the external merge-sort segment on K-way merging. Pause with three ordered runs open and record the current head of each after every output item. [CMU 15-445, Fall 2025, lecture 11 · Sorting & Aggregations Algorithms](https://www.youtube.com/watch?v=LzyKTpeIgts)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Read “Log files” and “Sorted tables” in LevelDB’s implementation notes. Mark which sources may overlap. Then read “Iteration” and “Snapshots” in its user guide and write down what a reader may observe while writes continue. [Implementation notes](https://github.com/google/leveldb/blob/main/doc/impl.md#sorted-tables) · [Iteration and snapshots](https://github.com/google/leveldb/blob/main/doc/index.md#iteration)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 3, printed pp. 76–78. Start from the sorted-run merge and identify what extra information AtlasDB needs when the same user key has multiple versions. [O’Reilly, chapter 3](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Work a three-source example with versions of one key at sequence numbers 3, 7, and 9. Make 7 a tombstone. Trace GET and an ordered scan at visibility bounds 6, 8, and 9. Keep the heap’s head selection separate from the rule for emitting a user key. Link the example to your Week 5 merge notes.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Build a merged iterator across the mutable memtable and multiple immutable SSTables using the K-way merge heap from Week 5. Specify key and version order.

- [ ] When several sources contain one key, resolve their versions, including deletion tombstones. Ensure GET and ordered scans agree on the latest visible version.

- [ ] Advance all relevant sources past a consumed key. Exercise exhaustion, disjoint and overlapping ranges, and deletes followed by reinsertion.

### Starter files and interfaces

- [ ] Implement `LookupVisible` and `MergeVisible`. Each internal source produces entries with a sequence and tombstone. Adapt its iterator to the Week 5 heap merge, then expose only the user-visible result through `storage.Iterator`. [Engine read path](../../code/internal/storage/engine/read.go) · [Record and iterator contracts](../../code/internal/storage/storage.go) · [Week 5 heap merge](../../code/internal/algolab/heap/heap.go)
- [ ] Use `TestMergedReads` to check GET and SCAN against the same independent history. [Engine tests](../../code/internal/storage/engine/engine_test.go)

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 16 evaluation record](../docs/benchmarks/week16.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Generate several tables with overlapping key ranges, random overwrites, and deletions. Retain the write history and compute the latest expected value per key independently.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Check GET against that reference for every selected key, including one whose newest version is a tombstone.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Compare ordered scans against sorted visible reference keys and values. Check that duplicates do not leak and neither point reads nor scans revive older deleted values.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

Prepare each answer using your implementation and results, then rehearse with your notes closed.

- [ ] Why is timestamp or sequence-number ordering essential across tables? Give a trace in which physical iteration order alone would choose the wrong value.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] When must an old version or a tombstone remain on disk even though the current read hides it?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] How does the Week 5 merge change when streams may contain different versions of the same logical key?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Submit the multi-source read path, merged iterator using the Week 5 heap, and reference-based GET and ordered-scan checks.

- [ ] [Versioned reads and merged iteration](../docs/architecture/week16-merge-iterators.md) — Specify key and version order, tombstone handling, and the agreement between point reads and scans. Include an overlapping-table trace.

- [ ] [Week 16 evaluation record](../docs/benchmarks/week16.md) — Record overlapping-range workloads, randomized overwrite seeds, and exact point and ordered-scan comparisons against latest visible versions.

## Tutor record

[Week 16 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Version resolution | Unassessed | | |
| Merge cursor progress | Unassessed | | |
| Deletion and reinsertion | Unassessed | | |
| Independent reference check | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week16/assignment.md` and the linked work.”
