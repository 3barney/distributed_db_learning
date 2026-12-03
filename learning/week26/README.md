# Week 26 study checklist

**Clocks, ordering, and failure models** · Phase IV

**13 hours**

- [ ] **Day 1 · 2h** — Read Lamport on physical clocks, logical clocks, and happens-before. Draw an event graph with two processes.
- [ ] **Day 2 · 2h** — Classify event pairs as ordered or concurrent. Contrast crash-stop, crash-recovery, delay, and partition in the simulator's model.
- [ ] **Day 3 · 2h** — Implement local, send, and receive events with a Lamport clock at each process.
- [ ] **Day 4 · 2h** — Generate message exchanges and reconstruct causal relationships using process order and send/receive edges.
- [ ] **Day 5 · 2h** — Produce two causally unordered events and compare their logical and wall-clock timestamps.
- [ ] **Day 6 · 2h** — Compare a delayed reply with an unresponsive process. Record what a timeout reveals and what it leaves unresolved.
- [ ] **Day 7 · 1h** — Explain the difference between safety and liveness using your own event trace.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Implement Lamport logical clocks and a small event simulator that records local events, sends, receives, and causal edges.
- [learning/docs/algorithms/week26-logical-clocks.md](../docs/algorithms/week26-logical-clocks.md) — Define the event model, Lamport clock rules, failure assumptions, and the limits of timestamp-based ordering.
- [learning/docs/benchmarks/week26.md](../docs/benchmarks/week26.md) — Record ordered and concurrent event pairs and a timeout trace that leaves the remote process's state ambiguous.

[← Week 25](../week25/README.md) · [Year overview](../README.md) · [Week 27 →](../week27/README.md)
