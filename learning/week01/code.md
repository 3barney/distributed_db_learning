# Code

> **Trace before building.** In [2, 5, 9, 14, 20], searching for 7 just inspected 9. Which indices can your next search interval discard?

## Starter files

- [Search and sort](../../code/internal/algolab/algorithms.go) — Fill in `LinearSearch`, `BinarySearch`, `InsertionSort`, and `MergeSort`. Both searches return an index and a found flag. `InsertionSort` mutates its input, and `MergeSort` returns its result. Document which matching index your searches may return.
- [Tests and benchmarks](../../code/internal/algolab/algorithms_test.go) — Replace the skips with boundary cases and randomized references, a comparison-count experiment, and separate timed search and sort runs.

## Day 1 · Set up the repository and implement linear search

- Check that `go version` and `git --version` work. Set up Git at the project root if needed. The Go module is in `code/`.
- Decide how a caller will recognize a successful search or an absent target. Write one example of each as a test, then implement linear search.
- Set up a Go benchmark for linear search. Run `go test ./...` and `go test -bench . ./...` from `code/` to check that Go discovers your tests and benchmark.
- Keep all four algorithms together in `code/internal/algolab/` and use table-driven tests for the small examples.

## Day 3 · Implement binary search from memory

- Put away your notes. Specify the sorted-input requirement, the meaning of each boundary, and what the caller may expect when values repeat.
- Implement the search. Check an empty slice, a one-element slice, a match at each end, repeated values, and missing targets below, within, and above the input range.
- Trace one successful and one unsuccessful search using the boundaries in your implementation. Check that every iteration makes progress.

## Day 4 · Implement merge sort

- First implement insertion sort from memory. Trace the ordered prefix after each insertion on a small, unsorted slice. Use insertion sort and merge sort on the same sample.
- Decide whether the sort changes its input or returns a new slice. Write your tests to match that choice.
- Implement the base case, splitting, and merging. Exercise the merge with uneven halves, repeated values, and an input where one half is exhausted before the other.
- Identify the lines responsible for each term of the recurrence. Note the temporary storage your implementation uses for the merge and for recursive calls.

On Days 5 and 6, use the [evaluation guide](evaluate.md) to add randomized checks and compare benchmark measurements.
