# Read · Go, computational thinking, and correctness

> **Predict before the reading.** Before watching the sorting lecture, how would you draw merge sort’s successive splits for seven elements?

## Watch

- **Day 2.** Watch [MIT 6.006, Lecture 1 · Algorithms and Computation](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/resources/lecture-1-algorithms-and-computation/). Pause at the model of computation. For binary search, define the input size and one operation you could count independently of wall-clock time.
- **Day 4.** Watch the insertion-sort and merge-sort portions of [MIT 6.006, Lecture 3 · Sets and Sorting](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/resources/lecture-3-sets-and-sorting/). Draw the split and merge levels for eight elements, then repeat for an odd input length.

## Read

- **Days 1–2.** In *A Tour of Go*, do Basics slides 1–8, More Types slides 1–12, and Methods slides 9 and 19. Trace a pointer to a struct and sketch a slice's backing array. Write down how a package, an interface, and an error will appear in your tests. [Packages and functions](https://go.dev/tour/basics/1) · [Pointers, structs, and slices](https://go.dev/tour/moretypes/1) · [Interfaces](https://go.dev/tour/methods/9) · [Errors](https://go.dev/tour/methods/19)
- Read the example in [Add a test](https://go.dev/doc/tutorial/add-a-test) and the [benchmarks](https://pkg.go.dev/testing#hdr-Benchmarks) and [fuzzing](https://pkg.go.dev/testing#hdr-Fuzzing) sections of Go’s testing package. List how Go recognizes each kind of test. Sketch a table row for an absent target. From the repository root, use `git status` to identify which files your setup changed.
- **Days 2 and 4.** In [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), read pp. 17–24 on insertion sort and loop invariants, pp. 34–41 on divide-and-conquer sorting, and pp. 49–55 on growth rates. Write a condition that could hold before each search iteration. Mark the work at one level of merge sort. [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)

## Before you code

Trace linear and binary search on `[2, 5, 9, 14, 20]` for targets `14` and `7`. List inspected indices and the remaining candidate interval. Explain what doubling the input changes, then find a counterexample with unsorted input. Use your trace and recursion diagram in the [Week 1 reports](README.md#deliverables).

[Week 1 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
