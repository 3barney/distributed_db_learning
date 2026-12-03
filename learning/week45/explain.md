# Explain · Observability and distributed debugging

> **Defend from memory.** Which timestamp in your trace most weakens your first explanation of a p99 spike?

Use your own traces or measurements to complete [Tracing a slow follower](../docs/architecture/week45-observability.md) and support the claims you make.

- Map each metric and correlated event to the component and question it describes.
- Build a short timeline and justify a diagnosis using observations from the normal and slow-follower runs.

## Defend without notes

1. How could a stable mean coexist with a worse p99?
2. Which measurement locates a slow follower, and what further evidence identifies the effect on clients?
