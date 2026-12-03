# Week 13 assignment · LSM-tree theory and memtables

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read the original LSM-tree paper for its motivation, component structure, and write-cost model.
- **Day 2 · 2h** — Review the LevelDB implementation notes and trace how writes and tombstones enter an ordered memtable.
- **Day 3 · 2h** — Integrate the Week 6 skip list in place of the append-only database’s hash index.
- **Day 4 · 2h** — Add point lookups, overwrites, ordered iteration, and deletion tombstones to the memtable.
- **Day 5 · 2h** — Generate random insertion sequences and compare memtable ordering and visible values with a reference.
- **Day 6 · 2h** — Compare skip-list writes with the AVL and B+ tree prototypes on matching key sequences.
- **Day 7 · 1h** — Explain the LSM write tradeoff using the measurements and sketch the later read and compaction costs.

</details>

## Reading and preparation

### Watch

- [ ] Watch the log-structured merge-tree portion of [CMU 15-445, Fall 2024, Lecture 4 · Database Storage: Log-Structured Merge Trees & Tuples](https://www.youtube.com/watch?v=IHtVWGhG0Xg). Draw the in-memory and on-disk components. Trace a lookup after the same key has been updated in both.

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Read O’Neil et al., *The Log-Structured Merge-Tree*, authors’ PDF pp. 1–8 on the rolling merge and pp. 12–14, §3.2, on I/O costs. Diagram the two-component design. Explain how the number of changes merged per page alters the write cost and when that advantage shrinks. [Author’s paper](https://www.cs.umb.edu/~poneil/lsmtree.pdf)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read Martin Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 3, print pp. 76–78, “SSTables and LSM-Trees.” Trace the transition from an in-memory ordered structure to a sorted file. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read the “Log files” and “Sorted tables” sections of the [LevelDB implementation notes](https://github.com/google/leveldb/blob/main/doc/impl.md). Label where the WAL, memtable, and a deletion marker appear in your write and lookup traces.

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Trace an overwrite and a tombstone through the ordered memtable. Contrast the range iteration it enables with your Week 12 hash index. Predict one write benefit and one read or merge cost to investigate with the Week 13 comparison.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Replace the append-only database’s hash index with the Week 6 ordered skip list. Specify how the memtable represents a value and a deletion tombstone.

- [ ] Build point lookups and ordered iteration, with overwrites and tombstones. Decide what an internal iteration must retain for the later flush.

- [ ] Exercise repeated updates to the same key. Make the visible result and the internal tombstone representation distinguishable in your checks.

### Starter files and interfaces

- [ ] Implement `Table.Apply`, `Lookup`, and `Entries` on top of the Week 6 ordered list. Use `storage.Entry` to distinguish a stored tombstone from a key absent from this source. [Memtable](../../code/internal/storage/memtable/memtable.go) · [Skip list](../../code/internal/algolab/skiplist/list.go) · [Entry and Source contracts](../../code/internal/storage/storage.go)
- [ ] Connect this table to the Week 12 append-only database. Fill in `TestMemtableOrdering` and `BenchmarkMemtableAndTrees` for the ordering checks and the two prototype comparisons. [Week 12 database](../week12/code.md) · [Memtable test and benchmark](../../code/internal/storage/memtable/memtable_test.go)

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 13 evaluation record](../docs/benchmarks/week13.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Generate random insertion sequences and verify ordering against sorted reference keys. Include overwrites, deletion markers, and lookups for absent keys.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Compare skip-list writes against both AVL and B+ tree prototypes using identical inputs and a declared timing boundary. Record key distribution, size, and repetitions.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Trace one key through replacement and deletion. Confirm point lookup and iteration obey their respective visibility contracts.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

Prepare each answer using your implementation and results, then rehearse with your notes closed.

- [ ] Why can ordered in-memory buffering improve the path of writes into an LSM tree? What does the system pay in read amplification and compaction work?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] How does the skip list change the operations available to the database compared with the v0.1 hash index?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Which cost did your prototype comparison measure, and which disk-level LSM costs remain to be observed?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Submit the skip-list-backed memtable integrated with the database, point and iteration checks, and comparative prototype benchmarks.

- [ ] [LSM write path and ordered memtables](../docs/architecture/week13-lsm-memtable.md) — Draw the write path, specify tombstone and overwrite semantics, and explain the model linking write efficiency to read and compaction costs.

- [ ] [Week 13 evaluation record](../docs/benchmarks/week13.md) — Record the randomized ordering checks and matched write comparisons across the skip-list, AVL, and B+ tree implementations.

## Tutor record

[Week 13 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Ordered insertion | Unassessed | | |
| Point visibility | Unassessed | | |
| Tombstone propagation | Unassessed | | |
| Prototype comparison | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week13/assignment.md` and the linked work.”
