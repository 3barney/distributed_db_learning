# Explain · Client routing

> **Defend from memory.** What check stops a server with a plausible leader hint from applying a mutation to the wrong shard?

Use your own traces or measurements to complete [Routing and stale leader hints](../docs/architecture/week40-client-routing.md) and support the claims you make.

- Draw the lookup, redirect, and retry path across a shard election.
- Describe what the receiver validates and how the client preserves the same mutation identity across attempts.

## Defend without notes

1. Which routing information needs a version, and what can change independently of it?
2. Why can a stale cache preserve correctness when every receiving server checks its authority?
