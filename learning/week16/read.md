# Read · Multi-table reads and merge iterators

> **Predict before the reading.** What do you predict a scan will emit when its three sorted inputs all begin with the same user key?

## Watch

Watch the external merge-sort segment on K-way merging. Pause with three ordered runs open and record the current head of each after every output item. [CMU 15-445, Fall 2025, lecture 11 · Sorting & Aggregations Algorithms](https://www.youtube.com/watch?v=LzyKTpeIgts)

## Read

- Read “Log files” and “Sorted tables” in LevelDB’s implementation notes. Mark which sources may overlap. Then read “Iteration” and “Snapshots” in its user guide and write down what a reader may observe while writes continue. [Implementation notes](https://github.com/google/leveldb/blob/main/doc/impl.md#sorted-tables) · [Iteration and snapshots](https://github.com/google/leveldb/blob/main/doc/index.md#iteration)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 3, printed pp. 76–78. Start from the sorted-run merge and identify what extra information AtlasDB needs when the same user key has multiple versions. [O’Reilly, chapter 3](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)

## Apply it to AtlasDB

Work a three-source example with versions of one key at sequence numbers 3, 7, and 9. Make 7 a tombstone. Trace GET and an ordered scan at visibility bounds 6, 8, and 9. Keep the heap’s head selection separate from the rule for emitting a user key. Link the example to your Week 5 merge notes.

[Week 16 checklist](README.md) · [Reading library](../docs/reading.md)
