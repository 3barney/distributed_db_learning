# Explain · Integrate Raft with your LSM engine

> **Defend from memory.** How would a restarting replica tell whether an acknowledged mutation had already reached the local engine?

Use your own traces or measurements to complete [Raft and LSM recovery decision](../docs/decisions/week38-replicated-recovery.md) and support the claims you make.

- Draw the commit, local batch, and reply boundaries and list the data that becomes durable at each one.
- Explain each crash window with a concrete request and record the evidence supporting the choice to keep both logs.

## Defend without notes

1. What different recovery question does each log answer?
2. How do the last-applied index and deduplication result prevent a missed or repeated effect after a crash?
