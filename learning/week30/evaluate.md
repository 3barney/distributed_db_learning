# Evaluate · Leader election

> **Predict before checking.** With the same seeded schedule, which leader changes do you predict after restoring delivery between two survivors of a leader crash?

- Schedule two simultaneous candidates. Drop votes, delay heartbeats, and verify the election safety property in every trace.
- Trigger repeated elections, stop a leader, and restore enough communication among surviving nodes. Record how the resulting terms and leaders evolve.
- Include a candidate with a less up-to-date log. Inspect whether the vote decision matches the documented rule.

Use the [Week 30 evidence sheet](../docs/benchmarks/week30.md) to record the cases, observations, and conclusions.
