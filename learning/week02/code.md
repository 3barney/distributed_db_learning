# Code · Arrays, memory layouts, and amortized analysis

> **Trace before building.** A full vector [A, B] receives X at index zero. What sequence must a caller see afterward?

## Starter files

- [Vector and list](../../code/internal/algolab/vector/vector.go) — Complete `Vector[T]` and `List[T]`. `ResizeCopies` exposes growth costs, and `Each` gives both structures the same traversal workload.
- [Growth and traversal checks](../../code/internal/algolab/vector/vector_test.go) — Write the slice-model checks, capture copy counts at the assigned sizes, and benchmark equal-length traversals.

1. Specify the behavior of `Vector[T]` for `Append`, `Insert`, `Remove`, and `Get`. Choose and document how out-of-range indices are handled.
2. Implement automatic capacity growth. At each resize, count copies of existing elements separately from writes of newly appended elements. Check length, capacity, and order after operations at the beginning and end.
3. Implement a singly linked list and give it an equivalent sequential traversal. Prepare equal data for the two traversal measurements.

## Ready to evaluate

Submit your generic vector, singly linked list, boundary tests, copy counter, and sequential traversal benchmarks.

[Evaluation guide](evaluate.md) · [Week checklist](README.md)
