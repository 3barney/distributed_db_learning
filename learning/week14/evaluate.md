# Evaluate · SSTable construction

> **Predict before checking.** If one byte in the middle data block is altered after writing, what do you expect when that block is read?

1. Generate SSTables containing 100,000 keys. Verify the records are sorted and exact key/value reads agree with the inputs.
2. Read the last record of a block, the first of its neighbor, and missing keys near those boundaries. Record block sizes and selected keys.
3. Corrupt stored block bytes and confirm the reader detects the error. Capture one annotated file layout from a known test table.

## Evidence to retain

Report sortedness and exact reads for the 100,000-key tables, neighboring-block cases, and detection of deliberately damaged data. Use the [Week 14 evaluation record](../docs/benchmarks/week14.md).

[Week checklist](README.md)
