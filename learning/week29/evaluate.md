# Evaluate · Replicated state machines and Raft theory

> **Predict before checking.** A alone holds an uncommitted index 2. B and C have identical logs ending at 1 and elect B. Which part of A’s log must your paper trace preserve?

- Work on paper before writing networked code. Trace an election and a new election after leader failure, labeling terms, voters, and each node's role.
- Create conflicting uncommitted logs, then trace a permissible leader change and the resulting committed prefix. Identify any outcome disallowed by the election or commit rules.
- For each trace enumerate the messages and assumptions needed, so it can become a deterministic simulator case later.

Use the [Week 29 evidence sheet](../docs/benchmarks/week29.md) to record the cases, observations, and conclusions.
