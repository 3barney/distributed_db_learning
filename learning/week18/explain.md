# Explain · Compaction algorithms

> **Defend from memory.** Which older version made your tombstone-retention decision necessary in the run you measured?

- When would extra compaction work reduce read amplification? Where would that work show up in write throughput?
- Compare leveled and size-tiered compaction for the same update stream. Under what condition could removing a tombstone expose deleted data?

Complete the [written explanation](../docs/algorithms/week18-leveled-compaction.md) using one of your own traces or measurements. Rehearse the argument without notes.
