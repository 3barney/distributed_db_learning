# Evaluate · Planned shard migration

> **Predict before checking.** If transfer stops before verification, which placement do you predict will be authoritative after restart?

1. Record checksums, key counts, and logical values from the source and restored target. Complete cutover only after they agree. Verify that writes in the new epoch go to the new authoritative placement.
2. Interrupt a transfer before verification. Check the durable epoch, the original placement’s authority, and the target’s response to a write. Record the maintenance write status separately from ownership.

Record the conditions, observations, and outcome in your [Week 43 evaluation record](../docs/benchmarks/week43.md).
