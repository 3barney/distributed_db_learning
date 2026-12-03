# Week 3 assignment · Hash tables from scratch

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read the hashing chapter and trace collision handling under chaining and open addressing.
- **Day 2 · 2h** — Study universal hashing and trace a probe sequence through a collision, deletion, and reinsertion.
- **Day 3 · 2h** — Implement open-addressed lookup and insertion for byte-string keys.
- **Day 4 · 2h** — Complete deletion, tombstone reuse, and resizing. Check probe behavior across a resize.
- **Day 5 · 2h** — Compare 10,000 randomized operation sequences with a Go map and exercise forced collisions.
- **Day 6 · 2h** — Measure probes at load factors 0.5, 0.7, and 0.9 for successful and unsuccessful searches.
- **Day 7 · 1h** — Explain the measurements, tombstone behavior, and the limits of hash indexes.

</details>

## Reading and preparation

### Watch

- [ ] Watch [MIT 6.006, Lecture 4 · Hashing](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/resources/lecture-4-hashing/). Pause at the explanation of chaining and hash families. State which choice is random and which properties of the input remain fixed.

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] In [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), read pp. 275–281 (§11.2), 282–292 (§11.3), and 293–300 (§11.4). Draw a small table and trace the same colliding keys under chaining, linear probing, quadratic probing, and double hashing. [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read Carter and Wegman (1979), journal pp. 143–146, from the problem statement through the opening results for universal classes. Describe the collision guarantee for two fixed distinct keys and the source of the averaging. [Universal Classes of Hash Functions](https://www.sciencedirect.com/science/article/pii/0022000079900448)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Delete a key from the middle of a probe sequence and search for the next key. Mark where a lookup may stop, where it must continue, and how your Week 3 tests will force that case. Predict which probes will increase as the table fills.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Implement `Put`, `Get`, and `Delete` on byte-string keys using an open-addressed table. Choose a probe rule and document how you detect a complete traversal. Use the built-in map only as a test oracle.

- [ ] Represent empty, occupied, and deleted slots. Check replacement of an existing key, reinsertion of a deleted key, and lookup across a tombstone.

- [ ] Add resizing and exercise it while both live entries and tombstones are present. Count probes for use in the load-factor experiment.

### Starter files and interfaces

- [ ] [Open-addressed table](../../code/internal/algolab/hashtable/table.go) — Implement `New`, `Put`, `Get`, and `Delete`. `Hash` lets your tests force collisions. `Stats` supplies the counts for your load-factor investigation.
- [ ] [Hash-table experiments](../../code/internal/algolab/hashtable/table_test.go) — Complete the collision/resize cases, 10,000-sequence reference comparison, and probe-count benchmarks.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 3 evaluation record](../docs/benchmarks/week03.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Generate 10,000 random operation sequences and compare outcomes with a Go map. Record the seed and shortest known failing sequence when a mismatch appears.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Force several distinct keys onto one initial bucket. Delete the first colliding key, look up the others, reinsert, and repeat around a resize.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] At load factors 0.5, 0.7, and 0.9, measure probes for hits and misses. Record live-entry and tombstone counts so the results can be interpreted.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

Prepare each answer using your implementation and results, then rehearse with your notes closed.

- [ ] Why does probe cost change as the table fills? Use a measured hit and a measured miss to illustrate.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Trace a lookup after deletion to justify the tombstone rule. When is a formerly deleted slot safe to reuse?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] When would the access pattern of a database index make a hash table unsuitable?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Submit the open-addressed byte-key table, resize and deletion tests, map-based randomized checks, and probe-count experiment.

- [ ] [Probing, tombstones, and load factor](../docs/algorithms/week03-hash-tables.md) — Document the probe rule, collision assumptions, tombstone invariant, resize behavior, and a workload poorly served by hashing.

- [ ] [Week 3 evaluation record](../docs/benchmarks/week03.md) — Report the 10,000 sequences, forced-collision cases, and hit/miss probes at each assigned load factor.

## Tutor record

[Week 3 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Open addressing and probe termination | Unassessed | | |
| Tombstones and replacement | Unassessed | | |
| Resizing under collisions | Unassessed | | |
| Reference-model testing | Unassessed | | |
| Probe-cost interpretation | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week03/assignment.md` and the linked work.”
