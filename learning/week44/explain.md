# Explain · Distributed integration testing

> **Defend from memory.** What observation of the other three groups would strengthen a failover result collected from only the affected shard?

Use your own traces or measurements to complete [Sharded database integration and guarantees](../docs/architecture/week44-sharded-release.md) and support the claims you make.

- Document topology, successful operations, supported failures, recovery, and migration in the release demonstration.
- Describe the scope of atomicity and compare two-phase commit with application-level sagas at a conceptual level.

## Defend without notes

1. Why does the current single-shard batch guarantee stop at a shard boundary?
2. How do coordinated commit and application-level compensation differ when one participant succeeds before another fails?
