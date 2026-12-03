# Explain · MVCC and snapshot reads

> **Defend from memory.** Which stored version must compaction retain for your oldest active snapshot?

- Why can an overwritten value still be live for a snapshot? Use a tombstone in your example.
- How do snapshot isolation and serializability differ? Which behavior did your snapshot-handle tests actually establish?

Complete the [written explanation](../docs/architecture/week23-mvcc-snapshots.md) using one of your own traces or measurements. Rehearse the argument without notes.
