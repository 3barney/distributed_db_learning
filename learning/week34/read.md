# Read · Linearizable reads

> **Predict before the reading.** A becomes isolated with x=0. B and C elect B and acknowledge x=1. What would a subsequent successful read need to observe if nobody writes again?

## Watch

Revisit the real-time ordering examples. Draw a completed write to a new leader followed by a read sent to the old leader. Decide which result would make the history impossible to linearize. [Martin Kleppmann, Distributed Systems 7.2 · Linearizability](https://www.youtube.com/watch?v=noUNH3jDLC0)

## Read and annotate

1. Read §8, PDF p. 13. Underline the two checks the authors introduce for read-only operations and identify the stale-leader case each check addresses. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=13)
2. Read §6.4, printed pp. 72–73, through the quorum-confirmed read procedure and before §6.4.1 on leases. Mark the read index, leadership confirmation, and wait for local state-machine application. [Ongaro, Consensus: Bridging Theory and Practice (Stanford dissertation, 2014)](https://ongardie.net/var/blurbs/pubs/dissertation.pdf#page=89)

## Before you code

Draw the project’s first implementation, a read ordered in the log, beside the quorum-confirmed optimization. For each, show which event permits a reply after an earlier acknowledged write.

[Reading library](../docs/reading.md) · [Week checklist](README.md)
