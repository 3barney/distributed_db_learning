# Read · LSM-tree theory and memtables

> **Predict before the reading.** Before reading about memtables, what work would you expect to change if a hash index had to produce all keys in order?

## Watch

- Watch the log-structured merge-tree portion of [CMU 15-445, Fall 2024, Lecture 4 · Database Storage: Log-Structured Merge Trees & Tuples](https://www.youtube.com/watch?v=IHtVWGhG0Xg). Draw the in-memory and on-disk components. Trace a lookup after the same key has been updated in both.

## Read

- Read O’Neil et al., *The Log-Structured Merge-Tree*, authors’ PDF pp. 1–8 on the rolling merge and pp. 12–14, §3.2, on I/O costs. Diagram the two-component design. Explain how the number of changes merged per page alters the write cost and when that advantage shrinks. [Author’s paper](https://www.cs.umb.edu/~poneil/lsmtree.pdf)
- Read Martin Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 3, print pp. 76–78, “SSTables and LSM-Trees.” Trace the transition from an in-memory ordered structure to a sorted file. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)
- Read the “Log files” and “Sorted tables” sections of the [LevelDB implementation notes](https://github.com/google/leveldb/blob/main/doc/impl.md). Label where the WAL, memtable, and a deletion marker appear in your write and lookup traces.

## Before you code

Trace an overwrite and a tombstone through the ordered memtable. Contrast the range iteration it enables with your Week 12 hash index. Predict one write benefit and one read or merge cost to investigate with the Week 13 comparison.

[Week 13 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
