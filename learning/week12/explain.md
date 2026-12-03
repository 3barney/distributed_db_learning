# Explain · Your first persistent database

> **Defend from memory.** What would recovery have to reconstruct if the append-only data file survived and the in-memory index disappeared?

Use your implementation and evaluation results to prepare answers. Then work through the questions aloud with your notes closed.

1. How can the database be durable when the index lives in memory? Trace the recovery of an overwritten and then deleted key.
2. Why is startup O(n) in log size? What happens to disk usage under repeated overwrites?
3. Compare the append-only design and B+ tree storage using the write path, lookup, restart behavior, and space costs you observed.

## Written submission

Write the short design document comparing append-only logging with B+ tree storage. Document single-writer behavior, the offset index, and restart semantics. Complete [AtlasDB v0.1 storage and recovery design](../docs/architecture/week12-persistent-kv.md).

[Week checklist](README.md)
