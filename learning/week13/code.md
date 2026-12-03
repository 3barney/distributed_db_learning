# Code · LSM-tree theory and memtables

> **Trace before building.** After PUT(x,1), DELETE(x), what should an internal iterator hand to the flush writer?

1. Replace the append-only database’s hash index with the Week 6 ordered skip list. Specify how the memtable represents a value and a deletion tombstone.
2. Build point lookups and ordered iteration, with overwrites and tombstones. Decide what an internal iteration must retain for the later flush.
3. Exercise repeated updates to the same key. Make the visible result and the internal tombstone representation distinguishable in your checks.

## Ready to evaluate

Submit the skip-list-backed memtable integrated with the database, point and iteration checks, and comparative prototype benchmarks.

[Evaluation guide](evaluate.md) · [Week checklist](README.md)

## Starter files

- Implement `Table.Apply`, `Lookup`, and `Entries` on top of the Week 6 ordered list. Use `storage.Entry` to distinguish a stored tombstone from a key absent from this source. [Memtable](../../code/internal/storage/memtable/memtable.go) · [Skip list](../../code/internal/algolab/skiplist/list.go) · [Entry and Source contracts](../../code/internal/storage/storage.go)
- Connect this table to the Week 12 append-only database. Fill in `TestMemtableOrdering` and `BenchmarkMemtableAndTrees` for the ordering checks and the two prototype comparisons. [Week 12 database](../week12/code.md) · [Memtable test and benchmark](../../code/internal/storage/memtable/memtable_test.go)
