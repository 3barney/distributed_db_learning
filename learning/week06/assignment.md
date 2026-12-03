# Week 6 assignment · Skip lists and randomized algorithms

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Pugh and draw the search path through a small multi-level list.
- **Day 2 · 2h** — Study randomized height selection and set up an expected-cost argument.
- **Day 3 · 2h** — Implement ordered search, insertion, and updates for byte-array keys.
- **Day 4 · 2h** — Add deletion, lower-bound lookup, and range iteration. Check the ordering at each level.
- **Day 5 · 2h** — Run 100 seeds and collect maximum height, search comparisons, and node counts per level.
- **Day 6 · 2h** — Compare search and insertion costs against the Week 4 AVL tree on matching workloads.
- **Day 7 · 1h** — Defend expected and worst-case search costs and explain the implications of concurrent access.

</details>

## Reading and preparation

### Watch

- [ ] Watch [MIT 6.046J, Lecture 7 · Randomization: Skip Lists](https://ocw.mit.edu/courses/6-046j-design-and-analysis-of-algorithms-spring-2015/resources/lecture-7-randomization-skip-lists/). Stop at a search path. Trace it forward on your own diagram, then backward for the expected-cost argument.

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Read William Pugh (1990), journal pp. 668–674. Use pp. 668–670 to trace search, insertion, and deletion, then pp. 671–674 to identify the assumptions behind expected search cost. [Skip Lists: A Probabilistic Alternative to Balanced Trees](https://doi.org/10.1145/78973.78977)

  **My notes or work** — _Write here or link to the requested work._

- [ ] For the height calculation, read the geometric-distribution discussion beginning on pp. 1196–1198 of [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), Appendix C.4. For promotion probability one half, calculate the expected number of nodes reaching each of the first four levels. [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Draw a lower-bound lookup for an absent key, predict the per-level counts in a 1,024-node list, and describe a legal layout with a linear search path. Keep the predictions for the 100-seed experiment and the comparison with AVL.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Build an ordered skip list with byte-array keys and repeatable randomized height selection. Support insertion and update of an existing key.

- [ ] Add deletion, lower-bound search, and range iteration. Specify ordering and the range endpoints your iterator includes.

- [ ] Check that each level is ordered and that every higher-level node appears below. Keep this implementation for the Week 13 memtable.

### Starter files and interfaces

- [ ] [Seeded skip list](../../code/internal/algolab/skiplist/list.go) — Implement `List[V]` with byte keys, repeatable heights, point operations, `LowerBound`, and `Range`. `Check` and `Stats` expose the evidence needed for the seeded experiment.
- [ ] [Ordering and seed experiment](../../code/internal/algolab/skiplist/list_test.go) — Fill in the reference comparisons and level checks, then compare 100 seeds with the [Week 4 AVL tree](../../code/internal/algolab/avl/tree.go).

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 6 evaluation record](../docs/benchmarks/week06.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Across 100 random seeds, record maximum height, average search comparisons, and the number of nodes at each level. Preserve the workload and seed for outliers.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Compare skip-list and AVL search and insertion costs using corresponding key sequences. State whether you count comparisons, measure elapsed time, or both.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Test deletion, updates, and lower bounds below, within, and above the key range. Compare range output with the sorted reference keys.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

Prepare each answer using your implementation and results, then rehearse with your notes closed.

- [ ] Derive expected O(log n) search under your height-selection rule. Which part of the argument depends on randomness?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Construct a valid skip-list shape needing O(n) search and explain how it satisfies the ordering invariant.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Which reads and pointer updates would need coordination under concurrent access?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Submit the byte-key skip list, lower-bound and range iterators, ordering checks, and seeded AVL comparison.

- [ ] [Probabilistic skip-list search](../docs/algorithms/week06-skip-list.md) — State the ordering invariant, derive expected search cost, give a worst case, and identify what concurrent access would change.

- [ ] [Week 6 evaluation record](../docs/benchmarks/week06.md) — Record all 100 seeds or a reproducible way to obtain them, the height and level distributions, mean search comparisons, and the matched AVL comparison.

## Tutor record

[Week 6 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Skip-list ordering | Unassessed | | |
| Updates and deletion | Unassessed | | |
| Lower bounds and range iteration | Unassessed | | |
| Random height and expected cost | Unassessed | | |
| Seeded comparisons with AVL | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week06/assignment.md` and the linked work.”
