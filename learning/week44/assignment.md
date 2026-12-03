# Week 44 assignment · Distributed integration testing

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Review Dynamo, Raft, and Bigtable against AtlasDB’s partitioning, consensus, and ownership choices.
- **Day 2 · 2h** — Specify an integration workload spanning four shards and a record of acknowledged writes.
- **Day 3 · 2h** — Finish routing and independent shard-leader integration in the six-process cluster.
- **Day 4 · 2h** — Connect restart recovery and planned maintenance-mode migration to the client/server tests.
- **Day 5 · 2h** — Exercise replica failures and restarts. Verify shard ownership, acknowledged data, and unaffected groups.
- **Day 6 · 2h** — Demonstrate and check a full migration. Collect evidence for the atlasdb-v0.7 release gates.
- **Day 7 · 1h** — Defend the per-shard atomicity boundary and compare two-phase commit and sagas conceptually.

</details>

## Reading and preparation

### Watch

- [ ] Watch Andy Pavlo’s **Distributed OLTP Database Systems**, CMU 15-445/645, Fall 2024, lecture 23. Focus on the atomic-commit exchange. Mark which participants would be involved in a write batch touching two shards. [Individual lecture](https://www.youtube.com/watch?v=3wNmpE6DsSs)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Use *Dynamo* §4.5 for request coordination, *Raft* §5.3 for replicated log order, and *Bigtable* §5.2 for placement. Under each heading draw the corresponding part of the same six-process AtlasDB deployment. [Dynamo, PDF pp. 7–8](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf#page=7) · [Raft, PDF pp. 6–8](https://raft.github.io/raft.pdf#page=6) · [Bigtable, PDF pp. 5–6](https://www.usenix.org/legacy/events/osdi06/tech/chang/chang.pdf#page=5)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 9, **printed pp. 354–359**, “Atomic Commit and Two-Phase Commit (2PC)”. Find the point at which a participant has prepared but does not yet know the transaction outcome. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch09.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Trace one same-shard batch, then a hypothetical two-shard batch. Mark where per-shard Raft evidence stops. In your design notes compare the obligations of a two-phase commit coordinator with the compensating steps of a saga.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Complete client and server integration for routing, independent leaders, crash recovery, and planned migration. Build a reproducible run with six processes, four logical shards, and three replicas per shard.

- [ ] Record each successful write with its request ID and intended shard. Retain the placement and configuration epoch used for the run.

### Starter files and interfaces

- [ ] [Process fixture](../../code/testkit/cluster.go) — Connect the real client/server entry points to `StartLocal`, `Call`, `Status`, node lifecycle, and migration.
- [ ] [Distributed release scenario](../../code/testkit/cluster_test.go) — Fill in `TestShardedRelease` to keep an acknowledged-operation history across a replica failure, restart, and shard move.
- [ ] [Local topology](../../code/configs/local.example.json) — Supply the same placement to all six processes and separate their data directories.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 44 evaluation record](../docs/benchmarks/week44.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Send operations to all four shards. Fail a replica on an affected group, retain a majority, restore the node, and verify acknowledged writes after recovery. Check the authoritative shard for each write and look for accidental application in another group.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Run a maintenance-mode migration under the same topology. Compare source and target data, verify cutover to the new placement, and reconcile post-migration state with the acknowledged history.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Document topology, successful operations, supported failures, recovery, and migration in the release demonstration.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Describe the scope of atomicity and compare two-phase commit with application-level sagas at a conceptual level.

  **My answer or report section** — _Write here or link to your explanation._

### Defend without notes

- [ ] Why does the current single-shard batch guarantee stop at a shard boundary?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] How do coordinated commit and application-level compensation differ when one participant succeeds before another fails?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] The atlasdb-v0.7 sharded client/server release candidate and a reproducible six-process integration and maintenance-migration scenario.

- [ ] [Sharded database integration and guarantees](../docs/architecture/week44-sharded-release.md) — Document topology, successful operations, supported failures, recovery, and migration in the release demonstration. Describe the scope of atomicity and compare two-phase commit with application-level sagas at a conceptual level.

- [ ] [Week 44 evaluation record](../docs/benchmarks/week44.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

## Milestone 6 · Sharded distributed database

- [ ] Release target **atlasdb-v0.7**. Deploy six local processes with four shards and three replicas per shard. Show that each affected group tolerates a replica failure, preserves acknowledged writes, and accepts requests for the correct shard. Demonstrate a verified maintenance-mode migration.

**Demonstration and critical checks** — _Link to the results that satisfy this checkpoint and identify any outstanding check._

The [assessment rubric](../docs/milestones.md#what-to-score) requires at least 80/100 and passing results on every critical correctness test.

## Tutor record

[Week 44 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Construct a four-shard workload | Unassessed | | |
| Distinguish majority loss from leader loss | Unassessed | | |
| Reconcile acknowledged effects | Unassessed | | |
| Defend migration and atomicity boundaries | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week44/assignment.md` and the linked work.”
