# Week 21 study checklist

**Threads, goroutines, locks, and races** · Phase III

**13 hours**

- [ ] **Day 1 · 2h** — Read Go's memory model and the OSTEP concurrency chapters. Mark the shared state in a bounded queue.
- [ ] **Day 2 · 2h** — Study CMU's concurrency-control lectures. Compare mutexes, read-write locks, condition variables, and channels for the operations in your queue.
- [ ] **Day 3 · 2h** — Implement a bounded producer-consumer queue with mutexes and condition variables. Define when producers and consumers wait.
- [ ] **Day 4 · 2h** — Add concurrent reads and writes to AtlasDB. Specify how queue waiters learn that shutdown has begun.
- [ ] **Day 5 · 2h** — Use a controlled local test to introduce a race, capture the race-detector report, and explain the two accesses it identifies.
- [ ] **Day 6 · 2h** — Correct the race, run go test -race, and exercise shutdown with blocked producers and consumers. Verify that all goroutines finish.
- [ ] **Day 7 · 1h** — Explain why protecting one memory access does not make a multi-step database mutation atomic.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Implement a bounded producer-consumer queue with mutexes and condition variables, add concurrent AtlasDB workloads, and exercise the race detector and shutdown path.
- [learning/docs/architecture/week21-queue-and-shutdown.md](../docs/architecture/week21-queue-and-shutdown.md) — Specify the queue predicates and shutdown behavior, then illustrate the difference between memory synchronization and operation atomicity.
- [learning/docs/benchmarks/week21.md](../docs/benchmarks/week21.md) — Record the deliberate race, its correction, the final race-detector run, and shutdown outcomes for blocked workers.

[← Week 20](../week20/README.md) · [Year overview](../README.md) · [Week 22 →](../week22/README.md)
