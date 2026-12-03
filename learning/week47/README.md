# Week 47 study checklist

**Backup, restore, and data integrity** · Phase VII

**13 hours**

- [ ] **Day 1 · 2h** — Read the FoundationDB architecture paper on fault tolerance and storage management.
- [ ] **Day 2 · 2h** — Identify the metadata needed to describe the exact state captured by each shard backup.
- [ ] **Day 3 · 2h** — Implement a consistent per-shard backup procedure and record its capture boundary.
- [ ] **Day 4 · 2h** — Build the restore command and integrity checker for the backup format.
- [ ] **Day 5 · 2h** — Restore the cluster from backups and compare restored logical data for every shard.
- [ ] **Day 6 · 2h** — Corrupt a backup and exercise integrity checks. Trace the effect of differing shard capture times.
- [ ] **Day 7 · 1h** — Document what the restore guarantees and explain why independent snapshots can disagree globally.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Consistent per-shard backup, a restore command, an integrity checker, and a full cluster restore exercise.
- [Per-shard backup and restore contract](../docs/architecture/week47-shard-backups.md) — Describe each shard’s capture boundary, backup contents, restore steps, and integrity guarantees. Include a cross-shard timeline showing the limits of combining captures from different points in time.
- [Week 47 evaluation record](../docs/benchmarks/week47.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

[← Week 46](../week46/README.md) · [Year overview](../README.md) · [Week 48 →](../week48/README.md)
