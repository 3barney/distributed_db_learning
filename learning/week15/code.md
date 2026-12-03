# Code · Sparse indexes and Bloom filters

> **Trace before building.** If your index records each block’s last key, which block should receive a lookup equal to the first block’s last key?

1. Add a sparse block index per SSTable. Update the writer, reader, and metadata locations to agree on the index format and boundary convention.
2. Store the Bloom filter with each table, using the Week 9 membership semantics. Route lookups through the filter and index and confirm any potential match against actual key bytes.
3. Instrument data-block reads and provide a way to compare otherwise equivalent lookups with filtering on and off.

## Ready to evaluate

Submit the per-table sparse index and Bloom filter, lookup path, format updates, boundary checks, and block-read measurements.

[Evaluation guide](evaluate.md) · [Week checklist](README.md)

## Starter files

- Implement `SparseIndex.Candidate` and `Reader.Stats`. Connect the block index and Week 9 Bloom serialization to the table writer and reader. `Options.BitsPerKey` controls filter construction and the `useBloom` argument to `Open` controls use at lookup time. [Sparse index](../../code/internal/storage/sstable/index.go) · [Table I/O](../../code/internal/storage/sstable/table.go) · [Bloom filter](../../code/internal/algolab/bloom/filter.go)
- Fill in `TestIndexBoundaries` and `BenchmarkIndexedLookup` to compare exact results and data-block reads. [SSTable checks and benchmarks](../../code/internal/storage/sstable/table_test.go)
