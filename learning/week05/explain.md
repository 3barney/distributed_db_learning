# Explain · Heaps, priority queues, and external sorting

> **Defend from memory.** Which part of your external-sort cost would change if the same bytes required one additional merge pass?

Use your implementation and evaluation results to prepare answers. Then work through the questions aloud with your notes closed.

1. Derive O(n) bottom-up heap construction using the number of nodes at each height.
2. Why does merging n records from k sorted streams take O(n log k) comparisons? Define n and k for your experiment.
3. Why is sequential I/O valuable? Explain a tradeoff in your run size or fan-in using the measured I/O.

## Written submission

Show the heap construction and K-way merge derivations, the run layout, and the relationship between the memory budget and block I/O. Complete [Heap construction and external merging](../docs/algorithms/week05-heaps-external-sort.md).

[Week checklist](README.md)
