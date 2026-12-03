# Week 52 study checklist

**Final release and demonstration** · Phase VIII

**13 hours**

- [ ] **Day 1 · 2h** — Review the release contracts and earlier milestone evidence. Match every promised operation and supported failure with a test or demonstration.
- [ ] **Day 2 · 2h** — Package the local six-node, four-shard configuration, deployment instructions, automated tests, and benchmark scripts for the release candidate.
- [ ] **Day 3 · 2h** — Rehearse setup from the instructions. Identify each shard leader, write data across all four shards, and retain the acknowledged operations.
- [ ] **Day 4 · 2h** — Stop one leader, show service recovery, then restart the failed node. Check the affected shard’s acknowledged data and follower catch-up.
- [ ] **Day 5 · 2h** — Migrate a shard in maintenance mode. Verify the new epoch and placement, resume writes, and check every previously acknowledged write’s expected effect.
- [ ] **Day 6 · 2h** — Run the final correctness and fault-injection suites against the exact release candidate. Record commands, outcomes, and the release identifier.
- [ ] **Day 7 · 1h** — Deliver the technical report and demonstrate a client request down to disk and back, including failures at each major component.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- **Build and verify.** AtlasDB v1.0 release candidate with deployment instructions, an executable local demonstration, automated correctness and fault tests, benchmark scripts, and a complete technical report.
- [Final architecture report](../docs/architecture/week52-technical-report.md) — Explain the request and recovery paths, interfaces, guarantees, alternatives, measurements, and limitations. Cite completed weekly evidence and decision records.
- [Week 52 release verification and demonstration](../docs/benchmarks/week52.md) — Record the release candidate, reproduction steps, six-node topology, shard leaders, failover and migration results, acknowledged-data reconciliation, and final suite outcomes.

## Final milestone · AtlasDB v1.0

Demonstrate durable local storage, independently replicated shards, leader failover, and the documented consistency guarantees. Deliver the verified release and defend its behavior from a client request to persistent bytes and back.

[← Week 51](../week51/README.md) · [Year overview](../README.md)
