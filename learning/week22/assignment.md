# Week 22 assignment · Linearization points and conditional updates

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Herlihy and Wing. Draw invocation and response intervals for two overlapping operations.
- **Day 2 · 2h** — Define successful and failed CAS semantics and identify candidate linearization points in your mutation path.
- **Day 3 · 2h** — Build a single-writer request queue or a carefully locked mutation path that orders competing mutations.
- **Day 4 · 2h** — Add CAS and document the instant at which each outcome takes effect. Trace two clients using the same expected value.
- **Day 5 · 2h** — Run many goroutines incrementing one counter using CAS retry loops. Record successful updates and the final value.
- **Day 6 · 2h** — Repeat under contention and compare the final counter with the initial value plus successful increments. Analyze one conflicting attempt.
- **Day 7 · 1h** — Explain the linearization point and why locks alone do not establish the advertised semantics.

</details>

## Reading and preparation

### Watch

- [ ] Watch the register-history examples. Pause on an overlapping read and write and draw both legal orders before the lecturer discusses the outcome. [Martin Kleppmann · Distributed Systems 7.2, Linearizability](https://www.youtube.com/watch?v=noUNH3jDLC0)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Herlihy & Wing, “Linearizability” (1990), printed pp. 463–470. Follow the invocation/response examples through §§2.2–2.3. Write the sequential specification and real-time precedence constraint in your own words. [Herlihy and Wing paper](https://cs.brown.edu/~mph/HerlihyW90/p463-herlihy.pdf)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 7, printed pp. 242–245, “Preventing Lost Updates,” and chapter 9, pp. 324–329, through “What Makes a System Linearizable?” Use one CAS attempt to connect the two readings. [O’Reilly, chapter 7](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch07.html) · [O’Reilly, chapter 9](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch09.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Start a key at 0 and draw two overlapping CAS operations that both expect 0, followed by a GET. Enumerate the legal results, place candidate linearization points inside the operation intervals, and explain what a history with two successful CAS returns would imply.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Define match and mismatch outcomes, including what callers observe when a key is absent.

- [ ] Choose one mutation path from the curriculum. Mark the state checked by CAS, the state it changes, and how other operations can observe each outcome.

- [ ] Use a CAS loop in each counter client, distinguishing a comparison failure from a successful increment.

### Starter files and interfaces

- [ ] Implement `DB.CompareAndSwap` and coordinate it with the other mutation methods. `ExpectedValue.Exists` represents the expected presence separately from an empty value. A successful comparison installs the replacement. [CAS stub](../../code/internal/storage/engine/concurrent.go) · [Expected value](../../code/internal/storage/storage.go) · [Other mutation methods](../../code/internal/storage/engine/engine.go)
- [ ] Fill in `TestContendedCAS` with conflicting attempts and counter increments, retaining their invocation and completion intervals. [CAS test](../../code/internal/storage/engine/engine_test.go)

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 22 evaluation record](../docs/benchmarks/week22.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Start many goroutines on the same known counter. Log attempts, successes, initial value, and final value.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Verify that every successful increment contributes exactly one to the counter. Force overlapping attempts based on the same observed value and inspect their outcomes.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Capture a short invocation/response trace and match it to the stated linearization points.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Where is the linearization point for a successful CAS and for a mismatch? Justify both using a real history.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] What incorrect history can arise if the comparison and update are separately locked? Which guarantee does your design rely on?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/architecture/week22-cas-linearization.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Add a serialized or carefully locked mutation path, implement compare-and-swap, and test contended conditional increments.

- [ ] [learning/docs/architecture/week22-cas-linearization.md](../docs/architecture/week22-cas-linearization.md) — Specify CAS and its linearization points, using a contended history to justify the chosen mutation path.

- [ ] [learning/docs/benchmarks/week22.md](../docs/benchmarks/week22.md) — Record the contended counter test and show that the successful increment count agrees with the final counter.

## Tutor record

[Week 22 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| CAS match semantics | Unassessed | | |
| Linearization | Unassessed | | |
| Contended updates | Unassessed | | |
| Concurrent evidence | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week22/assignment.md` and the linked work.”
