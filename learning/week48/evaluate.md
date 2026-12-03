# Evaluate · Security and operational limits

> **Predict before checking.** With a bounded disk-full fixture, which client result and recovered state would violate the stated durability contract?

1. Verify that an unauthorized administrative request cannot change state and that an oversized frame is rejected within the configured limit. Supply an invalid configuration and check the startup result.
2. Simulate a disk-full error using a bounded test fixture. Record the response and durable state. Exercise graceful termination with work in flight, restart the node, and compare health and acknowledged data to the documented expectations.

Record the conditions, observations, and outcome in your [Week 48 evaluation record](../docs/benchmarks/week48.md).
