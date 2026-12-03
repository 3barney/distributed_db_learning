# Explain · Hash tables from scratch

> **Defend from memory.** Which later lookup would expose the difference between a tombstone and a never-used slot?

Use your implementation and evaluation results to prepare answers. Then work through the questions aloud with your notes closed.

1. Why does probe cost change as the table fills? Use a measured hit and a measured miss to illustrate.
2. Trace a lookup after deletion to justify the tombstone rule. When is a formerly deleted slot safe to reuse?
3. When would the access pattern of a database index make a hash table unsuitable?

## Written submission

Document the probe rule, collision assumptions, tombstone invariant, resize behavior, and a workload poorly served by hashing. Complete [Probing, tombstones, and load factor](../docs/algorithms/week03-hash-tables.md).

[Week checklist](README.md)
