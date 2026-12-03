# Week 4 assignment · Binary search trees and balancing

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read about BST order, traversal, tree height, and the cost of recursion.
- **Day 2 · 2h** — Trace AVL insertion and deletion repairs. Mark each affected subtree height.
- **Day 3 · 2h** — Build BST search, insertion, deletion, and ordered iteration.
- **Day 4 · 2h** — Implement the same operations on the AVL tree, maintaining heights through rotations.
- **Day 5 · 2h** — Check ordering and AVL invariants after every mutation. Compare randomized operations with a reference.
- **Day 6 · 2h** — Insert 10,000 sorted keys into both trees and measure tree heights and search comparisons.
- **Day 7 · 1h** — Complete the Month 1 checkpoint and present the AVL height argument.

</details>

## Reading and preparation

### Watch

- [ ] Watch [MIT 6.006, Lecture 7 · Binary Trees, Part 2: AVL](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/resources/lecture-7-binary-trees-part-2-avl/). Pause at a single rotation and a double rotation. Redraw both, label subtree heights, and check the in-order sequence after each repair.

  **My notes or work** — _Write here or link to the requested work._

- [ ] Watch the opening tree-index discussion in [CMU 15-445, Fall 2025, Lecture 8 · Indexes & Filters I](https://www.youtube.com/watch?v=u7ii_Lvm9rM). Identify a lookup property shared with a BST and one assumption that changes when nodes occupy pages.

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] In [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), read pp. 312–325 (§§12.1–12.3) on ordered traversal, search, insertion, and deletion, then pp. 335–337 (§13.2) on rotations. Apply the rotation diagrams to your AVL examples; the AVL balance rule comes from the MIT lecture. [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Trace sorted and mixed insert orders on the same keys. Record height, search comparisons, and maximum recursive depth for each. Write a recurrence for the minimum nodes at a given AVL height to support your Week 4 complexity argument.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Implement both a plain BST and an AVL tree. Each needs search, insertion, deletion, and ordered iteration. State your duplicate-key policy.

- [ ] For deletion, exercise nodes with zero, one, and two children. In the AVL implementation, maintain subtree heights through repairs on the path back to the root.

- [ ] Build an invariant check independent of the stored heights. Check the ordering of keys, computed subtree heights, and balance factors after each mutation.

### Starter files and interfaces

- [ ] [Ordered trees](../../code/internal/algolab/avl/tree.go) — Implement the `OrderedTree` operations on `BST` and `AVL`. Add your nodes, rotation helpers, and height metadata. Use `Check` to validate ordering and stored structure independently.
- [ ] [Ordering and height checks](../../code/internal/algolab/avl/tree_test.go) — Complete the mutation and randomized tests. Instrument both trees for the sorted-insert comparison.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 4 evaluation record](../docs/benchmarks/week04.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Insert 10,000 sorted keys in each tree. Record final height and comparison counts for a consistent set of hits and misses. State the height convention.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Generate randomized insertions and deletions. Check ordered iteration and search against a reference, and run invariant checks after every mutation.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] For the Month 1 checkpoint, show randomized reference tests for the dynamic array, hash table, BST, and AVL tree. Record which tests you used for each.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

Prepare each answer using your implementation and results, then rehearse with your notes closed.

- [ ] Why does sorted insertion make the plain BST resemble a linked list? Use one comparison trace from each tree.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Derive the AVL search bound from its height invariant. Explain how that height also bounds the recursive search stack.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] For the checkpoint, perform one AVL rotation from memory, derive amortized array growth, and compare hash collision strategies.

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Submit both tree implementations, ordered iterators, invariant checkers, randomized reference tests, and the sorted-insert experiment.

- [ ] [BST and AVL ordering and height](../docs/algorithms/week04-bst-avl.md) — Derive the AVL search bound, trace a rotation, and explain how the two trees respond to sorted insertion.

- [ ] [Week 4 evaluation record](../docs/benchmarks/week04.md) — Record the two heights and comparison counts after 10,000 sorted inserts. Summarize mutation checks and the four-structure checkpoint evidence.

## Month 1 checkpoint · Data structures I

- [ ] Show independently tested dynamic array, hash table, BST, and AVL implementations. Perform one AVL rotation from memory, derive amortized array growth, explain hash collision strategies, and pass randomized checks against reference implementations.

**Demonstration and critical checks** — _Link to the results that satisfy this checkpoint and identify any outstanding check._

The [assessment rubric](../docs/milestones.md#what-to-score) requires at least 80/100 and passing results on every critical correctness test.

## Tutor record

[Week 4 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| BST order and deletion | Unassessed | | |
| AVL rotations and height repair | Unassessed | | |
| Independent invariant checking | Unassessed | | |
| Height and search cost | Unassessed | | |
| Reference and checkpoint evidence | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week04/assignment.md` and the linked work.”
