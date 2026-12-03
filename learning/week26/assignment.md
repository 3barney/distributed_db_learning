# Week 26 assignment · Clocks, ordering, and failure models

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Lamport on physical clocks, logical clocks, and happens-before. Draw an event graph with two processes.
- **Day 2 · 2h** — Classify event pairs as ordered or concurrent. Contrast crash-stop, crash-recovery, delay, and partition in the simulator's model.
- **Day 3 · 2h** — Implement local, send, and receive events with a Lamport clock at each process.
- **Day 4 · 2h** — Generate message exchanges and reconstruct causal relationships using process order and send/receive edges.
- **Day 5 · 2h** — Produce two causally unordered events and compare their logical and wall-clock timestamps.
- **Day 6 · 2h** — Compare a delayed reply with an unresponsive process. Record what a timeout reveals and what it leaves unresolved.
- **Day 7 · 1h** — Explain the difference between safety and liveness using your own event trace.

</details>

## Reading and preparation

### Watch

- [ ] Watch the Lamport timestamp walkthrough. Pause before the receive event, compute its timestamp, and test whether timestamps alone reveal a causal link between two events on different processes. [Martin Kleppmann · Distributed Systems 4.1, Logical time](https://www.youtube.com/watch?v=x-D8iFU1d-o)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Lamport, “Time, Clocks, and the Ordering of Events in a Distributed System” (1978), printed pp. 558–561. Redraw the event diagram, mark local and message edges, and restate the clock condition. Explain the significance of two events with no directed path between them. [Lamport paper](https://lamport.azurewebsites.net/pubs/time-clocks.pdf)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 8, printed pp. 280–283 on fault detection and timeouts, and pp. 287–291 on clocks. Name a delayed-message execution and a crashed-process execution that produce the same local observation. [O’Reilly, chapter 8](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch08.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Draw a three-process history with one message exchange and one concurrent pair. Annotate it with logical timestamps and a plausible conflicting wall-clock order. For a timeout, identify the safety claim you can still preserve and the progress claim that depends on the failure assumptions.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Give each simulated process a logical clock and support local events and message sends and receives.

- [ ] Record process IDs, event IDs, message identity, and both clock readings when available. Make the event graph reconstructable from the trace.

- [ ] Construct an execution with both a causal chain and two independent events. Provide a way to change their wall-clock timestamps without changing the message edges.

### Starter files and interfaces

- [ ] Implement `Lamport.Tick` and `Lamport.Receive`, then fill in `Simulator.Local`, `Send`, `Deliver`, and `History`. The caller supplies wall-clock timestamps so the same message graph can be replayed under different clock readings. [Clock and event simulator](../../code/internal/clock/clock.go)
- [ ] Fill in `TestCausalEdges` and `TestTimeoutObservations` with independently scheduled events, a send/receive chain, and two locally indistinguishable timeouts. [Clock test stubs](../../code/internal/clock/clock_test.go)

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 26 evaluation record](../docs/benchmarks/week26.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Check that each causal edge is consistent with the logical timestamps and validate one longer causal chain by hand.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Exhibit two events with no path in either direction. Document why ordering their timestamps alone cannot establish causation.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Trace two executions that look identical to a waiting process at timeout, one with a delayed response and one with a crash or partition.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Which direction of implication relates happens-before and a smaller Lamport timestamp? Defend it using your traces.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Why can a timeout fail to distinguish delay from a dead machine? Give separate safety and liveness claims for the same scenario.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/algorithms/week26-logical-clocks.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Implement Lamport logical clocks and a small event simulator that records local events, sends, receives, and causal edges.

- [ ] [learning/docs/algorithms/week26-logical-clocks.md](../docs/algorithms/week26-logical-clocks.md) — Define the event model, Lamport clock rules, failure assumptions, and the limits of timestamp-based ordering.

- [ ] [learning/docs/benchmarks/week26.md](../docs/benchmarks/week26.md) — Record ordered and concurrent event pairs and a timeout trace that leaves the remote process's state ambiguous.

## Tutor record

[Week 26 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Logical clock updates | Unassessed | | |
| Causal graph | Unassessed | | |
| Concurrent events | Unassessed | | |
| Failure observations | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week26/assignment.md` and the linked work.”
