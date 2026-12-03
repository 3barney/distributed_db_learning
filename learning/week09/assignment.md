# Week 9 assignment · Bloom filters, bitsets, and probabilistic analysis

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Bloom and study how multiple hashes map keys to bit positions.
- **Day 2 · 2h** — Derive a predicted false-positive rate and distinguish a positive result from a membership guarantee.
- **Day 3 · 2h** — Build a bitset-backed filter with configurable bit count and hash count.
- **Day 4 · 2h** — Add serialization and deserialization. Check membership before and after a round trip.
- **Day 5 · 2h** — Insert 100,000 keys and test them for false negatives. Query 100,000 known absent keys.
- **Day 6 · 2h** — Compare measured false-positive rates against predictions for the chosen parameters.
- **Day 7 · 1h** — Explain the membership guarantee, the assumptions of the rate estimate, and the risk of clearing bits.

</details>

## Reading and preparation

### Watch

- [ ] Watch the opening Bloom-filter demonstration in [CMU 15-445, Fall 2025, Lecture 9 · Indexes & Filters II](https://www.youtube.com/watch?v=PjST2n7abAY). Pause after two keys are inserted. Before the lookup, mark which bits a third key would inspect.

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Read Burton Bloom (1970), journal pp. 422–426. Follow the bit-array construction in Method 2. Write down the permitted error and the tradeoff between memory and the fraction of absent keys reported present. [Space/Time Trade-offs in Hash Coding with Allowable Errors](https://crystal.uta.edu/~mcguigan/cse6350/papers/Bloom.pdf)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read [CMU Indexes II notes](https://15445.courses.cs.cmu.edu/fall2025/notes/09-indexes2.pdf), PDF pp. 1–2. Write the insertion and lookup rules in your own words, and explain why clearing a shared bit can lose another key. To review the probability notation, use [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), pp. 1184–1187, Appendix C.2. [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Define m, n, and k and make a prediction for the false-positive rate at two bit budgets. Describe how double hashing supplies k positions. Keep the predictions and your hand-worked example for the test with 100,000 absent queries.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Implement a bit-array Bloom filter with configurable bit count and hash count. Define how positions are derived and how membership results should be interpreted.

- [ ] Serialize and deserialize the filter, preserving all information needed to query it correctly after loading.

- [ ] Add tests for shared bit positions and for membership before and after serialization. Use disjoint present and absent sets for the probability experiment.

### Starter files and interfaces

- [ ] [Bloom filter](../../code/internal/algolab/bloom/filter.go) — Complete `New`, `Add`, `MayContain`, `MarshalBinary`, and `UnmarshalBinary`. Carry the configuration required to interpret the bits through a round trip.
- [ ] [Membership and false-positive checks](../../code/internal/algolab/bloom/filter_test.go) — Add shared-bit and serialization cases, then compare predicted and observed rates with disjoint 100,000-key sets.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 9 evaluation record](../docs/benchmarks/week09.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Insert 100,000 distinct keys, confirm each tests present, then query 100,000 known absent keys. Count false positives over absent queries and check for false negatives among inserted keys.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Compare each observed false-positive rate with `p ≈ (1 − exp(−kn/m))^k`, where m is bits, n is inserted elements, and k is hash count. Record the input and parameters for each run.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Repeat the membership checks after a serialization round trip. Investigate differences between predicted and observed rates using the hashing and workload assumptions.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

Prepare each answer using your implementation and results, then rehearse with your notes closed.

- [ ] Why must a conventional Bloom filter avoid false negatives for inserted keys? State the update and query assumptions.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Why can clearing bits on deletion hide another inserted key? Demonstrate with a small example.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Which aspects of the predicted false-positive probability depend on the assumptions you made about the hashes?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Submit the configurable filter, serialization round-trip tests, and the present/absent query experiment.

- [ ] [Bloom filter membership and error probability](../docs/algorithms/week09-bloom-filter.md) — State the membership guarantee, derive or motivate the rate estimate, and trace a deletion that would violate membership.

- [ ] [Week 9 evaluation record](../docs/benchmarks/week09.md) — List m, n, and k, false negatives on the inserted set, and observed and predicted false-positive rates on the 100,000 absent queries.

## Tutor record

[Week 9 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Bit positions and membership | Unassessed | | |
| Shared bits and deletion | Unassessed | | |
| Error-rate model | Unassessed | | |
| Serialization | Unassessed | | |
| Experiment design | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week09/assignment.md` and the linked work.”
