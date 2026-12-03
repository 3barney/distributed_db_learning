# Read · Integrate Raft with your LSM engine

> **Predict before the reading.** A command is committed at index 25, but the leader dies before the engine applies it. Which recovered position would you expect to differ from the committed position?

## Watch

At the replicated-state-machine example, trace one command through ordered delivery and application. Add a disk write under each replica and mark what would be visible immediately after a crash. [Martin Kleppmann, Distributed Systems 5.3 · State Machine Replication](https://www.youtube.com/watch?v=mlWOQuO55PE)

## Read and annotate

1. Read §2, PDF pp. 1–2, and review Figure 2 on p. 4. On your drawing, label the committed Raft order, last applied index, and resulting application state. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=1)
2. Read §5.2, printed pp. 57–58, then §5.3.3, printed pp. 60–61. Compare the author’s disk-backed state machine with your local LSM/WAL. Identify which local updates must become durable together to support replay. [Ongaro, Consensus: Bridging Theory and Practice (Stanford dissertation, 2014)](https://ongardie.net/var/blurbs/pubs/dissertation.pdf#page=74)
3. Reopen your Week 19 report’s recovery authority and batch rules. Choose one committed mutation and place it, the applied Raft index, and its client deduplication result in the same local durability boundary. [Week 19 recovery design](../docs/architecture/week19-recovery-and-atomic-batches.md)

## Before you code

Trace a crash after commitment but before application, and another after application but before reply. Label the durable evidence for replay and for returning the result of a retry.

[Reading library](../docs/reading.md) · [Week checklist](README.md)
