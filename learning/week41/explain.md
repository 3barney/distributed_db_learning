# Explain · Multiple Raft groups

> **Defend from memory.** How can a single node failure produce different client histories on two shards in the same deployment?

Use your own traces or measurements to complete [Four-shard placement and leaders](../docs/architecture/week41-multi-raft-placement.md) and support the claims you make.

- Provide the four-by-six placement table and identify the leader observed for each group.
- Annotate the shutdown experiment with the effect on each shard and the operational costs of keeping independent groups.

## Defend without notes

1. Why can one global Raft group constrain horizontal scale?
2. What additional elections, logs, heartbeats, and recovery work arise when a node hosts multiple groups?
