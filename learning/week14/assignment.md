# Week 14 assignment · SSTable construction

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Bigtable’s account of SSTables and tablet storage.
- **Day 2 · 2h** — Specify sorted records, data blocks, checksums, and a footer that points to metadata.
- **Day 3 · 2h** — Build the immutable table writer with length-prefixed records and checksummed blocks.
- **Day 4 · 2h** — Build the reader and handle keys at the first and last position of a block.
- **Day 5 · 2h** — Generate SSTables containing 100,000 keys. Verify order and exact key/value reads.
- **Day 6 · 2h** — Exercise reads across block boundaries and corrupt blocks to test checksum detection.
- **Day 7 · 1h** — Document the format and explain immutable-file reasoning and lookup cost before indexing.

</details>

## Reading and preparation

### Watch

- [ ] Watch the log-structured storage segment. Pause at the first memtable flush and label the key order in the resulting file. [CMU 15-445, Fall 2025, lecture 5 · Database Storage II](https://www.youtube.com/watch?v=2_sTdS4h-bY)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 3, printed pp. 76–79, through the end of “SSTables and LSM-Trees.” Draw the ordering constraint on each run and describe what immutability buys the reader. [O’Reilly, chapter 3](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Chang et al., *Bigtable* (OSDI 2006), PDF pp. 3–4 on the SSTable format and p. 6, §5.3 on tablet serving. Trace opening an SSTable and fetching a value. Mark which metadata is read at open and which block is read on demand. [Bigtable paper](https://www.usenix.org/legacy/event/osdi06/tech/chang/chang.pdf#page=3)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Draw your proposed two-block SSTable, including each record’s length, checksum coverage, and footer offsets. Trace the last key in the first block and the first key in the second. Identify which steps would still work before you add a sparse index in Week 15.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Build an immutable sorted-string-table writer with data blocks and length-prefixed records. State the expected input ordering and how you handle violations.

- [ ] Write block checksums and a footer identifying metadata locations. Document field encodings, file-format version, and offsets relative to the file.

- [ ] Build a reader that validates blocks and retrieves exact records. Exercise empty and edge blocks as well as lookups spanning adjacent blocks.

### Starter files and interfaces

- [ ] Design the layout behind `BlockHandle` and `Footer`. Implement `NewWriter`, `Writer.Add`, `Writer.Finish`, `Open`, and the reader methods. Begin with direct reads of the sorted records. [SSTable writer and reader](../../code/internal/storage/sstable/table.go)
- [ ] Build a small known-format fixture before generating the 100,000-key table. Use `TestTableFormat` for exact reads and `TestCorruptBlock` for checksum detection. [Format tests](../../code/internal/storage/sstable/table_test.go)

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 14 evaluation record](../docs/benchmarks/week14.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Generate SSTables containing 100,000 keys. Verify the records are sorted and exact key/value reads agree with the inputs.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Read the last record of a block, the first of its neighbor, and missing keys near those boundaries. Record block sizes and selected keys.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Corrupt stored block bytes and confirm the reader detects the error. Capture one annotated file layout from a known test table.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

Prepare each answer using your implementation and results, then rehearse with your notes closed.

- [ ] Why are completed immutable files easier to reason about than in-place updates? Identify when that immutability begins in the writer’s lifecycle.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] What is the cost of locating a key in your current SSTable without an index? Account for access to blocks as well as records.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Trace how the reader finds metadata, validates a block, and recognizes a record boundary.

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Submit the SSTable writer, reader, file-format specification, format fixtures, exact-read tests, and block-corruption checks.

- [ ] [Immutable SSTable format](../docs/architecture/week14-sstable-format.md) — Specify the versioned record, block, checksum, and footer layout. Include an annotated file and explain the cost of unindexed reads.

- [ ] [Week 14 evaluation record](../docs/benchmarks/week14.md) — Report sortedness and exact reads for the 100,000-key tables, neighboring-block cases, and detection of deliberately damaged data.

## Tutor record

[Week 14 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Sorted record format | Unassessed | | |
| Block boundaries | Unassessed | | |
| Footer and offsets | Unassessed | | |
| Integrity checks | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week14/assignment.md` and the linked work.”
