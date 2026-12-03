# Explain · Threads, goroutines, locks, and races

> **Defend from memory.** What sequence of events could lose an update even if each individual memory access took a lock?

- Where does a happens-before edge arise in your queue, and what fact does it let a reader rely on?
- Use a multi-step read/modify/write operation to explain why atomic individual memory accesses can still yield an incorrect database result.

Complete the [written explanation](../docs/architecture/week21-queue-and-shutdown.md) using one of your own traces or measurements. Rehearse the argument without notes.
