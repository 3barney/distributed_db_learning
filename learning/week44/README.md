# Week 44 study checklist

**Distributed integration testing** · Phase VI

**13 hours**

- [ ] **Day 1 · 2h** — Review Dynamo, Raft, and Bigtable against AtlasDB’s partitioning, consensus, and ownership choices.
- [ ] **Day 2 · 2h** — Specify an integration workload spanning four shards and a record of acknowledged writes.
- [ ] **Day 3 · 2h** — Finish routing and independent shard-leader integration in the six-process cluster.
- [ ] **Day 4 · 2h** — Connect restart recovery and planned maintenance-mode migration to the client/server tests.
- [ ] **Day 5 · 2h** — Exercise replica failures and restarts. Verify shard ownership, acknowledged data, and unaffected groups.
- [ ] **Day 6 · 2h** — Demonstrate and check a full migration. Collect evidence for the atlasdb-v0.7 release gates.
- [ ] **Day 7 · 1h** — Defend the per-shard atomicity boundary and compare two-phase commit and sagas conceptually.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- The atlasdb-v0.7 sharded client/server release candidate and a reproducible six-process integration and maintenance-migration scenario.
- [Sharded database integration and guarantees](../docs/architecture/week44-sharded-release.md) — Document topology, successful operations, supported failures, recovery, and migration in the release demonstration. Describe the scope of atomicity and compare two-phase commit with application-level sagas at a conceptual level.
- [Week 44 evaluation record](../docs/benchmarks/week44.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

## Milestone 6 · Sharded distributed database

Release target **atlasdb-v0.7**. Deploy six local processes with four shards and three replicas per shard. Show that each affected group tolerates a replica failure, preserves acknowledged writes, and accepts requests for the correct shard. Demonstrate a verified maintenance-mode migration.

[← Week 43](../week43/README.md) · [Year overview](../README.md) · [Week 45 →](../week45/README.md)
