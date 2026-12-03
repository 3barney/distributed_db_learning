# Evaluate · Partitioning and consistent hashing

> **Predict before checking.** In the million-key run, you keep logical shards fixed and reassign only shard 1. What moved-key fraction do you predict from its measured key count?

1. Plot per-owner key counts for each strategy using one million keys. Label the histogram with the node count, virtual-node settings where relevant, and the key generator.
2. Add or remove a node and count reassigned keys divided by all keys. State whether each measured change is to the logical shard or its physical owner. Repeating a mapping with identical inputs must give identical assignments.

Record the conditions, observations, and outcome in your [Week 39 evaluation record](../docs/benchmarks/week39.md).
