# Evaluate · Linearizable reads

> **Predict before checking.** After the new majority acknowledges x=2, direct the next read to the isolated old leader. Which client-visible result would contradict the history?

- Record invocations and completions while a writer and readers overlap with a leader failure. Track keys, values, terms, and client-visible replies.
- After a write completes, issue a read before any subsequent write. Check that it cannot return the earlier value, including on a former leader.
- For overlapping writes and reads, construct a legal sequential order that respects real-time precedence or record a counterexample. Do not mistake an overlapping operation for one that completed earlier.

Use the [Week 34 evidence sheet](../docs/benchmarks/week34.md) to record the cases, observations, and conclusions.
