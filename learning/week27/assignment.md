# Week 27 assignment · Consistency models and CAP

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Gilbert and Lynch on CAP and revisit Herlihy and Wing. Write the single-key sequential specification.
- **Day 2 · 2h** — Compare linearizability, sequential consistency, eventual consistency, and quorum reads and writes on a two-replica timeline.
- **Day 3 · 2h** — Build a deliberately naive two-replica store that returns local results and copies writes asynchronously.
- **Day 4 · 2h** — Control replication delivery and partition the replicas. Record client invocations, responses, and the replica used.
- **Day 5 · 2h** — Produce a stale read following a completed write and test whether any allowed linearization explains the history.
- **Day 6 · 2h** — Accept conflicting writes across a partition. Record the history and which requests completed under the chosen availability behavior.
- **Day 7 · 1h** — Defend the CAP argument using the partition history and explain why replication alone cannot provide strong consistency.

</details>

## Reading and preparation

### Watch

- [ ] Pause at a history with overlapping operations. Give one legal sequential order, then change one response so that no order respects real time. [Martin Kleppmann, Distributed Systems 7.2 · Linearizability](https://www.youtube.com/watch?v=noUNH3jDLC0)

  **My notes or work** — _Write here or link to the requested work._

### Read and annotate

- [ ] Read §2 and the proof of Theorem 1 in §3.1, PDF pp. 2–5. Draw the write on one side of a partition, then the subsequent read on the other. Identify the reply that would break atomicity and the wait that would break availability. [Gilbert and Lynch, Brewer’s Conjecture (2002)](https://www.comp.nus.edu.sg/~gilbert/pubs/BrewersConjecture-SigAct.pdf#page=2)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read §2.1–2.2, PDF pp. 5–7. Label the invocation, response, and real-time precedence constraints in your drawing. [Herlihy and Wing, Linearizability (1990)](https://cs.brown.edu/~mph/HerlihyW90/p463-herlihy.pdf#page=5)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read printed pp. 335–338 on the cost of linearizability. Mark what a client on each side of the partition can observe. [Kleppmann, Designing Data-Intensive Applications, 1st ed. (2017), ch. 9](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch09.html)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Bring a two-replica history for the Week 27 experiment. State which outcomes linearizability, sequential consistency, and eventual consistency allow, and whether a quorum is reachable on each side.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Keep the naive two-replica experiment separate from the durable engine. Make local execution and asynchronous copying distinguishable in the log.

- [ ] Expose a way to hold replication messages to create a partition. Send clients to either replica so a conflicting write can be exercised.

- [ ] For each request capture invocation, return, value, replica, and any relevant replication event.

### Starter files and interfaces

- [ ] [Two-replica store](../../code/internal/asyncstore/pair.go) — Implement `Pair.Put`, `Get`, `SetPartition`, `Pending`, and `Deliver`. Use `History` to distinguish client observations from asynchronous copies.
- [ ] [Partition scenarios](../../code/internal/asyncstore/pair_test.go) — Complete the stale-read and conflicting-write experiments. Keep the order of invocations, returns, and deliveries for the evidence sheet.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 27 evaluation record](../docs/benchmarks/week27.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Complete a write on one side while replication is held, then invoke a read on the other. Give the exact response and real-time precedence.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Accept writes on both sides for the same key. Record each observed value and the message events around partition healing.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Compare the recorded histories with the single-key specification. Label the observation that rules out a legal linearization.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Why did a second replica fail to prevent the stale read? Which guarantee did the service give up to complete the request during the partition?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] State what CAP says under the paper's assumptions. Use the history to distinguish linearizability from weaker ordering or convergence promises.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/architecture/week27-replica-histories-and-cap.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Build an experimental two-replica store with asynchronous copying and capture stale-read and conflicting-write histories during partitions.

- [ ] [learning/docs/architecture/week27-replica-histories-and-cap.md](../docs/architecture/week27-replica-histories-and-cap.md) — Use a partition history to define the consistency and availability tradeoff in the naive two-replica store.

- [ ] [learning/docs/benchmarks/week27.md](../docs/benchmarks/week27.md) — Record a stale read and conflicting writes, including the event sequence that violates linearizability.

## Tutor record

[Week 27 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Real-time precedence | Unassessed | | |
| Replication history | Unassessed | | |
| Partition conflicts | Unassessed | | |
| Consistency argument | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week27/assignment.md` and the linked work.”
