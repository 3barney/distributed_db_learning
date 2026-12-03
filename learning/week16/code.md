# Code · Multi-table reads and merge iterators

> **Trace before building.** What cursor movement should occur when two sources both start at k and the newer entry is a tombstone?

1. Build a merged iterator across the mutable memtable and multiple immutable SSTables using the K-way merge heap from Week 5. Specify key and version order.
2. When several sources contain one key, resolve their versions, including deletion tombstones. Ensure GET and ordered scans agree on the latest visible version.
3. Advance all relevant sources past a consumed key. Exercise exhaustion, disjoint and overlapping ranges, and deletes followed by reinsertion.

## Ready to evaluate

Submit the multi-source read path, merged iterator using the Week 5 heap, and reference-based GET and ordered-scan checks.

[Evaluation guide](evaluate.md) · [Week checklist](README.md)

## Starter files

- Implement `LookupVisible` and `MergeVisible`. Each internal source produces entries with a sequence and tombstone. Adapt its iterator to the Week 5 heap merge, then expose only the user-visible result through `storage.Iterator`. [Engine read path](../../code/internal/storage/engine/read.go) · [Record and iterator contracts](../../code/internal/storage/storage.go) · [Week 5 heap merge](../../code/internal/algolab/heap/heap.go)
- Use `TestMergedReads` to check GET and SCAN against the same independent history. [Engine tests](../../code/internal/storage/engine/engine_test.go)
