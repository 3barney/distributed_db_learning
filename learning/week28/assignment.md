# Week 28 assignment · Deterministic distributed simulation

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read MIT 6.5840's testing and lab guidance and selected FoundationDB architecture material on testing.
- **Day 2 · 2h** — Specify simulated time, process identity, queued messages, and which choices the pseudo-random seed controls.
- **Day 3 · 2h** — Implement configurable message delay, loss, duplication, partition rules, and manual delivery of queued messages.
- **Day 4 · 2h** — Support disconnect, process-model restart, and partition healing. Distinguish durable model state from volatile state.
- **Day 5 · 2h** — Generate a failure history and replay it from the same seed. Compare event order and client-visible outcomes.
- **Day 6 · 2h** — Exercise disconnect, delayed delivery, restart, and partition healing. Replay a stale read from Week 27's two-replica experiment.
- **Day 7 · 1h** — Write the laboratory handoff and explain delivery, execution, and durable acknowledgment using one request trace.

</details>

## Reading and preparation

### Watch

- [ ] Focus on the simulated network and the use of reproducible randomness. Pick one delayed message and list the scheduling decisions the simulator must repeat to deliver it in exactly the same position. [Will Wilson, Testing Distributed Systems w/ Deterministic Simulation](https://www.youtube.com/watch?v=4fFDFbi3toc)

  **My notes or work** — _Write here or link to the requested work._

### Read and annotate

- [ ] Read §4, “Simulation Testing,” PDF pp. 8–9. Separate deterministic scheduling, injected failures, and the workload that detects a bad outcome. [Zhou et al., FoundationDB (2021)](https://www.foundationdb.org/files/fdb-paper.pdf#page=8)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read the tester-timeline paragraph in “Part 3A: leader election.” Follow its example visualization and choose three events your own simulator should record. [MIT 6.5840, Lab 3 · Raft](https://pdos.csail.mit.edu/6.5840/labs/lab-raft1.html)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read printed pp. 277–281 on unreliable networks and fault detection. For one timeout, write down two possible underlying event sequences. [Kleppmann, Designing Data-Intensive Applications, 1st ed. (2017), ch. 8](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch08.html)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Sketch a seed, an initial event queue, and a delivery order that produces a partition and recovery. Mark delivery, execution, and durable acknowledgment at separate points.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Represent queued messages and give the test controller a manual delivery operation. Support configurable delay, loss, duplication, and partitions.

- [ ] Control scheduling choices with a deterministic pseudo-random seed. Record the initial state, rules, seed, and event sequence needed for replay.

- [ ] Implement disconnect, restart of a process model, and partition healing with an explicit policy for queued messages and volatile state.

### Starter files and interfaces

- [ ] [Simulated network and process contract](../../code/testkit/simulator/network.go) — Implement `Process`, `Network`, and its manual and seeded delivery controls. Use `Run`, `Record`, and `Replay` to preserve the conditions for reproducing a failure.
- [ ] [Replay and fault trials](../../code/testkit/simulator/network_test.go) — Complete `TestSeededReplay` and `TestDeliveryFaultsAndRestart`, including a restart with messages still queued.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 28 evaluation record](../docs/benchmarks/week28.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Use the same initial state, configuration, seed, and manual actions twice. Compare the resulting event sequence and observed outcomes.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Demonstrate a node disconnect, delayed message, process-model restart, and healed partition. Exercise loss and duplication rules on named messages.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Reproduce a stale read. Identify the partition, held delivery, completed write, and subsequent read in the trace.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Why is a replayable failure easier to diagnose than a failure that depends on wall-clock scheduling? What must be held constant besides the seed?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Use one traced operation to distinguish message delivery, execution, and durable acknowledgment.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/architecture/week28-deterministic-simulator.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Build a seeded simulated network with delay, loss, duplication, partitions, manual delivery, and process-model restart, and provide replayable scenarios.

- [ ] [learning/docs/architecture/week28-deterministic-simulator.md](../docs/architecture/week28-deterministic-simulator.md) — Specify the simulator's event model, failure controls, replay contract, and relationship to the single-node RPC database.

- [ ] [learning/docs/benchmarks/week28.md](../docs/benchmarks/week28.md) — Record a same-seed replay, controlled failures, and a concrete stale-read history for the distributed systems laboratory.

## Milestone 4 · Distributed systems laboratory

- [ ] The laboratory combines a network-accessible single-node database and a simulator for controlled failures.

- [ ] Explain one concrete stale-read history.

- [ ] Reproduce a network partition.

- [ ] Distinguish message delivery, operation execution, and durable acknowledgment in the trace.

**Demonstration and critical checks** — _Link to the results that satisfy this checkpoint and identify any outstanding check._

The [assessment rubric](../docs/milestones.md#what-to-score) requires at least 80/100 and passing results on every critical correctness test.

## Tutor record

[Week 28 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Deterministic replay | Unassessed | | |
| Fault controls | Unassessed | | |
| Restart semantics | Unassessed | | |
| Stale-read evidence | Unassessed | | |
| Failure interpretation | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week28/assignment.md` and the linked work.”
