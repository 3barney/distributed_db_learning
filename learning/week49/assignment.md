# Week 49 assignment · Correctness testing

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Elle’s motivation and draw a short history of overlapping single-key operations with distinct client identities.
- **Day 2 · 2h** — Specify the sequential behavior of GET, PUT, DELETE, and CAS. Define how the recorder will represent a timeout or missing completion.
- **Day 3 · 2h** — Build a history recorder that pairs each invocation with its response and preserves the operation arguments, result, client, and times.
- **Day 4 · 2h** — Check a small history by hand and with a linearizability checker. Include a stale read after an acknowledged write to exercise rejection.
- **Day 5 · 2h** — Run concurrent clients while stopping nodes, partitioning the local network, restarting followers, and changing leaders.
- **Day 6 · 2h** — Check larger histories with Porcupine or an equivalent established checker. Save the model, input, verdict, and fault schedule for replay.
- **Day 7 · 1h** — Write the evidence report and explain which executions your checks cover and which correctness claims still require an argument.

</details>

## Reading and preparation

### Watch

- [ ] Watch Martin Kleppmann’s **Distributed Systems 7.2: Linearizability**. Pause on the operation-history diagrams. Mark one real-time ordering constraint and one pair of operations that may be reordered. [Individual lecture](https://www.youtube.com/watch?v=noUNH3jDLC0)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Read the introduction and §3.2 of Kingsbury and Alvaro’s *Elle*. Use the definitions of observations and interpretations to distinguish a client-visible event from an inferred dependency. [Elle, PDF pp. 1–2](https://www.vldb.org/pvldb/vol14/p268-alvaro.pdf#page=1) · [Elle, PDF pp. 4–6](https://www.vldb.org/pvldb/vol14/p268-alvaro.pdf#page=4)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 9, **printed pp. 324–329**, “Linearizability” and “What Makes a System Linearizable?”. Identify when a legal single-key history can place an operation between invocation and completion. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch09.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Draw two histories using the same PUT and GET: one where the calls overlap and one where the GET starts after the PUT succeeds. Predict the permitted values in each. Use the Week 27 stale-read history to construct a case your checker should reject. [Week 27 evidence](../docs/benchmarks/week27.md)

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Use `code/testkit/histories/` for the recorder that drives the local cluster. Give every invocation an operation ID and a client ID. Capture invocation and completion times, input, outcome, returned value, and any timeout. State how times from different clients become comparable.

- [ ] Define a sequential model for the single-key operations you check, including failed conditional updates. Connect the recorder to a small-history checker and an established checker such as Porcupine for larger runs. Preserve unresolved calls so that an ambiguous timeout cannot silently become an assumed failure. [Porcupine](https://github.com/anishathalye/porcupine)

### Starter files and interfaces

- [ ] [History recorder and sequential model](../../code/testkit/histories/history.go) — Implement `Invoke`, `Complete`, `History`, and `Step`. Specify timeout semantics and preserve calls without completions.
- [ ] [History-checker boundaries](../../code/testkit/histories/history.go) — Use `CheckSmall` for a hand-checkable history and `CheckLarge` for the chosen established checker. Supply its adapter when you reach this week.
- [ ] [Control and fault scenarios](../../code/testkit/histories/history_test.go) — Complete the legal, stale, and ambiguous controls, then collect histories from [TestFaultedHistories](../../code/testkit/cluster_test.go).

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 49 evaluation record](../docs/benchmarks/week49.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Check one known-legal history and one deliberately stale history. For each, write down the expected verdict before running the checker.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Run concurrent clients on the local cluster. Record operations during a node stop, a partition, a follower restart, and a forced leader change. Preserve client observations throughout recovery.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Check small histories and run the larger tests through the established checker. Record the sequential model, seed or exact schedule, raw history, and checker settings. Label incomplete or timed-out checks separately.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] For a rejected history, isolate the conflicting calls and the real-time precedence constraint. For an accepted one, exhibit a legal ordering for a small excerpt.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Use one recorded history to distinguish **invocation**, **completion**, and **linearization point**. Explain what Elle infers in its own setting and what property your AtlasDB checker actually checks.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Give your verdict for a small overlapping history without looking at the checker output. Explain the assumptions behind that verdict, what passing the recorded tests establishes, and why finite testing leaves other executions open.

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] **Build and verify.** A history recorder, a single-key model, and small- and large-history checker runs under the specified failures.

- [ ] [History format and sequential model](../docs/architecture/week49-history-model.md) — Specify observable operations, client/operation identities, timing, legal results, and the treatment of incomplete calls.

- [ ] [Week 49 history-checking evidence](../docs/benchmarks/week49.md) — Include the command, model version, fault schedule, raw history location, and verdict. Preserve a passing control, a failing control, and results from the larger runs.

## Tutor record

[Week 49 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Record invocations and responses | Unassessed | | |
| Specify the sequential model | Unassessed | | |
| Handle ambiguous outcomes | Unassessed | | |
| Interpret checker verdicts | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week49/assignment.md` and the linked work.”
