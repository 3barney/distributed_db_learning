# Evaluate · Deterministic distributed simulation

> **Predict before checking.** With identical initial state, seed, fault policy, and manual deliveries, which features of the recorded run do you predict will match on replay?

- Use the same initial state, configuration, seed, and manual actions twice. Compare the resulting event sequence and observed outcomes.
- Demonstrate a node disconnect, delayed message, process-model restart, and healed partition. Exercise loss and duplication rules on named messages.
- Reproduce a stale read. Identify the partition, held delivery, completed write, and subsequent read in the trace.

Use the [Week 28 evidence sheet](../docs/benchmarks/week28.md) to record the cases, observations, and conclusions.
