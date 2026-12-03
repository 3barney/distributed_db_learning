# Week 43 assignment · Planned shard migration

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Revisit Raft snapshots and the partitioning papers. Mark the source of authority before and after cutover.
- **Day 2 · 2h** — Define the affected shard’s write stop, snapshot boundary, verification evidence, and new epoch.
- **Day 3 · 2h** — Implement maintenance mode and transfer a consistent shard snapshot to the target placement.
- **Day 4 · 2h** — Verify the target and activate the new configuration epoch only after the required checks pass.
- **Day 5 · 2h** — Compare key counts, values, and checksums before and after a complete migration.
- **Day 6 · 2h** — Interrupt a transfer. Verify the original placement stays authoritative until cutover succeeds.
- **Day 7 · 1h** — Document the cutover and explain what continued writes would change about migration.

</details>

## Reading and preparation

### Watch

- [ ] Watch Deepthi Sigireddi’s **Horizontal Scaling with Vitess** (Open Source Summit 2021). Focus on the resharding demonstration. Identify the old placement, new placement, copy, and traffic switch. On your sketch, mark where AtlasDB pauses writes for its maintenance-mode transfer. [Individual recording](https://www.youtube.com/watch?v=6ZZkxrM7Rk0)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Read §7 and Figure 13 in the extended *Raft* paper. Identify which index and term describe the state included in a snapshot. [Raft, PDF pp. 11–13](https://raft.github.io/raft.pdf#page=11)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Compare the key assignment illustration in *Chord* §4.2, the transfer on node changes in *Dynamo* §4.9, and tablet assignment in *Bigtable* §5.2. For each, write down what determines ownership. [Chord, PDF pp. 3–4](https://pdos.csail.mit.edu/papers/chord:sigcomm01/chord_sigcomm.pdf#page=3) · [Dynamo, PDF pp. 9–10](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf#page=9) · [Bigtable, PDF pp. 5–6](https://www.usenix.org/legacy/events/osdi06/tech/chang/chang.pdf#page=5)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 6, **printed pp. 209–214**, “Rebalancing Partitions” through “Operations: Automatic or Manual Rebalancing”. Identify what changes when logical shard IDs stay fixed but physical placement moves. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch06.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Draw the stop-writes, snapshot, transfer, verify, and epoch-activation sequence. At each step mark the authoritative placement and the result of an attempted write. Repeat the trace with a failed transfer.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Stop writes to the affected shard, capture a consistent snapshot, and transfer it to the proposed placement. Define the verification step before activation of the new epoch.

- [ ] Track source and target authority during transfer failure and cutover. Make the status of a paused shard visible to the migration test.

### Starter files and interfaces

- [ ] [Shard migration contracts](../../code/internal/cluster/migration/migration.go) — Fill in `Move` against `Source`, `Destination`, and `Cutover`. Supply the agreed treatment of aborted transfers and writes during maintenance.
- [ ] [Cutover tests](../../code/internal/cluster/migration/migration_test.go) — Complete the successful and interrupted-transfer tests. Compare logical values as well as counts and checksums.
- [ ] [Epoch publication](../../code/internal/cluster/placement/config.go) — Reuse the durable `Publish` boundary when implementing `Cutover.Activate`.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 43 evaluation record](../docs/benchmarks/week43.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Record checksums, key counts, and logical values from the source and restored target. Complete cutover only after they agree. Verify that writes in the new epoch go to the new authoritative placement.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Interrupt a transfer before verification. Check the durable epoch, the original placement’s authority, and the target’s response to a write. Record the maintenance write status separately from ownership.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Draw the ownership and write-permission timeline across transfer, verification, and epoch activation.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] State the evidence that permits cutover and describe the recovery choices after an interrupted transfer.

  **My answer or report section** — _Write here or link to your explanation._

### Defend without notes

- [ ] Why would a snapshot taken while writes continue be insufficient on its own for online migration?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] How would a catch-up log and atomic cutover address writes that arrive after a snapshot?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] A maintenance-mode migration procedure with verification, a versioned cutover, and tests covering incomplete transfers.

- [ ] [Maintenance-mode shard cutover](../docs/decisions/week43-shard-cutover.md) — Draw the ownership and write-permission timeline across transfer, verification, and epoch activation. State the evidence that permits cutover and describe the recovery choices after an interrupted transfer.

- [ ] [Week 43 evaluation record](../docs/benchmarks/week43.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

## Tutor record

[Week 43 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Establish a consistent capture boundary | Unassessed | | |
| Verify transferred contents | Unassessed | | |
| Cut over ownership and epoch | Unassessed | | |
| Recover an interrupted transfer | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week43/assignment.md` and the linked work.”
