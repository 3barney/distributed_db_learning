# Evaluate · Raft snapshots and log truncation

> **Predict before checking.** Once a follower installs a snapshot ending at 15, what applied-index sequence do you predict when entries 16 and 17 arrive?

1. In a three-replica run, isolate one follower. Commit through the majority and compact beyond the isolated follower’s last entry. Record its last index, the snapshot boundary, and the first retained log entry.
2. Heal the network, observe snapshot installation, then commit another mutation. Compare both the recovered follower’s applied values and its subsequent log progress with the leader’s.

Record the conditions, observations, and outcome in your [Week 36 evaluation record](../docs/benchmarks/week36.md).
