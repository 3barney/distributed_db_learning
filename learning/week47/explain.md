# Explain · Backup, restore, and data integrity

> **Defend from memory.** Why could individually verified shard backups yield a combined state you never observed in the running cluster?

Use your own traces or measurements to complete [Per-shard backup and restore contract](../docs/architecture/week47-shard-backups.md) and support the claims you make.

- Describe each shard’s capture boundary, backup contents, restore steps, and integrity guarantees.
- Include a cross-shard timeline showing the limits of combining captures from different points in time.

## Defend without notes

1. What evidence shows the restore matches a particular shard’s backup point?
2. Why do independently consistent shard backups fail to guarantee a single globally consistent snapshot?
