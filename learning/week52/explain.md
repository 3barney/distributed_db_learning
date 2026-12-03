# Explain · Final release and demonstration

> **Defend from memory.** What evidence would you show a reviewer who saw the leader restart but doubts that an acknowledged delete survived migration?

Trace a PUT from the client's key to the router, shard leader, Raft log, majority commitment, state-machine application, local WAL, memtable, and eventual SSTable flush. Mark when the client sees a response and describe how recovery handles a crash before and after that point.

For the oral defense, draw on the year's work:

- Derive the skip-list search cost. Compare B+ trees and LSM trees. Explain sparse indexes and Bloom filters in a read.
- Trace a crash between WAL append and sync and between compaction output and manifest replacement. Explain which versions an active snapshot keeps alive.
- Defend atomic CAS, same-shard batches, linearizable reads, and retry handling after an ambiguous timeout.
- Explain majority commitment, follower catch-up, migration ownership, and the limits of cross-shard operations.
- Use one latency spike to discuss compaction. Contrast AtlasDB’s choices with Dynamo, Bigtable, and Spanner under their respective requirements.

[Week 52 checklist and deliverables](README.md)
