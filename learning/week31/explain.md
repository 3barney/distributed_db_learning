# Explain · Log replication

> **Defend from memory.** At which log position does a follower first have enough information to reject a conflicting append?

- If two logs contain an entry with the same index and term, what earlier entries must match? Use a trace to defend the property.
- What does a successful follower append establish about replication, and what evidence is still needed before reporting commitment?

Complete the [written explanation](../docs/algorithms/week31-raft-log-replication.md) using one of your own traces or measurements. Rehearse the argument without notes.
