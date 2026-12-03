# Week 45 assignment · Observability and distributed debugging

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read The Tail at Scale and examine how latency percentiles describe a request population.
- **Day 2 · 2h** — Trace one client request across routing, replication, WAL, and compaction. Choose correlation fields.
- **Day 3 · 2h** — Instrument request latency, leader changes, replication lag, and per-shard request rates.
- **Day 4 · 2h** — Add WAL size, compaction time, and disk-usage measurements. Connect logs and traces to the metrics.
- **Day 5 · 2h** — Introduce a slow follower and compare its replication progress and request latency with the baseline.
- **Day 6 · 2h** — Distinguish leader instability from slow disk writes using the timeline and observed metrics.
- **Day 7 · 1h** — Write the diagnosis and explain how p99 can worsen while the mean stays stable.

</details>

## Reading and preparation

### Watch

- [ ] Watch Jeff Dean’s **Achieving Rapid Response Times in Large Online Services** (Velocity 2014). Pause at the fan-out example and predict how the probability of waiting for a slow response changes as the number of participants grows. [Individual keynote](https://www.youtube.com/watch?v=1-3Ahy7Fxsc)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Read Dean and Barroso, *The Tail at Scale*, **printed pp. 74–77** (PDF pp. 1–4). Identify two causes of latency variation and find the fan-out example. Mark which parts of its waiting rule apply to an AtlasDB quorum write. [Paper, starting on printed p. 74](https://cseweb.ucsd.edu/classes/sp18/cse124-a/post/schedule/p74-dean.pdf#page=1)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 1, **printed pp. 13–17**, “Describing Performance”. Sketch a distribution with the same median but a worse p99. Label the unit and observation interval. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch01.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Trace a single mutation from client through Raft to storage. Mark where a request ID, a duration, and a replication-lag measurement would help distinguish a slow follower from slow local writes.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Collect request latency, Raft leader changes, replication lag, WAL size, compaction time, disk usage, and per-shard request rates. Specify units, sampling intervals, and the node or shard each measurement describes.

- [ ] Link structured logs and traces to the corresponding request and shard. Ensure the test can distinguish an election from a slow persistence step.

### Starter files and interfaces

- [ ] [Metrics and request-event contracts](../../code/internal/cluster/observe/observe.go) — Implement `Recorder` in `Logger`. Collect client timings, correlated events, leader changes, replication lag, WAL and disk sizes, compaction durations, and interval request counts.
- [ ] [Slow-follower experiment](../../code/testkit/cluster_test.go) — Complete `TestSlowFollower` with the [cluster fixture](../../code/testkit/cluster.go). Compare ordinary and delayed-follower runs under the same workload.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 45 evaluation record](../docs/benchmarks/week45.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Measure an ordinary run, then slow one follower under the same workload. Compare its lag and the leader’s progress, client percentiles, and shard rates. Record if the client latency barely changes.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Use timestamped evidence to distinguish leader changes from slow disk writes. Identify which observations support or weaken each diagnosis.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Map each metric and correlated event to the component and question it describes.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Build a short timeline and justify a diagnosis using observations from the normal and slow-follower runs.

  **My answer or report section** — _Write here or link to your explanation._

### Defend without notes

- [ ] How could a stable mean coexist with a worse p99?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Which measurement locates a slow follower, and what further evidence identifies the effect on clients?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Per-request and per-shard instrumentation with a reproducible slow-follower diagnosis.

- [ ] [Tracing a slow follower](../docs/architecture/week45-observability.md) — Map each metric and correlated event to the component and question it describes. Build a short timeline and justify a diagnosis using observations from the normal and slow-follower runs.

- [ ] [Week 45 evaluation record](../docs/benchmarks/week45.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

## Tutor record

[Week 45 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Choose correlation fields | Unassessed | | |
| Interpret latency distributions | Unassessed | | |
| Measure per-replica lag | Unassessed | | |
| Test a diagnosis with timing evidence | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week45/assignment.md` and the linked work.”
