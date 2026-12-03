# Week 1 assignment · Go, computational thinking, and correctness

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Set up Go, Git, tests, benchmarks, and the repository. Implement linear search.
- **Day 2 · 2h** — Study asymptotic complexity and loop invariants. Analyze linear and binary search.
- **Day 3 · 2h** — Implement binary search from memory. Test boundaries, duplicates, and absent values.
- **Day 4 · 2h** — Study divide-and-conquer recurrences. Implement merge sort and derive O(n log n).
- **Day 5 · 2h** — Write randomized tests and compare algorithms against standard-library reference results.
- **Day 6 · 2h** — Run benchmarks at several input sizes, record results, and investigate unexpected behavior.
- **Day 7 · 1h** — Write a short report and explain binary search correctness and merge-sort complexity without notes.

</details>

## Reading and preparation

### Watch

- [ ] **Day 2.** Watch [MIT 6.006, Lecture 1 · Algorithms and Computation](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/resources/lecture-1-algorithms-and-computation/). Pause at the model of computation. For binary search, define the input size and one operation you could count independently of wall-clock time.

  **My notes or work** — _Write here or link to the requested work._

- [ ] **Day 4.** Watch the insertion-sort and merge-sort portions of [MIT 6.006, Lecture 3 · Sets and Sorting](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/resources/lecture-3-sets-and-sorting/). Draw the split and merge levels for eight elements, then repeat for an odd input length.

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] **Days 1–2.** In *A Tour of Go*, do Basics slides 1–8, More Types slides 1–12, and Methods slides 9 and 19. Trace a pointer to a struct and sketch a slice's backing array. Write down how a package, an interface, and an error will appear in your tests. [Packages and functions](https://go.dev/tour/basics/1) · [Pointers, structs, and slices](https://go.dev/tour/moretypes/1) · [Interfaces](https://go.dev/tour/methods/9) · [Errors](https://go.dev/tour/methods/19)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read the example in [Add a test](https://go.dev/doc/tutorial/add-a-test) and the [benchmarks](https://pkg.go.dev/testing#hdr-Benchmarks) and [fuzzing](https://pkg.go.dev/testing#hdr-Fuzzing) sections of Go’s testing package. List how Go recognizes each kind of test. Sketch a table row for an absent target. From the repository root, use `git status` to identify which files your setup changed.

  **My notes or work** — _Write here or link to the requested work._

- [ ] **Days 2 and 4.** In [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), read pp. 17–24 on insertion sort and loop invariants, pp. 34–41 on divide-and-conquer sorting, and pp. 49–55 on growth rates. Write a condition that could hold before each search iteration. Mark the work at one level of merge sort. [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Trace linear and binary search on `[2, 5, 9, 14, 20]` for targets `14` and `7`. List inspected indices and the remaining candidate interval. Explain what doubling the input changes, then find a counterexample with unsorted input. Use your trace and recursion diagram in the [Week 1 reports](README.md#deliverables).

  **My notes or work** — _Write here or link to the requested work._

## Implementation

### Day 1 · Set up the repository and implement linear search

- [ ] Check that `go version` and `git --version` work. Set up Git at the project root if needed. The Go module is in `code/`.

- [ ] Decide how a caller will recognize a successful search or an absent target. Write one example of each as a test, then implement linear search.

- [ ] Set up a Go benchmark for linear search. Run `go test ./...` and `go test -bench . ./...` from `code/` to check that Go discovers your tests and benchmark.

- [ ] Keep all four algorithms together in `code/internal/algolab/` and use table-driven tests for the small examples.

### Day 3 · Implement binary search from memory

- [ ] Put away your notes. Specify the sorted-input requirement, the meaning of each boundary, and what the caller may expect when values repeat.

- [ ] Implement the search. Check an empty slice, a one-element slice, a match at each end, repeated values, and missing targets below, within, and above the input range.

- [ ] Trace one successful and one unsuccessful search using the boundaries in your implementation. Check that every iteration makes progress.

### Day 4 · Implement merge sort

- [ ] First implement insertion sort from memory. Trace the ordered prefix after each insertion on a small, unsorted slice. Use insertion sort and merge sort on the same sample.

- [ ] Decide whether the sort changes its input or returns a new slice. Write your tests to match that choice.

- [ ] Implement the base case, splitting, and merging. Exercise the merge with uneven halves, repeated values, and an input where one half is exhausted before the other.

- [ ] Identify the lines responsible for each term of the recurrence. Note the temporary storage your implementation uses for the merge and for recursive calls.

### Starter files and interfaces

- [ ] [Search and sort](../../code/internal/algolab/algorithms.go) — Fill in `LinearSearch`, `BinarySearch`, `InsertionSort`, and `MergeSort`. Both searches return an index and a found flag. `InsertionSort` mutates its input, and `MergeSort` returns its result. Document which matching index your searches may return.
- [ ] [Tests and benchmarks](../../code/internal/algolab/algorithms_test.go) — Replace the skips with boundary cases and randomized references, a comparison-count experiment, and separate timed search and sort runs.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 1 evaluation record](../docs/benchmarks/week01.md). For each check below, give your observation or point to the row, trace, or run that shows it.

### Day 5 · Compare results

- [ ] For each search, check that a reported index is in bounds and holds the target. For a standard-library reference on Go 1.18, run `sort.SearchInts` on a sorted copy of the input and check whether its insertion point contains the target. On duplicate values, test the index guarantee you chose. Give binary search sorted data.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] For merge sort, keep a copy of each original input, sort that copy with the standard library, and compare the entire expected sequence with your result. Include an empty input, odd and even lengths, reverse order, and repeated values.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Repeat the comparisons on randomized inputs. For a failure, record the input, the target if relevant, the expected result, and the actual result so you can repeat the case.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Include negative numbers in the search cases. Compare both insertion sort and merge sort with the standard-library sort on copies of the same inputs. Use a failing randomized input as a reproducible test case if you find one.

  **Result or evidence** — _Write here or link to the relevant result._

