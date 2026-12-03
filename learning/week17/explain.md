# Explain · Flushes and metadata manifests

> **Defend from memory.** What makes a newly flushed table authoritative after a restart?

- What would the engine read after restarting with a complete SSTable that its manifest does not yet name?
- Which durable event makes the old log dispensable? Explain how a stale or partial metadata update could otherwise lose a key.

Complete the [written explanation](../docs/architecture/week17-flush-and-manifest.md) using one of your own traces or measurements. Rehearse the argument without notes.
