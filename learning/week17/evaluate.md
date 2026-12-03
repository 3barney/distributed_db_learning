# Evaluate · Flushes and metadata manifests

> **Predict before checking.** If the flush stops after table sync but before the new manifest is published, which files do you predict restart will use to reconstruct the acknowledged keys?

- Write a mix of overwrites and deletes, and label which operations the engine acknowledged as durable before each interruption.
- Restart separately before SSTable completion, after file synchronization, during manifest replacement, and before obsolete-log cleanup.
- Record the selected manifest, live tables, and replayed log. Compare recovered reads against the acknowledged history and check that deleted keys stay deleted.

Use the [Week 17 evidence sheet](../docs/benchmarks/week17.md) to record the cases, observations, and conclusions.
