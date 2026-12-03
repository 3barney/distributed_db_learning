# Week 43 study checklist

**Planned shard migration** · Phase VI

**13 hours**

- [ ] **Day 1 · 2h** — Revisit Raft snapshots and the partitioning papers. Mark the source of authority before and after cutover.
- [ ] **Day 2 · 2h** — Define the affected shard’s write stop, snapshot boundary, verification evidence, and new epoch.
- [ ] **Day 3 · 2h** — Implement maintenance mode and transfer a consistent shard snapshot to the target placement.
- [ ] **Day 4 · 2h** — Verify the target and activate the new configuration epoch only after the required checks pass.
- [ ] **Day 5 · 2h** — Compare key counts, values, and checksums before and after a complete migration.
- [ ] **Day 6 · 2h** — Interrupt a transfer. Verify the original placement stays authoritative until cutover succeeds.
- [ ] **Day 7 · 1h** — Document the cutover and explain what continued writes would change about migration.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- A maintenance-mode migration procedure with verification, a versioned cutover, and tests covering incomplete transfers.
- [Maintenance-mode shard cutover](../docs/decisions/week43-shard-cutover.md) — Draw the ownership and write-permission timeline across transfer, verification, and epoch activation. State the evidence that permits cutover and describe the recovery choices after an interrupted transfer.
- [Week 43 evaluation record](../docs/benchmarks/week43.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

[← Week 42](../week42/README.md) · [Year overview](../README.md) · [Week 44 →](../week44/README.md)
