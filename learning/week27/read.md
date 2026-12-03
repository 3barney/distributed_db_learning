# Read · Consistency models and CAP

> **Predict before the reading.** Starting with k=0 on both replicas, what does your asynchronous design predict for a read on B after A accepts k=1 while delivery is held?

## Watch

Pause at a history with overlapping operations. Give one legal sequential order, then change one response so that no order respects real time. [Martin Kleppmann, Distributed Systems 7.2 · Linearizability](https://www.youtube.com/watch?v=noUNH3jDLC0)

## Read and annotate

1. Read §2 and the proof of Theorem 1 in §3.1, PDF pp. 2–5. Draw the write on one side of a partition, then the subsequent read on the other. Identify the reply that would break atomicity and the wait that would break availability. [Gilbert and Lynch, Brewer’s Conjecture (2002)](https://www.comp.nus.edu.sg/~gilbert/pubs/BrewersConjecture-SigAct.pdf#page=2)
2. Read §2.1–2.2, PDF pp. 5–7. Label the invocation, response, and real-time precedence constraints in your drawing. [Herlihy and Wing, Linearizability (1990)](https://cs.brown.edu/~mph/HerlihyW90/p463-herlihy.pdf#page=5)
3. Read printed pp. 335–338 on the cost of linearizability. Mark what a client on each side of the partition can observe. [Kleppmann, Designing Data-Intensive Applications, 1st ed. (2017), ch. 9](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch09.html)

## Before you code

Bring a two-replica history for the Week 27 experiment. State which outcomes linearizability, sequential consistency, and eventual consistency allow, and whether a quorum is reachable on each side.

[Reading library](../docs/reading.md) · [Week checklist](README.md)
