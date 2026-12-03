# Evaluate · Clocks, ordering, and failure models

> **Predict before checking.** For a schedule with one send/receive edge and two unrelated local events, what changes do you predict in the logical trace if only the supplied wall-clock times change?

- Check that each causal edge is consistent with the logical timestamps and validate one longer causal chain by hand.
- Exhibit two events with no path in either direction. Document why ordering their timestamps alone cannot establish causation.
- Trace two executions that look identical to a waiting process at timeout, one with a delayed response and one with a crash or partition.

Use the [Week 26 evidence sheet](../docs/benchmarks/week26.md) to record the cases, observations, and conclusions.
