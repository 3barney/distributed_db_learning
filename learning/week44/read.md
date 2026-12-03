# Read · Distributed integration testing

> **Predict before the reading.** Which choice of keys would make a routing mistake visible in a four-shard run?

## Watch

Watch Andy Pavlo’s **Distributed OLTP Database Systems**, CMU 15-445/645, Fall 2024, lecture 23. Focus on the atomic-commit exchange. Mark which participants would be involved in a write batch touching two shards. [Individual lecture](https://www.youtube.com/watch?v=3wNmpE6DsSs)

## Read

- Use *Dynamo* §4.5 for request coordination, *Raft* §5.3 for replicated log order, and *Bigtable* §5.2 for placement. Under each heading draw the corresponding part of the same six-process AtlasDB deployment. [Dynamo, PDF pp. 7–8](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf#page=7) · [Raft, PDF pp. 6–8](https://raft.github.io/raft.pdf#page=6) · [Bigtable, PDF pp. 5–6](https://www.usenix.org/legacy/events/osdi06/tech/chang/chang.pdf#page=5)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 9, **printed pp. 354–359**, “Atomic Commit and Two-Phase Commit (2PC)”. Find the point at which a participant has prepared but does not yet know the transaction outcome. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch09.html)

## Apply it to AtlasDB

Trace one same-shard batch, then a hypothetical two-shard batch. Mark where per-shard Raft evidence stops. In your design notes compare the obligations of a two-phase commit coordinator with the compensating steps of a saga.

[Week 44 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
