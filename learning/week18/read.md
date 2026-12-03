# Read · Compaction algorithms

> **Predict before the reading.** If 100,000 updates touch only 100 hot keys, which byte counts do you expect to differ most before and after compaction?

## Watch

Revisit the compaction segment. Sketch the same overlapping runs under the two strategies presented and mark which files participate in the next merge. [CMU 15-445, Fall 2025, lecture 5 · Database Storage II](https://www.youtube.com/watch?v=2_sTdS4h-bY)

## Read

- O’Neil et al., *The Log-Structured Merge-Tree* (1996), PDF pp. 16–17, §3.4 through the component-size and merge-I/O equations. Pick a small size ratio and explain what increases when data moves to a larger component. [Paper](https://dsf.berkeley.edu/cs286/papers/lsm-acta1996.pdf#page=16)
- Choose the “Compactions” and “Timing” sections of the LevelDB notes or “Compaction Picking” in the RocksDB wiki. Mark the selected input range, the overlapping files in the next level, and the resulting rewrite cost. [LevelDB](https://github.com/google/leveldb/blob/main/doc/impl.md#compactions) · [RocksDB](https://github.com/meta/rocksdb/wiki/Leveled-Compaction#compaction-picking)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 3, printed pp. 83–85, “Comparing B-Trees and LSM-Trees.” Extract one workload-dependent prediction about write amplification or read performance. [O’Reilly, chapter 3](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)

## Apply it to AtlasDB

Draw a merge with two values for a key and a newer tombstone. Add an older value outside the inputs. Say what evidence would justify dropping the tombstone, then list which logical and physical byte counts you need for the Week 18 evaluation.

[Week 18 checklist](README.md) · [Reading library](../docs/reading.md)
