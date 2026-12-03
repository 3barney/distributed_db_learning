# Code · Raft fault-injection campaign

> **Trace before building.** A replica discards entries through 20 after a snapshot. Which observations would your monitor keep so it can still compare another replica’s later application at 18?

1. Extend the deterministic simulator from Week 28 with elections, message delivery, partitions, restarts, and snapshot events. Save the seed and event sequence with a failed check.
2. Check for multiple leaders within a term, inconsistent prefixes when index and term match, loss or replacement of a committed prefix, and disagreement over commands applied at the same index. Track logical prefixes across snapshot truncation.

## Expected result

A seeded Raft simulation campaign with election, replication, partition, restart, and snapshot events and four explicit safety checks. Exercise it with the cases in the [evaluation guide](evaluate.md).

## Starter files

- [Campaign and safety properties](../../code/testkit/simulator/raft_campaign.go) — Implement `RunRaftCampaign` and the four `Check…` functions. Retain observations across log truncation and restart.
- [Scheduler and replay](../../code/testkit/simulator/network.go) — Use `Network` to schedule elections, appends, snapshots, process restarts, partitions, and healing. Save the run and initial conditions for any violation.
- [Seed campaign entry point](../../code/testkit/simulator/network_test.go) — Complete `TestRaftSafetyAcrossSeeds`, using hundreds of seeds and replaying a failure before diagnosing it.
