# Explain · LSM-tree theory and memtables

> **Defend from memory.** Which part of your memtable benchmark tells you about ordered iteration, and where does its evidence end?

Use your implementation and evaluation results to prepare answers. Then work through the questions aloud with your notes closed.

1. Why can ordered in-memory buffering improve the path of writes into an LSM tree? What does the system pay in read amplification and compaction work?
2. How does the skip list change the operations available to the database compared with the v0.1 hash index?
3. Which cost did your prototype comparison measure, and which disk-level LSM costs remain to be observed?

## Written submission

Draw the write path, specify tombstone and overwrite semantics, and explain the model linking write efficiency to read and compaction costs. Complete [LSM write path and ordered memtables](../docs/architecture/week13-lsm-memtable.md).

[Week checklist](README.md)
