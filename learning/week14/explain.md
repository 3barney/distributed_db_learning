# Explain · SSTable construction

> **Defend from memory.** Which field would you consult first if the last data block can be read but the footer points beyond the end of the table?

Use your implementation and evaluation results to prepare answers. Then work through the questions aloud with your notes closed.

1. Why are completed immutable files easier to reason about than in-place updates? Identify when that immutability begins in the writer’s lifecycle.
2. What is the cost of locating a key in your current SSTable without an index? Account for access to blocks as well as records.
3. Trace how the reader finds metadata, validates a block, and recognizes a record boundary.

## Written submission

Specify the versioned record, block, checksum, and footer layout. Include an annotated file and explain the cost of unindexed reads. Complete [Immutable SSTable format](../docs/architecture/week14-sstable-format.md).

[Week checklist](README.md)
