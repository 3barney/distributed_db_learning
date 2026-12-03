# Read · MVCC and snapshot reads

> **Predict before the reading.** If k changes twice after a snapshot opens, which of those later writes do you predict the snapshot will expose?

## Watch

Watch the version storage and garbage collection segments. Pause at a version chain and choose which versions remain reachable from two active snapshots. [CMU 15-445, Fall 2025, lecture 20 · Multi-Version Concurrency Control](https://www.youtube.com/watch?v=tUFha9-DuSk)

## Read

- Berenson et al., “A Critique of ANSI SQL Isolation Levels,” linked MSR-TR-95-51 PDF, pp. 8–10. Focus on snapshot visibility and the read-skew/write-skew histories. List a behavior a stable view rules out and a behavior a transaction using snapshot isolation may still permit. [Technical report](https://arxiv.org/pdf/cs/0701157#page=8)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 7, printed pp. 237–242, “Snapshot Isolation and Repeatable Read,” stopping at “Preventing Lost Updates.” Recreate a snapshot visibility decision from the version history in the text. [O’Reilly, chapter 7](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch07.html)

## Apply it to AtlasDB

Give one key an initial value, overwrite it, then delete it. Place a snapshot between each pair of writes and mark the visible value at each snapshot. Decide which versions compaction must retain while the oldest snapshot is active and after its release.

[Week 23 checklist](README.md) · [Reading library](../docs/reading.md)
