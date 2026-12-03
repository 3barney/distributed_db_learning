# Week 2 assignment · Arrays, memory layouts, and amortized analysis

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Trace length, capacity, and element locations in a growing array and a singly linked list.
- **Day 2 · 2h** — Read about amortized analysis. Calculate copy counts by hand for several capacity doublings.
- **Day 3 · 2h** — Build the generic vector and specify the bounds for each indexed operation.
- **Day 4 · 2h** — Complete insertion, removal, and automatic growth. Build the singly linked list for the traversal comparison.
- **Day 5 · 2h** — Exercise growth boundaries and record copies over the five assigned append counts.
- **Day 6 · 2h** — Time sequential traversal of equal-sized vectors and lists. Relate the observations to memory layout.
- **Day 7 · 1h** — Write the amortized-cost derivation and defend it alongside your traversal results.

</details>

## Reading and preparation

### Watch

- [ ] Watch [MIT 6.006, Lecture 2 · Data Structures and Dynamic Arrays](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/resources/lecture-2-data-structures-and-dynamic-arrays/). Pause at a resize. Predict the next capacity and the number of elements copied on the following append.

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] In [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), read pp. 252–264 (§§10.1–10.2), 449–452 (§16.1), and 456–464 (§16.3 and the start of §16.4). Draw the same five elements in an array and a linked list, then account for doubling with both the aggregate and potential methods. [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read [OSTEP v1.10, “The Abstraction: Address Spaces”](https://pages.cs.wisc.edu/~remzi/OSTEP/vm-intro.pdf), chapter 13, chapter-PDF pp. 1–5. Label code, stack, and heap on a process diagram. Place the backing array and a chain of allocated nodes in the diagram; distinguish a virtual address from a claim about physical placement.

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Make a table of length, capacity, copies on this append, and cumulative copies through two resizes. Predict which representation will traverse faster and name a Week 2 measurement that can test your prediction.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Specify the behavior of `Vector[T]` for `Append`, `Insert`, `Remove`, and `Get`. Choose and document how out-of-range indices are handled.

- [ ] Implement automatic capacity growth. At each resize, count copies of existing elements separately from writes of newly appended elements. Check length, capacity, and order after operations at the beginning and end.

- [ ] Implement a singly linked list and give it an equivalent sequential traversal. Prepare equal data for the two traversal measurements.

### Starter files and interfaces

- [ ] [Vector and list](../../code/internal/algolab/vector/vector.go) — Complete `Vector[T]` and `List[T]`. `ResizeCopies` exposes growth costs, and `Each` gives both structures the same traversal workload.
- [ ] [Growth and traversal checks](../../code/internal/algolab/vector/vector_test.go) — Write the slice-model checks, capture copy counts at the assigned sizes, and benchmark equal-length traversals.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 2 evaluation record](../docs/benchmarks/week02.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Record copy counts across 1, 10, 100, 1,000, and 100,000 appends, starting with the same initial capacity each time. Compare to the sequence of capacities you derived.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Check empty operations, indexing the last valid position, and crossing a growth boundary. Exercise insertion and removal at both ends.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Time equal numbers of visited elements for the vector and list. Report sizes, repeat counts, elapsed time, and whether setup was timed.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

Prepare each answer using your implementation and results, then rehearse with your notes closed.

- [ ] How can one append take O(n) while appends have amortized O(1) cost? State exactly which sequence of operations you analyzed.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Derive the total copying cost for capacity doubling, including a sequence that ends immediately after a resize.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Use the address layouts to interpret the traversal result. Which part of that explanation follows from your measurements?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Submit your generic vector, singly linked list, boundary tests, copy counter, and sequential traversal benchmarks.

- [ ] [Dynamic array growth and memory layout](../docs/algorithms/week02-array-growth.md) — Include both layouts, a capacity trace, and a doubling-cost derivation. Show how a costly individual append fits the amortized bound.

- [ ] [Week 2 evaluation record](../docs/benchmarks/week02.md) — Record copy totals at all five append counts, vector/list traversal timings on equivalent inputs, and any disagreement with your predictions.

## Tutor record

[Week 2 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Vector indexing and bounds | Unassessed | | |
| Growth and copy accounting | Unassessed | | |
| Amortized cost | Unassessed | | |
| List traversal and layout | Unassessed | | |
| Matched traversal measurements | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week02/assignment.md` and the linked work.”
