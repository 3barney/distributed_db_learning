# Code · Threads, goroutines, locks, and races

> **Trace before building.** Which state must a waiting consumer recheck while holding the mutex after Close wakes it?

Implement a bounded producer-consumer queue with mutexes and condition variables, add concurrent AtlasDB workloads, and exercise the race detector and shutdown path.

- Define the queue capacity, predicates for full and empty, mutex ownership, and the wake-up policy for work and shutdown.
- Drive the database from concurrent readers and writers. Identify the shared state each operation touches.
- Keep the deliberate race in a temporary local experiment, capture its report, and restore synchronization for the submitted implementation.

## Starter files

- Fill in `Queue[T]`, `NewQueue`, `Put`, `Take`, and `Close` with the chosen mutex, conditions, and shutdown behavior. `TestQueueShutdown` is the entry point for checking blocked producers and consumers. [Bounded queue](../../code/internal/concurrency/queue.go) · [Shutdown test](../../code/internal/concurrency/queue_test.go)
- Use `TestConcurrentWorkload` for the engine’s concurrent readers and writers and use the race detector once the test performs real work. [Concurrent workload test](../../code/internal/storage/engine/engine_test.go)
