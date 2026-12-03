# Code · Heaps, priority queues, and external sorting

> **Trace before building.** One of three sorted iterators is empty and the other two first yield the same key. What state should the merge retain after emitting its first item?

## Starter files

- [Heap and streaming merge](../../code/internal/algolab/heap/heap.go) — Implement `MinHeap[T]`, `HeapSort`, and `Merge` over the generic `Iterator[T]` contract. Reuse this merge contract in Week 16.
- [External sort](../../code/internal/algolab/heap/external.go) — Fill in `ExternalSort` and return measured I/O and temporary-file counts in `SortStats`.
- [External-sort command](../../code/internal/algolab/heap/cmd/extsort/main.go) — Wire the file paths and memory budget into `ExternalSort`. From `code/`, build the executable with `go build -o extsort ./internal/algolab/heap/cmd/extsort`.
- [Sort checks and 100 MB experiment](../../code/internal/algolab/heap/heap_test.go) — Complete the heap and merge checks. Use the benchmark entry for the memory-limited external sort.

1. Implement a binary min-heap and heap sort. Check the heap invariant after a sequence of insertions and removals.
2. Build a K-way merge over sorted iterators, including empty iterators, early exhaustion, and ties. Retain the iterator for the Week 16 multi-table merge.
3. Build an external merge-sort program that generates bounded-memory sorted runs and merges them. Choose and document a memory budget below the file size.

## Ready to evaluate

Submit the min-heap, heap sort, K-way merge iterator, bounded-memory external sort program, and ordering and record-preservation checks.

[Evaluation guide](evaluate.md) · [Week checklist](README.md)
