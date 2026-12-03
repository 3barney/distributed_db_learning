# Evaluate · Raft fault-injection campaign

> **Predict before checking.** Under an identical schedule and starting state, which event should a repeated safety failure first flag on replay?

1. Run hundreds of deterministic seeds. Record the seed range, event limits, failure counts, and the first event at which any safety check failed. Preserve failing seeds for replay.
2. Replay a failure with the same parameters and compare the first divergent event. If every safety check passes, use a partition trace to show how progress can still pause.

Record the conditions, observations, and outcome in your [Week 37 evaluation record](../docs/benchmarks/week37.md).
