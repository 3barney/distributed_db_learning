# Week 12 assignment · Your first persistent database

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Review your hash index, record codec, and WAL notes. Define the v0.1 durability and single-writer contract.
- **Day 2 · 2h** — Trace put, overwrite, delete, and restart using record offsets. Write the expected replay rules.
- **Day 3 · 2h** — Build append-only PUT, GET, and DELETE with an in-memory index of the latest record offsets.
- **Day 4 · 2h** — Add RESTART and reconstruct the index by replaying the log. Connect the database commands to an executable.
- **Day 5 · 2h** — Run 10,000 random operations against a reference map, restarting after every 100 operations.
- **Day 6 · 2h** — Corrupt and truncate final records, check deletions and durable acknowledgments, and capture release benchmarks.
- **Day 7 · 1h** — Assemble the v0.1 milestone and defend append-only storage against the B+ tree prototype.

</details>

## Reading and preparation

### Watch

- [ ] Watch the log-structured storage portion of [CMU 15-445, Fall 2025, Lecture 5 · Database Storage II](https://www.youtube.com/watch?v=2_sTdS4h-bY). On paper, append a PUT, an overwrite, and a DELETE. Mark the offset the in-memory index should hold after each operation.

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Revisit [OSTEP v1.10, “Interlude: Files and Directories”](https://pages.cs.wisc.edu/~remzi/OSTEP/file-intro.pdf), chapter 39, chapter-PDF pp. 11–13. Apply its synchronization example to your v0.1 acknowledgment rule. Identify the last point where a process crash can leave an incomplete tail.

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read your [Week 10 record format](../docs/architecture/week10-record-format.md), [Week 11 WAL recovery design](../docs/architecture/week11-wal-recovery.md), and [Week 3 hash-table guide](../week03/code.md). Match each record field and replay decision to the index mutation it requires. Revisit the [page-backed B+ tree exercise](../week08/code.md) for the design comparison.

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Build a replay table with offset, record type, key, and resulting index entry. Add a truncated tail and restart from an empty index. Predict startup work and file growth under repeated overwrites, then carry the table into the v0.1 design and recovery tests.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Build the `atlasdb-v0.1` executable. Provide `PUT key value`, `GET key`, `DELETE key`, and `RESTART` over append-only storage with a single writer.

- [ ] Index the latest relevant record offset for each key. On restart, reconstruct the index from the log, accounting for replacements and deletion records.

- [ ] Use your existing record format and checksum/tail policy. Finalize a version-appropriate record-format specification and align recovery tests with the stated behavior.

### Starter files and interfaces

- [ ] [v0.1 append-only database](../../code/internal/storage/appendkv/db.go) — Wire `DB` to your Week 3 hash table and Week 11 WAL. Implement `Open`, `Get`, `Put`, `Delete`, and `Close`, then use `Run` to handle the four local commands.
- [ ] [Local executable](../../code/cmd/atlasctl/main.go) — Connect `main` to `appendkv.Run`. Once implemented, build the v0.1 executable from `code/` with `go build -o atlasdb-v0.1 ./cmd/atlasctl`.
- [ ] [Release checks and benchmark](../../code/internal/storage/appendkv/db_test.go) — Complete the reference workload with periodic restarts, damaged-tail cases, and startup and disk-growth measurements.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 12 evaluation record](../docs/benchmarks/week12.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Execute 10,000 random operations against a reference map. Restart after every 100 operations and compare visible state after reopening with the acknowledged durable history. Retain the seed.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Check that deleted keys never reappear and that overwrites read from the correct record. Corrupt or truncate the final record and verify the documented behavior in each case.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Benchmark startup and disk growth as log size and overwrite count vary. Record methodology and results alongside test evidence for the release.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

Prepare each answer using your implementation and results, then rehearse with your notes closed.

- [ ] How can the database be durable when the index lives in memory? Trace the recovery of an overwritten and then deleted key.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Why is startup O(n) in log size? What happens to disk usage under repeated overwrites?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Compare the append-only design and B+ tree storage using the write path, lookup, restart behavior, and space costs you observed.

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] For milestone 1, produce the `atlasdb-v0.1` executable, reference-model and restart tests, corruption tests, and benchmarks.

- [ ] [AtlasDB v0.1 storage and recovery design](../docs/architecture/week12-persistent-kv.md) — Write the short design document comparing append-only logging with B+ tree storage. Document single-writer behavior, the offset index, and restart semantics.

- [ ] [Week 12 evaluation record](../docs/benchmarks/week12.md) — Record the 10,000-operation run with restarts every 100, durable-write and deletion checks, corrupt/truncated-tail outcomes, and release benchmarks.

- [ ] [Record-format specification](../docs/architecture/week10-record-format.md) — Finalize the on-disk layout, record types, checksum coverage, and recovery interpretation used by the v0.1 executable.

## Milestone 1 · Persistent KV database

- [ ] Release `atlasdb-v0.1`. Demonstrate a working single-process database that survives restart and reconstructs its index. Present the executable, record-format specification, recovery tests, benchmarks, and short design comparison.

**Demonstration and critical checks** — _Link to the results that satisfy this checkpoint and identify any outstanding check._

The [assessment rubric](../docs/milestones.md#what-to-score) requires at least 80/100 and passing results on every critical correctness test.

## Tutor record

[Week 12 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Append-only operations and index offsets | Unassessed | | |
| Overwrite and deletion replay | Unassessed | | |
| Durability and damaged tails | Unassessed | | |
| Reference workload and restart checks | Unassessed | | |
| Startup and storage costs | Unassessed | | |
| Storage-design comparison | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week12/assignment.md` and the linked work.”
