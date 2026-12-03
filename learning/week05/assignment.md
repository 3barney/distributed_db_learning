# Week 5 assignment · Heaps, priority queues, and external sorting

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read about heap invariants and compare bottom-up heap construction with repeated insertion.
- **Day 2 · 2h** — Trace a K-way merge and sketch the block reads and writes for external sorting.
- **Day 3 · 2h** — Implement a binary min-heap and heap sort.
- **Day 4 · 2h** — Implement the K-way merge over sorted iterators and use it to merge sorted file runs.
- **Day 5 · 2h** — Build the external sort and check that the output preserves order and all input records.
- **Day 6 · 2h** — Sort a 100 MB file under a smaller memory budget. Measure I/O, temporary files, and elapsed time.
- **Day 7 · 1h** — Derive heap construction and K-way merge costs. Explain the role of sequential I/O.

</details>

## Reading and preparation

### Watch

- [ ] Watch [MIT 6.006, Lecture 8 · Binary Heaps](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/resources/lecture-8-binary-heaps/). Trace bottom-up heap construction on seven keys. Count how many nodes could move one level and how many could move two.

  **My notes or work** — _Write here or link to the requested work._

- [ ] Watch the external-merge-sort portion of [CMU 15-445, Fall 2025, Lecture 11 · Sorting & Aggregation Algorithms](https://www.youtube.com/watch?v=LzyKTpeIgts). Pause after the initial runs are formed and sketch the input and output buffers for the next merge pass.

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] In [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), read pp. 161–171 (§§6.1–6.4) and pp. 172–176 (start of §6.5). Adapt one max-heap example to a min-heap and identify exactly where a comparison changes. [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read PDF pp. 1–3 of the [CMU external sorting notes](https://15445.courses.cs.cmu.edu/fall2025/notes/11-sorting.pdf), concentrating on runs and merge passes. Trace a heap holding one candidate from each sorted input stream and tally the block transfers.

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Write a pass-by-pass prediction for the assigned 100 MB file under your chosen memory budget. Record the run count, merge fan-in, and when sequential reads or writes occur. Bring this prediction to your benchmark.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Implement a binary min-heap and heap sort. Check the heap invariant after a sequence of insertions and removals.

- [ ] Build a K-way merge over sorted iterators, including empty iterators, early exhaustion, and ties. Retain the iterator for the Week 16 multi-table merge.

- [ ] Build an external merge-sort program that generates bounded-memory sorted runs and merges them. Choose and document a memory budget below the file size.

### Starter files and interfaces

- [ ] [Heap and streaming merge](../../code/internal/algolab/heap/heap.go) — Implement `MinHeap[T]`, `HeapSort`, and `Merge` over the generic `Iterator[T]` contract. Reuse this merge contract in Week 16.
- [ ] [External sort](../../code/internal/algolab/heap/external.go) — Fill in `ExternalSort` and return measured I/O and temporary-file counts in `SortStats`.
- [ ] [External-sort command](../../code/internal/algolab/heap/cmd/extsort/main.go) — Wire the file paths and memory budget into `ExternalSort`. From `code/`, build the executable with `go build -o extsort ./internal/algolab/heap/cmd/extsort`.
- [ ] [Sort checks and 100 MB experiment](../../code/internal/algolab/heap/heap_test.go) — Complete the heap and merge checks. Use the benchmark entry for the memory-limited external sort.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 5 evaluation record](../docs/benchmarks/week05.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Sort a 100 MB file under the stated smaller memory budget. Record the file size, budget, run sizes, merge fan-in, and number of passes.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Measure bytes read, bytes written, temporary files, and elapsed time. State how the counters treat intermediate files.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Verify the result is ordered and contains every input record with its original multiplicity. Use a small reference sort to check duplicates and uneven run lengths.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

Prepare each answer using your implementation and results, then rehearse with your notes closed.

- [ ] Derive O(n) bottom-up heap construction using the number of nodes at each height.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Why does merging n records from k sorted streams take O(n log k) comparisons? Define n and k for your experiment.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Why is sequential I/O valuable? Explain a tradeoff in your run size or fan-in using the measured I/O.

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Submit the min-heap, heap sort, K-way merge iterator, bounded-memory external sort program, and ordering and record-preservation checks.

- [ ] [Heap construction and external merging](../docs/algorithms/week05-heaps-external-sort.md) — Show the heap construction and K-way merge derivations, the run layout, and the relationship between the memory budget and block I/O.

- [ ] [Week 5 evaluation record](../docs/benchmarks/week05.md) — Report the 100 MB experiment, memory budget, bytes read and written, temporary-file count, elapsed time, and output checks.

## Tutor record

[Week 5 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Heap operations and construction | Unassessed | | |
| K-way stream merging | Unassessed | | |
| Bounded-memory runs and passes | Unassessed | | |
| Preserving every record | Unassessed | | |
| Interpreting external-sort I/O | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week05/assignment.md` and the linked work.”
