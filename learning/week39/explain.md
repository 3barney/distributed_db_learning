# Explain · Partitioning and consistent hashing

> **Defend from memory.** Which keys did your placement experiment move even though the dataset itself never changed?

Use your own traces or measurements to complete [Partitioning comparison](../docs/algorithms/week39-partitioning.md) and support the claims you make.

- Illustrate one key’s assignment under each strategy and explain how configuration changes affect it.
- Use the measured distributions and remapping fractions to defend a strategy and discuss ordered scans.

## Defend without notes

1. Why might many keys move under modulo hashing after the node count changes?
2. What does range partitioning buy for an ordered scan, and how could skew change the distribution of work?
