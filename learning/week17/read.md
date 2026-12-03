# Read · Flushes and metadata manifests

> **Predict before the reading.** What do you predict recovery can infer from a fully written SSTable that the published manifest never mentions?

## Watch

Watch the write-ahead logging and checkpoint segments. Draw the points where memory state, synchronized data, and recovery metadata can disagree after a crash. [CMU 15-445, Fall 2025, lecture 21 · Database Logging](https://www.youtube.com/watch?v=CedEy54pe3g)

## Read

- O’Neil et al., *The Log-Structured Merge-Tree* (1996), PDF pp. 5–7, especially §2.1 and its rolling-merge example. Follow one entry from the memory component to a disk block. [Paper](https://dsf.berkeley.edu/cs286/papers/lsm-acta1996.pdf#page=5)
- Read “Manifest,” “Current,” “Level 0,” and “Recovery” in the LevelDB implementation notes. Record the filename or metadata record that recovery consults at each step. [LevelDB implementation notes](https://github.com/google/leveldb/blob/main/doc/impl.md#manifest)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 3, printed pp. 77–79. Locate the discussion of flushing memtables and rebuilding the in-memory table after a crash. Mark which artifact preserves each outstanding write. [O’Reilly, chapter 3](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)

## Apply it to AtlasDB

Draw a flush timeline with columns for a running reader and a restarting process. Stop the timeline before SSTable completion, after file sync, during manifest publication, and before old-log cleanup. For each stop, identify the recoverable representation of an acknowledged write.

[Week 17 checklist](README.md) · [Reading library](../docs/reading.md)
