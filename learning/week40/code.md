# Code · Client routing

> **Trace before building.** Your router retries after a stale hint. The new receiver is a leader, but for another shard. What authority check must happen before proposing the mutation?

## Starter files

- [Client routing and redirects](../../code/internal/cluster/routing/router.go) — Implement `Router.Call` and `ValidateTarget` using `Directory` and `Transport`. Resolve retryable redirects while preserving the logical request ID.
- [RPC contracts](../../code/internal/network/rpc.go) — Carry the original `Request` and its response through the routing envelope.
- [Leader-change test](../../code/internal/cluster/routing/routing_test.go) — Complete `TestStaleLeaderHint` using an old leader hint and a deliberately wrong-shard hint.

## Build assignment

1. Route a key through the deterministic mapping to a logical shard, then resolve a leader hint. Define how a server checks that it can accept the request and which information it returns on redirection.
2. Handle stale hints and retryable failures while retaining the logical request identity. Record enough information to reconstruct where a successful request was applied.

## Expected result

A shard-aware router and client retry path with server-side ownership validation and leader-change tests. Exercise it with the cases in the [evaluation guide](evaluate.md).
