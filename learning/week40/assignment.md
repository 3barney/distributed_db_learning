# Week 40 assignment · Client routing

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Dynamo’s partitioning and request-coordination sections and trace one routed mutation.
- **Day 2 · 2h** — Specify what the router caches about shards, leaders, and configuration versions.
- **Day 3 · 2h** — Implement key-to-shard routing and discovery of the shard’s current Raft leader.
- **Day 4 · 2h** — Handle redirects, stale hints, and retryable failures while preserving the mutation’s request identity.
- **Day 5 · 2h** — Force an election during a stream of requests. Record the old target, redirects, and final accepting leader.
- **Day 6 · 2h** — Verify that successful writes reached the authoritative shard and that stale hints led to safe outcomes.
- **Day 7 · 1h** — Document the request trace and explain why servers validate routing information.

</details>

## Reading and preparation

### Watch

- [ ] Watch Harshit Gangal’s **Life of a Query in Vitess** (FOSDEM 2023). Follow a client request through the routing layer to the database that owns its data. Draw that part of the path again using AtlasDB’s router, shard ID, and leader hint. [Individual recording (MP4)](https://video.fosdem.org/2023/K.3.201/life_query_vitess.mp4) · [Talk page with alternate format](https://archive.fosdem.org/2023/schedule/event/life_query_vitess/)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 6, **printed pp. 214–216**, “Request Routing” through the start of “Parallel Query Execution”. Label where each routing option keeps its placement information. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch06.html)

  **My notes or work** — _Write here or link to the requested work._

- [ ] In *Dynamo* §§4.2–4.3 and the opening of §4.5, follow a key from the ring to a preference list and a coordinator. Mark where that coordinator’s role differs from a Raft leader’s. [Dynamo, PDF pp. 5–7](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf#page=5)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Trace two attempts with the same request ID across a leader change. Show the wrong hint on the first attempt and the server check that keeps the request on the correct shard.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Route a key through the deterministic mapping to a logical shard, then resolve a leader hint. Define how a server checks that it can accept the request and which information it returns on redirection.

- [ ] Handle stale hints and retryable failures while retaining the logical request identity. Record enough information to reconstruct where a successful request was applied.

### Starter files and interfaces

- [ ] [Client routing and redirects](../../code/internal/cluster/routing/router.go) — Implement `Router.Call` and `ValidateTarget` using `Directory` and `Transport`. Resolve retryable redirects while preserving the logical request ID.
- [ ] [RPC contracts](../../code/internal/network/rpc.go) — Carry the original `Request` and its response through the routing envelope.
- [ ] [Leader-change test](../../code/internal/cluster/routing/routing_test.go) — Complete `TestStaleLeaderHint` using an old leader hint and a deliberately wrong-shard hint.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 40 evaluation record](../docs/benchmarks/week40.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Run clients while forcing a leader change. Record the request ID, computed shard, hinted leader, actual accepting leader, and final reply. Verify that requests reach the new leader once a majority is available.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Supply a stale hint, including a hint that reaches the wrong group. Inspect each group’s applied state and confirm that only the authoritative shard accepted the mutation.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Draw the lookup, redirect, and retry path across a shard election.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Describe what the receiver validates and how the client preserves the same mutation identity across attempts.

  **My answer or report section** — _Write here or link to your explanation._

### Defend without notes

- [ ] Which routing information needs a version, and what can change independently of it?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Why can a stale cache preserve correctness when every receiving server checks its authority?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] A shard-aware router and client retry path with server-side ownership validation and leader-change tests.

- [ ] [Routing and stale leader hints](../docs/architecture/week40-client-routing.md) — Draw the lookup, redirect, and retry path across a shard election. Describe what the receiver validates and how the client preserves the same mutation identity across attempts.

- [ ] [Week 40 evaluation record](../docs/benchmarks/week40.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

## Tutor record

[Week 40 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Resolving the target shard | Unassessed | | |
| Leader hints and authority | Unassessed | | |
| Retry identity across redirects | Unassessed | | |
| Checking ownership in traces | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week40/assignment.md` and the linked work.”
