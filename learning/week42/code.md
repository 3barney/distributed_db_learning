# Code · Cluster metadata and placement

> **Trace before building.** At which point in the mutation path must your receiver compare the requested epoch with local ownership?

## Starter files

- [Configuration format and publication](../../code/internal/cluster/placement/config.go) — Implement `Validate`, `Load`, and `Publish`. Define what is durable before a new epoch can authorize writes.
- [Routing validation](../../code/internal/cluster/routing/router.go) — Complete the server’s ownership/epoch check before forwarding a command to a replica.
- [Restart and stale-epoch cases](../../code/internal/cluster/placement/config_test.go) — Round-trip the [sample configuration](../../code/configs/local.example.json) across restarts and exercise rejection of the former owner.

## Build assignment

1. Define a durable, operator-supplied configuration describing shard ownership, replica placement, and a routing epoch. Specify how each node loads the same version after restart.
2. Include routing-version checks in request handling. Define the safe rejection or redirect a caller can use to refresh stale metadata.

## Expected result

A durable operator-supplied cluster configuration, version-aware routing, and restart and stale-request tests. Exercise it with the cases in the [evaluation guide](evaluate.md).
