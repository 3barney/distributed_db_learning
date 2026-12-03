# Evaluate · Architecture and tradeoff defense

> **Predict before checking.** Which mock-review objection do you predict your existing evidence is least able to settle?

Run a mock design review with four comparisons. Use your own evidence for each answer.

| Decision | Evidence to have open |
| --- | --- |
| LSM versus B+ tree | The pager prototype, compaction measurements, and workload report. |
| Raft versus asynchronous replication | The stale-read history, election and partition tests, and committed-order contract. |
| Hash versus range sharding | The key-distribution and reassignment experiment, plus your scan contract. |
| Linearizability versus availability during partitions | The minority-partition observations and client operation histories. |

Record the strongest objection to each decision, your response, and any unresolved claim. Check that the interface documentation matches a trace through the current code.

[Week 51 checklist and deliverables](README.md)
