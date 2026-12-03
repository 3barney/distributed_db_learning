# Evaluate · Linearization points and conditional updates

> **Predict before checking.** From initial value 10, what final counter would you predict after the trace records exactly 37 successful increments and arbitrary failed attempts?

- Start many goroutines on the same known counter. Log attempts, successes, initial value, and final value.
- Verify that every successful increment contributes exactly one to the counter. Force overlapping attempts based on the same observed value and inspect their outcomes.
- Capture a short invocation/response trace and match it to the stated linearization points.

Use the [Week 22 evidence sheet](../docs/benchmarks/week22.md) to record the cases, observations, and conclusions.
