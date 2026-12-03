# Week 20 assignment · Storage-engine integration and benchmarks

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Review LevelDB's implementation notes. Map reads, writes, flushes, recovery, and compaction to the components of your engine.
- **Day 2 · 2h** — Specify Get, Put, Delete, ApplyBatch, Scan, and Close. Record the meanings of bounds, missing keys, and errors.
- **Day 3 · 2h** — Complete the integrated storage API and make the SSTable and manifest binary format specifications match their versioned encodings.
- **Day 4 · 2h** — Prepare repeatable benchmark commands for sequential and random writes, present and missing reads, and range scans.
- **Day 5 · 2h** — Run randomized reference-model tests and interrupt flush and compaction. Check acknowledged data after restart.
- **Day 6 · 2h** — Run the benchmark suite and measure recovery time, memory use, and physical bytes written per logical byte.
- **Day 7 · 1h** — Assemble the v0.2 evidence and defend the choice of LSM storage for the measured workload.

</details>

## Reading and preparation

### Watch

- [ ] Watch the FAST ’20 presentation on measuring real RocksDB workloads. Record one difference between workloads that would be hidden by a single throughput number, then carry that distinction into your AtlasDB experiment. [Cao et al. · Characterizing, Modeling, and Benchmarking RocksDB Key-Value Workloads at Facebook](https://www.youtube.com/watch?v=MZTSjBERXVc)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Review “Log files,” “Sorted tables,” “Compactions,” and “Recovery” in the LevelDB implementation notes. Make a two-column trace for LevelDB and AtlasDB covering a write, a missing-key read, and a restart. [LevelDB implementation notes](https://github.com/google/leveldb/blob/main/doc/impl.md#log-files)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 3, printed pp. 76–79 and 83–85. Revisit the LSM layout and the B-tree comparison. Predict which design better fits your expected workload and identify a measurement that could reverse your choice. [O’Reilly, chapter 3](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Make a benchmark matrix covering sequential and random writes, present and missing point reads, range scans, restart time, memory, and bytes written per logical byte. For each row, specify the input and unit. Check that your written SSTable and manifest formats let a fresh reader locate a version and decode a record.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Expose the storage contract below and define an Iterator contract, scan bounds, and error behavior. Keep client identity and routing in the later distributed layer.

- [ ] Document the on-disk fields, sizes or encodings, versions, and framing of each SSTable and manifest format you produce.

- [ ] Finish the v0.2 integration and provide repeatable commands for the specified workloads and recovery measurements.

### Starter files and interfaces

- [ ] The editable `storage.Engine`, `Mutation`, and `Iterator` contracts live in one Go file. `engine.Open` and `*engine.DB` are the concrete entry points. The starter scan uses [start, end) and nil for an unbounded endpoint. [Storage contracts](../../code/internal/storage/storage.go) · [Engine implementation stubs](../../code/internal/storage/engine/engine.go)
- [ ] Connect `BenchmarkEngineWorkloads` and the benchmark command to the v0.2 engine. Add `TestEngineModel` and revisit the flush, compaction, and recovery scenarios before recording results. [Benchmark command](../../code/cmd/atlasbench/main.go) · [Engine test and benchmark entries](../../code/internal/storage/engine/engine_test.go) · [Reference model](../../code/testkit/reference/model.go)

Use the [proposed Go interface](code.md) for the storage API.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 20 evaluation record](../docs/benchmarks/week20.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Run randomized operations against the reference model, comparing point reads and ordered results. Check atomic batches.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Restart after interruptions during flush and compaction and verify all acknowledged durable data. Check a table and manifest against their versioned format descriptions.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Measure sequential writes, random writes, point reads, missing-key reads, range scans, recovery time, memory use, and physical bytes written per logical byte. State workload sizes, timing boundaries, and units.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Using your results, where does the chosen workload benefit from an LSM engine? When would the B+ tree design you studied be preferable?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Identify a mechanism in LevelDB or RocksDB that the educational engine simplifies, and explain the observable consequence.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/architecture/week20-storage-engine-v02.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Prepare the atlasdb-v0.2 engine, stable storage API, benchmark commands, versioned format specifications, and milestone test evidence.

- [ ] [learning/docs/architecture/week20-storage-engine-v02.md](../docs/architecture/week20-storage-engine-v02.md) — Document the v0.2 API, versioned SSTable and manifest formats, and the workload tradeoff between LSM and B+ tree storage.

- [ ] [learning/docs/benchmarks/week20.md](../docs/benchmarks/week20.md) — Record the full benchmark suite, randomized model comparison, and flush/compaction restart results for v0.2.

## Milestone 2 · LSM storage engine

- [ ] The release target is **atlasdb-v0.2**, a durable, ordered engine with compaction, WAL recovery, SSTables, Bloom filters, and atomic batches.

- [ ] Randomized reference-model tests pass.

- [ ] Restart after flush and compaction preserves acknowledged durable data.

- [ ] Every SSTable and manifest has a documented, versioned binary format.

**Demonstration and critical checks** — _Link to the results that satisfy this checkpoint and identify any outstanding check._

The [assessment rubric](../docs/milestones.md#what-to-score) requires at least 80/100 and passing results on every critical correctness test.

## Tutor record

[Week 20 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Storage API contract | Unassessed | | |
| Versioned formats | Unassessed | | |
| Model and recovery checks | Unassessed | | |
| Workload measurement | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week20/assignment.md` and the linked work.”
