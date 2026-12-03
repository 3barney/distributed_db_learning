# Read · Threads, goroutines, locks, and races

> **Predict before the reading.** For a capacity-one queue initially full, what do you predict the second producer will observe before any consumer runs?

## Watch

Watch the latch and shared/exclusive access discussion. Sketch a case where two readers can proceed and a writer must wait. Relate the example to the lock protecting your queue state. [CMU 15-445, Fall 2025, lecture 10 · Index Concurrency Control](https://www.youtube.com/watch?v=YgOvfXl6pss)

## Read

- Arpaci-Dusseau & Arpaci-Dusseau, *Operating Systems: Three Easy Pieces*, online version 1.10. Read chapter 28, chapter-PDF pp. 1–2, on mutex ownership, then chapter 30, chapter-PDF pp. 6–13, on the bounded buffer. Trace a woken consumer whose condition changed before it regained the lock. [Locks](https://pages.cs.wisc.edu/~remzi/OSTEP/threads-locks.pdf) · [Condition Variables](https://pages.cs.wisc.edu/~remzi/OSTEP/threads-cv.pdf#page=6)
- Read “Channel communication” and “Locks” in *The Go Memory Model*. Identify the synchronizing edge for one send/receive pair and for an unlock followed by a lock. [Go Memory Model](https://go.dev/ref/mem#chan)

## Apply it to AtlasDB

Draw producer and consumer timelines for an empty and a full queue. Mark each predicate recheck, the protected fields, and the happens-before edge that makes an enqueued value visible. Give one distinct execution for a data race and one for a blocked shutdown.

[Week 21 checklist](README.md) · [Reading library](../docs/reading.md)
