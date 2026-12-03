# Week 42 study checklist

**Cluster metadata and placement** · Phase VI

**13 hours**

- [ ] **Day 1 · 2h** — Read Dynamo and Bigtable on metadata and partition ownership.
- [ ] **Day 2 · 2h** — Define the durable operator-supplied configuration for ownership, replica placements, and routing epochs.
- [ ] **Day 3 · 2h** — Implement configuration loading and record the shard placement each node derives.
- [ ] **Day 4 · 2h** — Validate the request’s epoch and destination before allowing it to change state.
- [ ] **Day 5 · 2h** — Restart every node and compare the configuration each loads with the saved version.
- [ ] **Day 6 · 2h** — Send stale-epoch requests and check for rejection or redirection without a mutation at the wrong owner.
- [ ] **Day 7 · 1h** — Document the metadata contract and explain what dynamic configuration would have to coordinate.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- A durable operator-supplied cluster configuration, version-aware routing, and restart and stale-request tests.
- [Cluster configuration and epoch contract](../docs/architecture/week42-configuration-epochs.md) — List the persistent configuration fields and define what an epoch authorizes. Trace a restart and a stale-epoch request through the actual configuration checks.
- [Week 42 evaluation record](../docs/benchmarks/week42.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

[← Week 41](../week41/README.md) · [Year overview](../README.md) · [Week 43 →](../week43/README.md)
