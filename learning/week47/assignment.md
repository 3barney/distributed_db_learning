# Week 47 assignment · Backup, restore, and data integrity

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read the FoundationDB architecture paper on fault tolerance and storage management.
- **Day 2 · 2h** — Identify the metadata needed to describe the exact state captured by each shard backup.
- **Day 3 · 2h** — Implement a consistent per-shard backup procedure and record its capture boundary.
- **Day 4 · 2h** — Build the restore command and integrity checker for the backup format.
- **Day 5 · 2h** — Restore the cluster from backups and compare restored logical data for every shard.
- **Day 6 · 2h** — Corrupt a backup and exercise integrity checks. Trace the effect of differing shard capture times.
- **Day 7 · 1h** — Document what the restore guarantees and explain why independent snapshots can disagree globally.

</details>

## Reading and preparation

### Watch

- [ ] Watch Senthil Kumar Ramamoorthy’s **Instant Backups and Restores** (FoundationDB Summit 2018). Identify what the example captures and what must still be available to restore it. Turn those observations into two questions about an AtlasDB shard backup. [Individual lightning talk](https://www.youtube.com/watch?v=hxjAS_1_qbE)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Read *FoundationDB* §2.4.4, “Transaction System Recovery.” Locate the recovery version and distinguish recovering an existing cluster from reconstructing a cluster from a backup. [FoundationDB, PDF pp. 5–6](https://www.foundationdb.org/files/fdb-paper.pdf#page=5)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read the overview at the start of the FoundationDB backup guide. Note how a snapshot and change logs together establish a restorable point. [FoundationDB backup and restore](https://apple.github.io/foundationdb/backups.html)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 5, **printed pp. 155–156**, “Setting Up New Followers”. Extract the ordering information needed to connect a snapshot to subsequent updates. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch05.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] For one shard record the ID, epoch, snapshot position, and integrity evidence you would need to verify a restore. Draw two shard timelines with staggered capture times and give an example of a cross-shard view that could never have existed at one instant.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Capture a consistent state for each shard. Include enough metadata to identify the shard and captured point and to interpret and verify the backup.

- [ ] Implement restore and an integrity checker. Define how the restore command reports a missing, corrupt, or incompatible captured state relevant to the backup contract.

### Starter files and interfaces

- [ ] [Backup format and capture](../../code/internal/cluster/backup/backup.go) — Implement `Save`, `Verify`, and `Restore` against the `Shard` capture interface. Connect the operations to the [administrative client](../../code/cmd/atlasctl/main.go).
- [ ] [Backup integrity test](../../code/internal/cluster/backup/backup_test.go) — Prepare a corrupted capture and specify the expected restore error and resulting state.
- [ ] [Full restore test](../../code/testkit/cluster_test.go) — Fill in `TestClusterRestore` with per-shard reference data and verify each capture point separately.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 47 evaluation record](../docs/benchmarks/week47.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Back up a cluster, restore it, and compare the logical keys and values of every shard with their captured reference state. Record the metadata used for the comparison.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Alter backup data and exercise the integrity checker and restore path. Record the detected error and the state of the restore. Document what different capture times allow a cross-shard reader to observe.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Describe each shard’s capture boundary, backup contents, restore steps, and integrity guarantees.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Include a cross-shard timeline showing the limits of combining captures from different points in time.

  **My answer or report section** — _Write here or link to your explanation._

### Defend without notes

- [ ] What evidence shows the restore matches a particular shard’s backup point?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Why do independently consistent shard backups fail to guarantee a single globally consistent snapshot?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Consistent per-shard backup, a restore command, an integrity checker, and a full cluster restore exercise.

- [ ] [Per-shard backup and restore contract](../docs/architecture/week47-shard-backups.md) — Describe each shard’s capture boundary, backup contents, restore steps, and integrity guarantees. Include a cross-shard timeline showing the limits of combining captures from different points in time.

- [ ] [Week 47 evaluation record](../docs/benchmarks/week47.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

## Tutor record

[Week 47 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Define per-shard capture boundaries | Unassessed | | |
| Verify logical restoration | Unassessed | | |
| Check integrity before publishing a restore | Unassessed | | |
| Reason about independent capture times | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week47/assignment.md` and the linked work.”
