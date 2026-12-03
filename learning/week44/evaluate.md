# Evaluate · Distributed integration testing

> **Predict before checking.** After restoring a failed replica, which post-recovery observation would refute your predicted acknowledged state?

1. Send operations to all four shards. Fail a replica on an affected group, retain a majority, restore the node, and verify acknowledged writes after recovery. Check the authoritative shard for each write and look for accidental application in another group.
2. Run a maintenance-mode migration under the same topology. Compare source and target data, verify cutover to the new placement, and reconcile post-migration state with the acknowledged history.

Record the conditions, observations, and outcome in your [Week 44 evaluation record](../docs/benchmarks/week44.md).
