# Evaluate · Backup, restore, and data integrity

> **Predict before checking.** After a controlled change to a backup file, which outcome do you predict for verification and publication?

1. Back up a cluster, restore it, and compare the logical keys and values of every shard with their captured reference state. Record the metadata used for the comparison.
2. Alter backup data and exercise the integrity checker and restore path. Record the detected error and the state of the restore. Document what different capture times allow a cross-shard reader to observe.

Record the conditions, observations, and outcome in your [Week 47 evaluation record](../docs/benchmarks/week47.md).
