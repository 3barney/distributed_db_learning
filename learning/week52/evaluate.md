# Evaluate · Final release and demonstration

> **Predict before checking.** Which effects do you expect to observe after one shard changes epoch when the history includes both overwrites and deletes?

1. Start six local nodes. Inspect placement and identify the leader for each of four shards. Record the epoch and the initial data set.
2. Exercise writes across all four shards and retain their acknowledged effects. Stop a leader, observe service return, and restart the failed node. Record how you established that it caught up.
3. Migrate a shard in maintenance mode, verify the transfer, and activate the new epoch. Read back the expected data across shards and reconcile it with the acknowledged operation history, including overwrites and deletes.
4. Run the complete correctness and fault-injection suites against this candidate. Record commands, release identifier, and observed results. Investigate any failed critical check before declaring v1.0 ready.

[Week 52 checklist and deliverables](README.md)
