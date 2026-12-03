# Read · Multiple Raft groups

> **Predict before the reading.** Which replica roles in your proposed placement would a single process failure remove?

## Watch

Watch **Distributed SQL Architecture**, Jim Walker, Cockroach Labs. Start at **12:04** for ranges and sharding, then continue through the Raft and replication discussion beginning at **16:05**. Sketch how one physical node can be a replica in several groups. [Individual recording, starting at 12:04](https://www.youtube.com/watch?v=j5k3nvl1qJY&t=724s)

## Read

- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 6, **printed pp. 199–201**, chapter opening and “Partitioning and Replication”. Draw separate boundaries around a logical partition and its replica set. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch06.html)
- In *Bigtable* §§5.1–5.2, identify who locates a tablet, who assigns it, and what happens after a tablet server becomes unavailable. Identify which of those responsibilities belongs to each AtlasDB shard leader and which belongs to cluster configuration. [Bigtable, PDF pp. 4–6](https://www.usenix.org/legacy/events/osdi06/tech/chang/chang.pdf#page=4)

## Apply it to AtlasDB

Draw a four-shard by six-node placement grid. Put three replicas in each row and choose a leader. Cross out one node, then identify the groups that must elect a leader and the groups that can continue immediately.

[Week 41 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
