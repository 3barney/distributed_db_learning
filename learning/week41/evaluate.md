# Evaluate · Multiple Raft groups

> **Predict before checking.** Which shards do you predict will still accept a write immediately after your chosen process stops?

1. Demonstrate different leaders for different shards. Send known writes to each group and record progress separately so one group’s successful write cannot mask another group’s failure.
2. Shut down one node. Compare the actual affected groups against the placement table, distinguish lost followers from lost leaders, and verify writes once each affected group has a leader and quorum.

Record the conditions, observations, and outcome in your [Week 41 evaluation record](../docs/benchmarks/week41.md).
