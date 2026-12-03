# Week 41 assignment · Multiple Raft groups

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Bigtable’s tablet architecture and review the distributed-database design notes on independent partitions.
- **Day 2 · 2h** — Plan the placement of twelve replica roles across six nodes and record each shard’s membership.
- **Day 3 · 2h** — Run independent Raft groups with separate group identities, state, and persistence.
- **Day 4 · 2h** — Connect all four shard groups to the router and inspect their leaders independently.
- **Day 5 · 2h** — Send work to each shard and demonstrate that different groups can elect different leaders.
- **Day 6 · 2h** — Shut down one node and record which groups lose a replica or leader and which keep making progress.
- **Day 7 · 1h** — Write the placement report and explain the scaling costs of many Raft groups.

</details>

## Reading and preparation

### Watch

- [ ] Watch **Distributed SQL Architecture**, Jim Walker, Cockroach Labs. Start at **12:04** for ranges and sharding, then continue through the Raft and replication discussion beginning at **16:05**. Sketch how one physical node can be a replica in several groups. [Individual recording, starting at 12:04](https://www.youtube.com/watch?v=j5k3nvl1qJY&t=724s)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 6, **printed pp. 199–201**, chapter opening and “Partitioning and Replication”. Draw separate boundaries around a logical partition and its replica set. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch06.html)

  **My notes or work** — _Write here or link to the requested work._

- [ ] In *Bigtable* §§5.1–5.2, identify who locates a tablet, who assigns it, and what happens after a tablet server becomes unavailable. Identify which of those responsibilities belongs to each AtlasDB shard leader and which belongs to cluster configuration. [Bigtable, PDF pp. 4–6](https://www.usenix.org/legacy/events/osdi06/tech/chang/chang.pdf#page=4)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Draw a four-shard by six-node placement grid. Put three replicas in each row and choose a leader. Cross out one node, then identify the groups that must elect a leader and the groups that can continue immediately.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Start four independent Raft groups, one for each logical shard. Place each group’s three replicas on different nodes in the six-node local cluster. Keep persistent state and messages identifiable by group.

- [ ] Route writes to all four shards and expose enough state to identify each group’s members, leader, and progress independently.

### Starter files and interfaces

- [ ] [Per-process replica host](../../code/internal/cluster/groups.go) — Implement `Open`, `HandlePeer`, `Handle` and `Status`. Keep each shard’s Raft state, log, and storage independent.
- [ ] [Local process harness](../../code/testkit/cluster.go) — Implement process start, stop, status, and restart; wire the node in the [server entry point](../../code/cmd/atlasd/main.go).
- [ ] [Six-node placement fixture](../../code/configs/local.example.json) — Use the four groups of three distinct replicas as input for [TestIndependentGroups](../../code/testkit/cluster_test.go). Observe actual leaders at runtime.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 41 evaluation record](../docs/benchmarks/week41.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Demonstrate different leaders for different shards. Send known writes to each group and record progress separately so one group’s successful write cannot mask another group’s failure.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Shut down one node. Compare the actual affected groups against the placement table, distinguish lost followers from lost leaders, and verify writes once each affected group has a leader and quorum.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Provide the four-by-six placement table and identify the leader observed for each group.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Annotate the shutdown experiment with the effect on each shard and the operational costs of keeping independent groups.

  **My answer or report section** — _Write here or link to your explanation._

### Defend without notes

- [ ] Why can one global Raft group constrain horizontal scale?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] What additional elections, logs, heartbeats, and recovery work arise when a node hosts multiple groups?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] A six-node local cluster running four independent Raft groups with three replicas per shard, plus per-group failure observations.

- [ ] [Four-shard placement and leaders](../docs/architecture/week41-multi-raft-placement.md) — Provide the four-by-six placement table and identify the leader observed for each group. Annotate the shutdown experiment with the effect on each shard and the operational costs of keeping independent groups.

- [ ] [Week 41 evaluation record](../docs/benchmarks/week41.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

## Tutor record

[Week 41 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Map shards to replica processes | Unassessed | | |
| Isolate group state | Unassessed | | |
| Predict quorum and failover per shard | Unassessed | | |
| Verify independent progress | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week41/assignment.md` and the linked work.”
