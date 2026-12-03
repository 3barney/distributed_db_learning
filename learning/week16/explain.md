# Explain · Multi-table reads and merge iterators

> **Defend from memory.** The only records for a key are a deletion at sequence 12 and a value at sequence 8 in another table. What must a current scan show for that key?

Use your implementation and evaluation results to prepare answers. Then work through the questions aloud with your notes closed.

1. Why is timestamp or sequence-number ordering essential across tables? Give a trace in which physical iteration order alone would choose the wrong value.
2. When must an old version or a tombstone remain on disk even though the current read hides it?
3. How does the Week 5 merge change when streams may contain different versions of the same logical key?

## Written submission

Specify key and version order, tombstone handling, and the agreement between point reads and scans. Include an overlapping-table trace. Complete [Versioned reads and merged iteration](../docs/architecture/week16-merge-iterators.md).

[Week checklist](README.md)
