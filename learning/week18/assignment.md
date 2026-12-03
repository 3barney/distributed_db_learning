# Week 18 assignment · Compaction algorithms

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read the LSM-tree paper on merging and size ratios. Sketch two overlapping runs with an overwrite and a deletion.
- **Day 2 · 2h** — Study leveled compaction in LevelDB or RocksDB. Mark the relevant ranges, input levels, and possible older versions.
- **Day 3 · 2h** — Select overlapping input SSTables and merge them in key and version order.
- **Day 4 · 2h** — Publish compaction output, retire obsolete files, and define when superseded versions or tombstones may be dropped.
- **Day 5 · 2h** — Run 100,000 updates against a smaller working set. Check the resulting logical state against the update history.
- **Day 6 · 2h** — Measure live data, total disk usage, and read and write amplification. Relate the observations to the chosen compaction policy.
- **Day 7 · 1h** — Compare leveled and size-tiered compaction and defend a tombstone retention decision from your run.

</details>

## Reading and preparation

### Watch

- [ ] Revisit the compaction segment. Sketch the same overlapping runs under the two strategies presented and mark which files participate in the next merge. [CMU 15-445, Fall 2025, lecture 5 · Database Storage II](https://www.youtube.com/watch?v=2_sTdS4h-bY)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] O’Neil et al., *The Log-Structured Merge-Tree* (1996), PDF pp. 16–17, §3.4 through the component-size and merge-I/O equations. Pick a small size ratio and explain what increases when data moves to a larger component. [Paper](https://dsf.berkeley.edu/cs286/papers/lsm-acta1996.pdf#page=16)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Choose the “Compactions” and “Timing” sections of the LevelDB notes or “Compaction Picking” in the RocksDB wiki. Mark the selected input range, the overlapping files in the next level, and the resulting rewrite cost. [LevelDB](https://github.com/google/leveldb/blob/main/doc/impl.md#compactions) · [RocksDB](https://github.com/meta/rocksdb/wiki/Leveled-Compaction#compaction-picking)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 3, printed pp. 83–85, “Comparing B-Trees and LSM-Trees.” Extract one workload-dependent prediction about write amplification or read performance. [O’Reilly, chapter 3](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Draw a merge with two values for a key and a newer tombstone. Add an older value outside the inputs. Say what evidence would justify dropping the tombstone, then list which logical and physical byte counts you need for the Week 18 evaluation.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Describe how the level and key ranges determine the input files, including overlapping files from the output level.

- [ ] Use the earlier merge iterator to resolve duplicates. Work through a tombstone whose older value still exists outside the inputs before setting a removal rule.

- [ ] Install outputs through the live-file metadata, then handle the input files that became obsolete.

### Starter files and interfaces

- [ ] Implement `Select` and `RetainVersions` for overlapping files and safe tombstone handling. Use `DB.Compact` to write replacements, publish the new manifest, and retire obsolete inputs. Until Week 23, the oldest-snapshot argument can be nil. [Compaction plan](../../code/internal/storage/compaction/plan.go) · [Engine maintenance](../../code/internal/storage/engine/maintenance.go) · [Manifest](../../code/internal/storage/manifest/manifest.go)
- [ ] Complete `TestCompactionRetention` and `BenchmarkCompactionAmplification` with the hot-key update workload and an older value outside the compaction inputs. [Compaction checks](../../code/internal/storage/engine/engine_test.go)

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 18 evaluation record](../docs/benchmarks/week18.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Apply 100,000 updates to a smaller set of keys. Record key count, operation mix, and logical state before and after compaction.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Compare reads and scans against the expected latest versions. Include a deletion that covers a value in a deeper file.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Report live logical bytes and total disk bytes. Define what you counted as physical bytes written per logical byte and files or blocks consulted per logical read.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] When would extra compaction work reduce read amplification? Where would that work show up in write throughput?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Compare leveled and size-tiered compaction for the same update stream. Under what condition could removing a tombstone expose deleted data?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/algorithms/week18-leveled-compaction.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Implement simplified leveled compaction with overlap selection, version resolution, safe tombstone handling, and obsolete-file management.

- [ ] [learning/docs/algorithms/week18-leveled-compaction.md](../docs/algorithms/week18-leveled-compaction.md) — Explain how the implementation chooses overlapping runs, removes versions safely, and trades write cost for lookup cost.

- [ ] [learning/docs/benchmarks/week18.md](../docs/benchmarks/week18.md) — Report the 100,000-update workload, resulting live and total sizes, measured amplification, and correctness checks.

## Tutor record

[Week 18 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Overlap selection | Unassessed | | |
| Tombstone retention | Unassessed | | |
| Compaction publication | Unassessed | | |
| Amplification accounting | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week18/assignment.md` and the linked work.”
