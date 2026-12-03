# Explain · Cluster metadata and placement

> **Defend from memory.** What would let a restarted receiver reject yesterday’s placement while accepting a fresh request for the same key?

Use your own traces or measurements to complete [Cluster configuration and epoch contract](../docs/architecture/week42-configuration-epochs.md) and support the claims you make.

- List the persistent configuration fields and define what an epoch authorizes.
- Trace a restart and a stale-epoch request through the actual configuration checks.

## Defend without notes

1. Which inconsistencies in metadata could undermine an otherwise correct Raft group?
2. What agreement and recovery responsibilities would a fully dynamic configuration service take on?
