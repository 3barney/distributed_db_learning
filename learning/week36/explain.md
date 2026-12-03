# Explain · Raft snapshots and log truncation

> **Defend from memory.** How would you use the snapshot boundary to decide which remaining log entry to apply first?

Use your own traces or measurements to complete [Snapshot boundary and installation](../docs/architecture/week36-raft-snapshots.md) and support the claims you make.

- Describe what state the snapshot covers and which log prefix the learner may remove.
- Trace the returning follower across the snapshot boundary and identify the first command it applies afterward.

## Defend without notes

1. Why does a snapshot need its last included index and term?
2. What observable error could follow from pairing one snapshot’s data with another snapshot’s metadata?
