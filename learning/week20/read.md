# Read · Storage-engine integration and benchmarks

> **Predict before the reading.** For keys b, c, d, what result do you predict from Scan(c,c) under the stated half-open bounds?

## Watch

Watch the FAST ’20 presentation on measuring real RocksDB workloads. Record one difference between workloads that would be hidden by a single throughput number, then carry that distinction into your AtlasDB experiment. [Cao et al. · Characterizing, Modeling, and Benchmarking RocksDB Key-Value Workloads at Facebook](https://www.youtube.com/watch?v=MZTSjBERXVc)

## Read

- Review “Log files,” “Sorted tables,” “Compactions,” and “Recovery” in the LevelDB implementation notes. Make a two-column trace for LevelDB and AtlasDB covering a write, a missing-key read, and a restart. [LevelDB implementation notes](https://github.com/google/leveldb/blob/main/doc/impl.md#log-files)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 3, printed pp. 76–79 and 83–85. Revisit the LSM layout and the B-tree comparison. Predict which design better fits your expected workload and identify a measurement that could reverse your choice. [O’Reilly, chapter 3](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)

## Apply it to AtlasDB

Make a benchmark matrix covering sequential and random writes, present and missing point reads, range scans, restart time, memory, and bytes written per logical byte. For each row, specify the input and unit. Check that your written SSTable and manifest formats let a fresh reader locate a version and decode a record.

[Week 20 checklist](README.md) · [Reading library](../docs/reading.md)
