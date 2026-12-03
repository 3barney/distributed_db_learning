# Evaluate · Log replication

> **Predict before checking.** B matches A through index 5 and rejects a probe at 7. Which sequence of visible log changes do you predict when delayed retries finally repair B?

- Construct followers with a missing prefix match or conflicting uncommitted entries and a shared committed prefix.
- Elect an eligible new leader, deliver AppendEntries to each follower, and record rejects, retries, and successes.
- After communication recovers, compare complete logs. At every step compare committed entries by index, term, and command with the original committed prefix.

Use the [Week 31 evidence sheet](../docs/benchmarks/week31.md) to record the cases, observations, and conclusions.
