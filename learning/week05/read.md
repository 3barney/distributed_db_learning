# Read · Heaps, priority queues, and external sorting

> **Predict before the reading.** Before reading about multiway merges, how many initial runs would your chosen in-memory run budget predict for the 100 MB input?

## Watch

- Watch [MIT 6.006, Lecture 8 · Binary Heaps](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/resources/lecture-8-binary-heaps/). Trace bottom-up heap construction on seven keys. Count how many nodes could move one level and how many could move two.
- Watch the external-merge-sort portion of [CMU 15-445, Fall 2025, Lecture 11 · Sorting & Aggregation Algorithms](https://www.youtube.com/watch?v=LzyKTpeIgts). Pause after the initial runs are formed and sketch the input and output buffers for the next merge pass.

## Read

- In [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), read pp. 161–171 (§§6.1–6.4) and pp. 172–176 (start of §6.5). Adapt one max-heap example to a min-heap and identify exactly where a comparison changes. [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)
- Read PDF pp. 1–3 of the [CMU external sorting notes](https://15445.courses.cs.cmu.edu/fall2025/notes/11-sorting.pdf), concentrating on runs and merge passes. Trace a heap holding one candidate from each sorted input stream and tally the block transfers.

## Before you code

Write a pass-by-pass prediction for the assigned 100 MB file under your chosen memory budget. Record the run count, merge fan-in, and when sequential reads or writes occur. Bring this prediction to your benchmark.

[Week 5 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
