# Week 52 assignment · Final release and demonstration

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Review the release contracts and earlier milestone evidence. Match every promised operation and supported failure with a test or demonstration.
- **Day 2 · 2h** — Package the local six-node, four-shard configuration, deployment instructions, automated tests, and benchmark scripts for the release candidate.
- **Day 3 · 2h** — Rehearse setup from the instructions. Identify each shard leader, write data across all four shards, and retain the acknowledged operations.
- **Day 4 · 2h** — Stop one leader, show service recovery, then restart the failed node. Check the affected shard’s acknowledged data and follower catch-up.
- **Day 5 · 2h** — Migrate a shard in maintenance mode. Verify the new epoch and placement, resume writes, and check every previously acknowledged write’s expected effect.
- **Day 6 · 2h** — Run the final correctness and fault-injection suites against the exact release candidate. Record commands, outcomes, and the release identifier.
- **Day 7 · 1h** — Deliver the technical report and demonstrate a client request down to disk and back, including failures at each major component.

</details>

## Reading and preparation

### Watch

- [ ] Revisit Diego Ongaro’s **In Search of an Understandable Consensus Algorithm** (USENIX ATC 2014). Watch the leader election and log replication examples. Rehearse exactly what the client can observe if the leader fails between majority commitment and a reply. [Individual presentation](https://www.youtube.com/watch?v=no5Im1daS-o)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 9, **printed pp. 324–326**, the opening of “Linearizability”. Choose one real-time precedence constraint to demonstrate after failover. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch09.html)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read your Week 38 recovery decision and Week 43 cutover procedure. Mark the durable commit/apply boundary and the configuration epoch that activates the new owner. [Replicated recovery](../docs/decisions/week38-replicated-recovery.md) · [Shard cutover](../docs/decisions/week43-shard-cutover.md)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Reopen the Week 49 history verdicts, Week 50 benchmark conditions, and the release contract table. For each claim in the final report, identify a saved run that can be reproduced on the release candidate. [History checks](../docs/benchmarks/week49.md) · [Benchmark report](../docs/benchmarks/week50.md) · [Release contracts](../docs/milestones.md#contracts-to-write-down-before-raft)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] On one page, trace PUT through routing, quorum commit, local application, WAL, memtable, and SSTable. Beside the trace list the commands and evidence you need to demonstrate six nodes, four shards, a leader failure, restart, migration, and the survival of acknowledged writes. [Final report outline](../docs/architecture/week52-technical-report.md)

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Assemble the v1.0 candidate from the database you developed over the year. Package deployment instructions, automated tests, benchmark scripts, a reproducible six-process local cluster, and the final technical report.

- [ ] Make the demo runnable from those instructions. Include the four-shard placement with three replicas per shard, leader discovery, the operations used to write across shards, failure and restart, and maintenance-mode shard migration. Preserve the identities and expected effects of acknowledged mutations for later verification.

### Starter files and interfaces

- [ ] [Release demonstration script](../../code/scripts/demo.sh) — Fill in deployment, leader discovery, failure, restart, migration, acknowledged-data checks, and teardown for the [local topology](../../code/configs/local.example.json).
- [ ] [Final release test](../../code/testkit/cluster_test.go) — Build `TestFinalRelease` around the [process fixture](../../code/testkit/cluster.go). Run it against the binaries you will distribute.
- [ ] [Benchmark and report packaging](../../code/benchmarks/run.sh) — Package the completed script, [technical report](../docs/architecture/week52-technical-report.md), and [release evidence](../docs/benchmarks/week52.md) alongside the deployment instructions.

**My release candidate** — _Link to the candidate, deployment instructions, and demo entry point._

## Evaluation

Record results in the [Week 52 evaluation record](../docs/benchmarks/week52.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Start six local nodes. Inspect placement and identify the leader for each of four shards. Record the epoch and the initial data set.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Exercise writes across all four shards and retain their acknowledged effects. Stop a leader, observe service return, and restart the failed node. Record how you established that it caught up.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Migrate a shard in maintenance mode, verify the transfer, and activate the new epoch. Read back the expected data across shards and reconcile it with the acknowledged operation history, including overwrites and deletes.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Run the complete correctness and fault-injection suites against this candidate. Record commands, release identifier, and observed results. Investigate any failed critical check before declaring v1.0 ready.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Trace a PUT from the client's key to the router, shard leader, Raft log, majority commitment, state-machine application, local WAL, memtable, and eventual SSTable flush. Mark when the client sees a response and describe how recovery handles a crash before and after that point.

  **My answer or report section** — _Write here or link to your explanation._

### Oral defense

- [ ] Derive the skip-list search cost. Compare B+ trees and LSM trees. Explain sparse indexes and Bloom filters in a read.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Trace a crash between WAL append and sync and between compaction output and manifest replacement. Explain which versions an active snapshot keeps alive.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Defend atomic CAS, same-shard batches, linearizable reads, and retry handling after an ambiguous timeout.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Explain majority commitment, follower catch-up, migration ownership, and the limits of cross-shard operations.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Use one latency spike to discuss compaction. Contrast AtlasDB’s choices with Dynamo, Bigtable, and Spanner under their respective requirements.

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] **Build and verify.** AtlasDB v1.0 release candidate with deployment instructions, an executable local demonstration, automated correctness and fault tests, benchmark scripts, and a complete technical report.

- [ ] [Final architecture report](../docs/architecture/week52-technical-report.md) — Explain the request and recovery paths, interfaces, guarantees, alternatives, measurements, and limitations. Cite completed weekly evidence and decision records.

- [ ] [Week 52 release verification and demonstration](../docs/benchmarks/week52.md) — Record the release candidate, reproduction steps, six-node topology, shard leaders, failover and migration results, acknowledged-data reconciliation, and final suite outcomes.

## Final milestone · AtlasDB v1.0

- [ ] Demonstrate durable local storage, independently replicated shards, leader failover, and the documented consistency guarantees. Deliver the verified release and defend its behavior from a client request to persistent bytes and back.

**Demonstration and critical checks** — _Link to the results that satisfy this checkpoint and identify any outstanding check._

The [assessment rubric](../docs/milestones.md#what-to-score) requires at least 80/100 and passing results on every critical correctness test.

## Tutor record

[Week 52 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Reproduce the release topology | Unassessed | | |
| Reconcile acknowledged operations | Unassessed | | |
| Demonstrate failover and catch-up | Unassessed | | |
| Verify migration and release evidence | Unassessed | | |
| Defend the request and recovery path | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week52/assignment.md` and the linked work.”
