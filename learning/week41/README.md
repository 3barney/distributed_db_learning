# Week 41 study checklist

**Multiple Raft groups** · Phase VI

**13 hours**

- [ ] **Day 1 · 2h** — Read Bigtable’s tablet architecture and review the distributed-database design notes on independent partitions.
- [ ] **Day 2 · 2h** — Plan the placement of twelve replica roles across six nodes and record each shard’s membership.
- [ ] **Day 3 · 2h** — Run independent Raft groups with separate group identities, state, and persistence.
- [ ] **Day 4 · 2h** — Connect all four shard groups to the router and inspect their leaders independently.
- [ ] **Day 5 · 2h** — Send work to each shard and demonstrate that different groups can elect different leaders.
- [ ] **Day 6 · 2h** — Shut down one node and record which groups lose a replica or leader and which keep making progress.
- [ ] **Day 7 · 1h** — Write the placement report and explain the scaling costs of many Raft groups.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- A six-node local cluster running four independent Raft groups with three replicas per shard, plus per-group failure observations.
- [Four-shard placement and leaders](../docs/architecture/week41-multi-raft-placement.md) — Provide the four-by-six placement table and identify the leader observed for each group. Annotate the shutdown experiment with the effect on each shard and the operational costs of keeping independent groups.
- [Week 41 evaluation record](../docs/benchmarks/week41.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

[← Week 40](../week40/README.md) · [Year overview](../README.md) · [Week 42 →](../week42/README.md)
