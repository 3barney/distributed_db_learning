# Evaluate · Consistency models and CAP

> **Predict before checking.** If the held copy of k=1 is delivered before the next GET on B and there are no other writes, what response do you predict?

- Complete a write on one side while replication is held, then invoke a read on the other. Give the exact response and real-time precedence.
- Accept writes on both sides for the same key. Record each observed value and the message events around partition healing.
- Compare the recorded histories with the single-key specification. Label the observation that rules out a legal linearization.

Use the [Week 27 evidence sheet](../docs/benchmarks/week27.md) to record the cases, observations, and conclusions.
