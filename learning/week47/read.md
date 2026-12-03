# Read · Backup, restore, and data integrity

> **Predict before the reading.** If two shard backups finish ten seconds apart, what can their headers tell you about the combined view?

## Watch

Watch Senthil Kumar Ramamoorthy’s **Instant Backups and Restores** (FoundationDB Summit 2018). Identify what the example captures and what must still be available to restore it. Turn those observations into two questions about an AtlasDB shard backup. [Individual lightning talk](https://www.youtube.com/watch?v=hxjAS_1_qbE)

## Read

- Read *FoundationDB* §2.4.4, “Transaction System Recovery.” Locate the recovery version and distinguish recovering an existing cluster from reconstructing a cluster from a backup. [FoundationDB, PDF pp. 5–6](https://www.foundationdb.org/files/fdb-paper.pdf#page=5)
- Read the overview at the start of the FoundationDB backup guide. Note how a snapshot and change logs together establish a restorable point. [FoundationDB backup and restore](https://apple.github.io/foundationdb/backups.html)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 5, **printed pp. 155–156**, “Setting Up New Followers”. Extract the ordering information needed to connect a snapshot to subsequent updates. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch05.html)

## Apply it to AtlasDB

For one shard record the ID, epoch, snapshot position, and integrity evidence you would need to verify a restore. Draw two shard timelines with staggered capture times and give an example of a cross-shard view that could never have existed at one instant.

[Week 47 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
