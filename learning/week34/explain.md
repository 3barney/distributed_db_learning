# Explain · Linearizable reads

> **Defend from memory.** Why might a locally readable value on a former leader be unsafe to return after a partition?

- How can a former leader return stale data even when its local storage works correctly?
- Where can a successful log-ordered read be placed in the operation history? Which guarantees would be missing from a direct local LSM read?

Complete the [written explanation](../docs/architecture/week34-raft-linearizable-reads.md) using one of your own traces or measurements. Rehearse the argument without notes.
