# Week 40 study checklist

**Client routing** · Phase VI

**13 hours**

- [ ] **Day 1 · 2h** — Read Dynamo’s partitioning and request-coordination sections and trace one routed mutation.
- [ ] **Day 2 · 2h** — Specify what the router caches about shards, leaders, and configuration versions.
- [ ] **Day 3 · 2h** — Implement key-to-shard routing and discovery of the shard’s current Raft leader.
- [ ] **Day 4 · 2h** — Handle redirects, stale hints, and retryable failures while preserving the mutation’s request identity.
- [ ] **Day 5 · 2h** — Force an election during a stream of requests. Record the old target, redirects, and final accepting leader.
- [ ] **Day 6 · 2h** — Verify that successful writes reached the authoritative shard and that stale hints led to safe outcomes.
- [ ] **Day 7 · 1h** — Document the request trace and explain why servers validate routing information.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- A shard-aware router and client retry path with server-side ownership validation and leader-change tests.
- [Routing and stale leader hints](../docs/architecture/week40-client-routing.md) — Draw the lookup, redirect, and retry path across a shard election. Describe what the receiver validates and how the client preserves the same mutation identity across attempts.
- [Week 40 evaluation record](../docs/benchmarks/week40.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

[← Week 39](../week39/README.md) · [Year overview](../README.md) · [Week 41 →](../week41/README.md)
