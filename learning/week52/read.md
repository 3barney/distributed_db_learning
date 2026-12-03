# Read · Final release and demonstration

> **Predict before the reading.** Which prior test would you use to challenge one guarantee you intend to demonstrate for v1.0?

## Watch

Revisit Diego Ongaro’s **In Search of an Understandable Consensus Algorithm** (USENIX ATC 2014). Watch the leader election and log replication examples. Rehearse exactly what the client can observe if the leader fails between majority commitment and a reply. [Individual presentation](https://www.youtube.com/watch?v=no5Im1daS-o)

## Read

- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 9, **printed pp. 324–326**, the opening of “Linearizability”. Choose one real-time precedence constraint to demonstrate after failover. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch09.html)
- Read your Week 38 recovery decision and Week 43 cutover procedure. Mark the durable commit/apply boundary and the configuration epoch that activates the new owner. [Replicated recovery](../docs/decisions/week38-replicated-recovery.md) · [Shard cutover](../docs/decisions/week43-shard-cutover.md)
- Reopen the Week 49 history verdicts, Week 50 benchmark conditions, and the release contract table. For each claim in the final report, identify a saved run that can be reproduced on the release candidate. [History checks](../docs/benchmarks/week49.md) · [Benchmark report](../docs/benchmarks/week50.md) · [Release contracts](../docs/milestones.md#contracts-to-write-down-before-raft)

## Apply it to AtlasDB

On one page, trace PUT through routing, quorum commit, local application, WAL, memtable, and SSTable. Beside the trace list the commands and evidence you need to demonstrate six nodes, four shards, a leader failure, restart, migration, and the survival of acknowledged writes. [Final report outline](../docs/architecture/week52-technical-report.md)

[Week 52 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
