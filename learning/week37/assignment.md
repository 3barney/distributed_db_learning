# Week 37 assignment · Raft fault-injection campaign

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Revisit the Raft safety argument and the MIT 6.5840 testing material.
- **Day 2 · 2h** — Express election safety, log matching, committed-prefix preservation, and state-machine agreement as checks.
- **Day 3 · 2h** — Extend the simulator with seeded elections, replication delays, and partitions.
- **Day 4 · 2h** — Combine restarts and snapshot events with the existing seeded scenarios.
- **Day 5 · 2h** — Run hundreds of deterministic seeds. Capture enough history to replay each failure.
- **Day 6 · 2h** — Replay failing seeds or inspect a run that stalled. Check whether safety or progress was affected.
- **Day 7 · 1h** — Write up the checked properties and explain one execution from its trace.

</details>

## Reading and preparation

### Watch

- [ ] Revisit the replay discussion. For the Raft campaign, pick one partition, restart, and message-delivery order. Write down everything beyond the seed that a second run needs to reproduce the same history. [Will Wilson, Testing Distributed Systems w/ Deterministic Simulation](https://www.youtube.com/watch?v=4fFDFbi3toc)

  **My notes or work** — _Write here or link to the requested work._

### Read and annotate

- [ ] Read Figure 3, PDF p. 5, and §5.4.3, PDF p. 9. For election safety, log matching, committed-prefix preservation, and state-machine agreement, name the term, index, or value to capture. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=5)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read the test descriptions and timeline guidance under Parts 3A–3D. Select one election, replication, persistence, and snapshot scenario for your deterministic test harness. [MIT 6.5840, Lab 3 · Raft](https://pdos.csail.mit.edu/6.5840/labs/lab-raft1.html)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read printed pp. 306–309 on the system model, safety, and liveness. Give an example of a run that stops making progress while preserving the chosen safety property. [Kleppmann, Designing Data-Intensive Applications, 1st ed. (2017), ch. 8](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch08.html)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Prepare one trace that pauses during a partition and another that applies two different commands at one index. Specify which monitor should report a failure and which events establish the verdict.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Extend the deterministic simulator from Week 28 with elections, message delivery, partitions, restarts, and snapshot events. Save the seed and event sequence with a failed check.

- [ ] Check for multiple leaders within a term, inconsistent prefixes when index and term match, loss or replacement of a committed prefix, and disagreement over commands applied at the same index. Track logical prefixes across snapshot truncation.

### Starter files and interfaces

- [ ] [Campaign and safety properties](../../code/testkit/simulator/raft_campaign.go) — Implement `RunRaftCampaign` and the four `Check…` functions. Retain observations across log truncation and restart.
- [ ] [Scheduler and replay](../../code/testkit/simulator/network.go) — Use `Network` to schedule elections, appends, snapshots, process restarts, partitions, and healing. Save the run and initial conditions for any violation.
- [ ] [Seed campaign entry point](../../code/testkit/simulator/network_test.go) — Complete `TestRaftSafetyAcrossSeeds`, using hundreds of seeds and replaying a failure before diagnosing it.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 37 evaluation record](../docs/benchmarks/week37.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Run hundreds of deterministic seeds. Record the seed range, event limits, failure counts, and the first event at which any safety check failed. Preserve failing seeds for replay.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Replay a failure with the same parameters and compare the first divergent event. If every safety check passes, use a partition trace to show how progress can still pause.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Define each of the four properties and the observations needed to check it.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Annotate a trace at a decision point and distinguish a safety failure from a temporary loss of progress.

  **My answer or report section** — _Write here or link to your explanation._

### Defend without notes

- [ ] What is the first event that proves a safety property was violated?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Under which network and quorum conditions does a lack of progress have a different explanation?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] A seeded Raft simulation campaign with election, replication, partition, restart, and snapshot events and four explicit safety checks.

- [ ] [Raft safety properties](../docs/algorithms/week37-raft-safety.md) — Define each of the four properties and the observations needed to check it. Annotate a trace at a decision point and distinguish a safety failure from a temporary loss of progress.

- [ ] [Week 37 evaluation record](../docs/benchmarks/week37.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

## Tutor record

[Week 37 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Replayable schedules | Unassessed | | |
| Election and log matching checks | Unassessed | | |
| Committed-prefix and application checks | Unassessed | | |
| Safety versus progress | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week37/assignment.md` and the linked work.”
