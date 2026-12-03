# Week 42 assignment · Cluster metadata and placement

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Dynamo and Bigtable on metadata and partition ownership.
- **Day 2 · 2h** — Define the durable operator-supplied configuration for ownership, replica placements, and routing epochs.
- **Day 3 · 2h** — Implement configuration loading and record the shard placement each node derives.
- **Day 4 · 2h** — Validate the request’s epoch and destination before allowing it to change state.
- **Day 5 · 2h** — Restart every node and compare the configuration each loads with the saved version.
- **Day 6 · 2h** — Send stale-epoch requests and check for rejection or redirection without a mutation at the wrong owner.
- **Day 7 · 1h** — Document the metadata contract and explain what dynamic configuration would have to coordinate.

</details>

## Reading and preparation

### Watch

- [ ] Watch Andy Pavlo’s **Introduction to Distributed Databases**, CMU 15-445/645, Fall 2024, lecture 22. Focus on partitioning and placement. On paper, separate the key-to-partition rule from the partition-to-server assignment. [Individual lecture](https://www.youtube.com/watch?v=o7bjRUcDMx0)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] In *Bigtable* §§5.1–5.2, trace a lookup through the tablet hierarchy and the response to a stale tablet location. Write down which location information the client can cache. [Bigtable, PDF pp. 4–6](https://www.usenix.org/legacy/events/osdi06/tech/chang/chang.pdf#page=4)

  **My notes or work** — _Write here or link to the requested work._

- [ ] In *Dynamo* §4.8, identify how nodes learn membership changes. Compare the source of that knowledge with an operator-supplied AtlasDB configuration. [Dynamo, PDF pp. 8–9](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf#page=8)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 6, **printed pp. 213–215**, “Operations: Automatic or Manual Rebalancing” and the start of “Request Routing”. Identify an operator decision that must be recorded durably for a restart. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch06.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Write one ownership entry for epoch E and its replacement at E+1. Trace a request arriving with E after the change. Identify which fields the server checks before accepting it or returning a redirect.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Define a durable, operator-supplied configuration describing shard ownership, replica placement, and a routing epoch. Specify how each node loads the same version after restart.

- [ ] Include routing-version checks in request handling. Define the safe rejection or redirect a caller can use to refresh stale metadata.

### Starter files and interfaces

- [ ] [Configuration format and publication](../../code/internal/cluster/placement/config.go) — Implement `Validate`, `Load`, and `Publish`. Define what is durable before a new epoch can authorize writes.
- [ ] [Routing validation](../../code/internal/cluster/routing/router.go) — Complete the server’s ownership/epoch check before forwarding a command to a replica.
- [ ] [Restart and stale-epoch cases](../../code/internal/cluster/placement/config_test.go) — Round-trip the [sample configuration](../../code/configs/local.example.json) across restarts and exercise rejection of the former owner.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 42 evaluation record](../docs/benchmarks/week42.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Restart every node and record its loaded epoch, shard ownership, and replica placement. Compare each observation to the saved operator configuration.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Send requests for an older epoch to a server. Record its response and inspect the intended and stale owners. Require a safe rejection or redirection and no write by an unauthorized owner.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] List the persistent configuration fields and define what an epoch authorizes.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Trace a restart and a stale-epoch request through the actual configuration checks.

  **My answer or report section** — _Write here or link to your explanation._

### Defend without notes

- [ ] Which inconsistencies in metadata could undermine an otherwise correct Raft group?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] What agreement and recovery responsibilities would a fully dynamic configuration service take on?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] A durable operator-supplied cluster configuration, version-aware routing, and restart and stale-request tests.

- [ ] [Cluster configuration and epoch contract](../docs/architecture/week42-configuration-epochs.md) — List the persistent configuration fields and define what an epoch authorizes. Trace a restart and a stale-epoch request through the actual configuration checks.

- [ ] [Week 42 evaluation record](../docs/benchmarks/week42.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

## Tutor record

[Week 42 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Represent durable placement | Unassessed | | |
| Check epochs on requests | Unassessed | | |
| Verify restart agreement | Unassessed | | |
| Separate placement from leader hints | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week42/assignment.md` and the linked work.”