### Day 6 · Benchmark growth

- [ ] Choose several increasing sizes. For each search, describe where the target occurs or whether it is absent. For merge sort, record the starting order. Keep these conditions consistent across sizes, and give every sort iteration fresh equivalent input. State whether input preparation is included in the timed work.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Across those sizes, generate 100,000 sorted test inputs. On each input, use the same target for linear and binary search. Count inspected elements separately from the timed runs, then plot comparison count against input size for both searches. Label the axes and record how the target positions were selected.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] In the [benchmark report](../docs/benchmarks/week01.md), record the command, Go version, machine, input sizes and conditions, and ns/op for each algorithm.

- [ ] Compare neighboring sizes for the same algorithm and input condition. If the trend surprises you, inspect the timed work, repeat the measurement, and describe what the repeat showed. Distinguish observations from explanations that still need evidence.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

### Day 7 · Write the short report

### `learning/docs/algorithms/binary-search.md`

- [ ] Describe what your search returns for a match, a duplicate, and an absent value. State the invariant using the same bounds as your code. Show how the initial bounds establish it, how each update preserves it, and what the exit condition proves. Identify a quantity that decreases on every continuing iteration. Explain the time and space costs, and connect your edge-case tests to the argument.

  **My answer or report section** — _Write here or link to your explanation._

### `learning/docs/algorithms/merge-sort.md`

- [ ] Identify the base case, the two recursive subproblems, and the work of combining their results. Derive `T(n) = 2T(n/2) + O(n)` for an even split. Show how the work per level and the number of levels give the overall time bound. Describe the maximum temporary storage in use at once, including the recursion stack.

  **My answer or report section** — _Write here or link to your explanation._

### `learning/docs/benchmarks/week01.md`

- [ ] Use your recorded measurements to describe how run time changed as the input grew. Cite the sizes and measurements behind each comparison. Explain any unexpected pattern you investigated and record any question the measurements leave open.

  **My answer or report section** — _Write here or link to your explanation._

### Oral check

- [ ] Close your notes. Trace an unsuccessful binary search and justify why the target cannot remain when the search ends. Then derive merge sort's time bound aloud, starting with what happens to one input of size `n`. Reopen the reports and revise any step you could not justify.

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] [learning/docs/algorithms/binary-search.md](../docs/algorithms/binary-search.md) — Describe the algorithm and its loop invariant. Justify termination, analyze complexity, and explain how your implementation handles edge cases.

- [ ] [learning/docs/algorithms/merge-sort.md](../docs/algorithms/merge-sort.md) — Derive `T(n) = 2T(n/2) + O(n)`. Explain how it gives `O(n log n)` and document the space your implementation uses.

- [ ] [learning/docs/benchmarks/week01.md](../docs/benchmarks/week01.md) — Record the input sizes, benchmark methodology, and measured results. Compare the observed growth with your analysis and explain any deviations you can account for.

- [ ] Submit the [algorithm package](../../code/internal/algolab/algorithms.go) with all four algorithms, table-driven and randomized tests, benchmarks, and the search-comparison plot.

## Tutor record

[Week 1 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Go tests and benchmarks | Unassessed | | |
| Linear search | Unassessed | | |
| Binary-search correctness | Unassessed | | |
| Insertion sort, merge sort and their costs | Unassessed | | |
| Randomized reference tests | Unassessed | | |
| Benchmark interpretation | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week01/assignment.md` and the linked work.”
