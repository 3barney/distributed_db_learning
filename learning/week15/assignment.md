# Week 15 assignment · Sparse indexes and Bloom filters

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Revisit Bloom’s membership model and Bigtable’s use of SSTables.
- **Day 2 · 2h** — Trace sparse index entries and locate candidate blocks at boundary keys.
- **Day 3 · 2h** — Add the sparse block index and use it to select a candidate data block.
- **Day 4 · 2h** — Integrate a serialized Bloom filter into each SSTable and exercise positive and negative lookups.
- **Day 5 · 2h** — Compare exact lookup results with filtering enabled and disabled for present and absent keys.
- **Day 6 · 2h** — Measure block reads across several bits-per-key settings and record false positives.
- **Day 7 · 1h** — Explain why a sparse index suffices and when filters save data-block reads.

</details>

## Reading and preparation

### Watch

- [ ] Watch the Bloom filter segment. At the bit-array example, predict the result of one present-key probe and one absent-key probe before the lecturer queries the filter. [CMU 15-445, Fall 2025, lecture 9 · Indexes & Filters II](https://www.youtube.com/watch?v=PjST2n7abAY)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Bloom, “Space/Time Trade-offs in Hash Coding with Allowable Errors” (1970), printed pp. 422–425. Identify the membership error the scheme permits and the costs the author measures. [Bloom paper](https://crystal.uta.edu/~mcguigan/cse6350/papers/Bloom.pdf)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Chang et al., *Bigtable* (2006), PDF pp. 3–4 on the block index and p. 7, “Bloom filters.” Mark where an absent key can avoid an SSTable read and what a positive filter result leaves to check. [Bigtable paper](https://www.usenix.org/legacy/event/osdi06/tech/chang/chang.pdf#page=7)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 3, printed pp. 76–79. Use the sparse-index example to choose a representative key for each of three sorted blocks. [O’Reilly, chapter 3](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Trace three lookups through your Week 14 layout: equality at a block boundary, a true negative, and a false positive. For each, count the candidate blocks and predict the effect of changing bits per key.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Add a sparse block index per SSTable. Update the writer, reader, and metadata locations to agree on the index format and boundary convention.

- [ ] Store the Bloom filter with each table, using the Week 9 membership semantics. Route lookups through the filter and index and confirm any potential match against actual key bytes.

- [ ] Instrument data-block reads and provide a way to compare otherwise equivalent lookups with filtering on and off.

### Starter files and interfaces

- [ ] Implement `SparseIndex.Candidate` and `Reader.Stats`. Connect the block index and Week 9 Bloom serialization to the table writer and reader. `Options.BitsPerKey` controls filter construction and the `useBloom` argument to `Open` controls use at lookup time. [Sparse index](../../code/internal/storage/sstable/index.go) · [Table I/O](../../code/internal/storage/sstable/table.go) · [Bloom filter](../../code/internal/algolab/bloom/filter.go)
- [ ] Fill in `TestIndexBoundaries` and `BenchmarkIndexedLookup` to compare exact results and data-block reads. [SSTable checks and benchmarks](../../code/internal/storage/sstable/table_test.go)

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 15 evaluation record](../docs/benchmarks/week15.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] For known-present and known-absent keys, verify exact results with filtering enabled and disabled. Include boundary and between-block keys.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Measure data-block reads for hits and misses separately in both modes. Keep the table, query sets, and cache assumptions consistent.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Repeat for several bits-per-key settings. Report the size of each filter, false positives, and block reads per class of lookup.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

Prepare each answer using your implementation and results, then rehearse with your notes closed.

- [ ] Why is a sparse index enough for sorted blocks? Use the key-boundary convention in your own implementation.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Why do Bloom filters tend to benefit unsuccessful lookups more than successful ones? Relate the argument to both block-read measurements.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] What space and read-cost tradeoff did the different bits-per-key settings exhibit?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Submit the per-table sparse index and Bloom filter, lookup path, format updates, boundary checks, and block-read measurements.

- [ ] [SSTable block index and Bloom filter](../docs/architecture/week15-sstable-lookup.md) — Document the sparse-index convention, filter and metadata layout, lookup sequence, and the space/read tradeoff.

- [ ] [Week 15 evaluation record](../docs/benchmarks/week15.md) — Report exact lookup checks and block reads for present and absent keys with filtering on and off across several bits-per-key settings.

## Tutor record

[Week 15 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Sparse index routing | Unassessed | | |
| Bloom membership | Unassessed | | |
| Exact key checks | Unassessed | | |
| Read amplification | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week15/assignment.md` and the linked work.”
