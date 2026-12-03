# Week 7 assignment · B-trees and B+ trees

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Comer and CLRS. Compare disk-oriented tree nodes, BST nodes, and B+ tree leaves.
- **Day 2 · 2h** — Choose a logical page capacity and trace a leaf split followed by an internal split.
- **Day 3 · 2h** — Build fixed-size logical pages, point lookup, and insertion for an in-memory B+ tree.
- **Day 4 · 2h** — Complete parent split propagation and ordered scans through linked leaves.
- **Day 5 · 2h** — Check leaf order, separator routing, occupancy, and height after every insertion.
- **Day 6 · 2h** — Exercise ascending, descending, and random insertion orders and record representative split traces.
- **Day 7 · 1h** — Derive the page-visit bound using fanout and explain the path taken by a range scan.

</details>

## Reading and preparation

### Watch

- [ ] Watch [CMU 15-445, Fall 2025, Lecture 8 · Indexes & Filters I](https://www.youtube.com/watch?v=u7ii_Lvm9rM). Use the B+ tree insertion example. Pause before a full leaf splits, draw the split and parent separator, then trace a range scan across leaves.

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] In [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), read pp. 497–512 (chapter 18 introduction and §§18.1–18.2). Draw a node, identify its child pointers, and count page visits for a lookup and a split. [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read Douglas Comer (1979), journal pp. 123–127 on the basic B-tree and pp. 129–130 on B+ trees, especially Figures 13–14. Mark the key copies used for routing and the keys retained at the leaf level. [The Ubiquitous B-Tree](https://doi.org/10.1145/356770.356776)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Use the same set of keys to show a leaf split that reaches a full parent. Label the new separators, the sequence of linked leaves, and the number of levels. Predict how doubling fanout would change the height bound.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Build a simplified in-memory B+ tree using fixed-size logical pages. Support point lookup and insertion. Specify separator routing, including equality.

- [ ] Implement leaf and internal splits, parent propagation, and root growth. Maintain linked leaves for ordered scans. The required scope ends at lookup, insertion, splits, and scans.

- [ ] Build a checker for key order, separator ranges, occupancy, and equal leaf depth. Treat the root according to its own occupancy rule.

### Starter files and interfaces

- [ ] [In-memory B+ tree](../../code/internal/algolab/bptree/tree.go) — Implement `New`, `Put`, `Get`, and the linked-leaf `Scan`. Add your page representation and split helpers. Use `Height` and `Check` to observe the structure.
- [ ] [Split and scan tests](../../code/internal/algolab/bptree/tree_test.go) — Exercise ascending, descending, and random inserts, force both split types, and validate scans across leaves.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 7 evaluation record](../docs/benchmarks/week07.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Insert ascending, descending, and random keys. After every insertion, check sorted leaf order, separator correctness, occupancy, and height.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Choose a small page capacity to force both leaf and internal splits. Check all keys against an ordered reference after the root grows.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Follow the leaf chain and verify that a scan across split boundaries returns exactly the expected ordered keys. Record heights and representative splits.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

Prepare each answer using your implementation and results, then rehearse with your notes closed.

- [ ] Why does a tree with fanout B need roughly O(log_B n) page visits? State the assumptions about occupancy and page access.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Trace an insertion that propagates a split to a parent. Why will an equality lookup still reach the intended leaf?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Explain how the cost of a point lookup differs from continuing a scan into adjacent leaves.

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Submit the in-memory B+ tree, linked-leaf scan, split implementation, and per-insert invariant checks.

- [ ] [B+ tree splits and page visits](../docs/algorithms/week07-bplus-tree.md) — Include a split trace, separator convention, occupancy rules, fanout derivation, and point-versus-range access explanation.

- [ ] [Week 7 evaluation record](../docs/benchmarks/week07.md) — Record checks for all three insertion orders, tree heights, and evidence of both leaf and internal splits.

## Tutor record

[Week 7 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Page search and separators | Unassessed | | |
| Leaf splitting and links | Unassessed | | |
| Internal splits and root growth | Unassessed | | |
| Mutation invariants | Unassessed | | |
| Fanout and page visits | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week07/assignment.md` and the linked work.”
