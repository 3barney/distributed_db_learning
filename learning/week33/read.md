# Read · Commitment and state-machine application

> **Predict before the reading.** PUT x=2 precedes DELETE x in the committed log. How would reversing those two applications change what a reader could observe?

## Watch

Use the discussion of log safety to predict the fate of an older-term entry seen on a majority. Record the additional evidence required to consider that entry committed. [MIT 6.824, Lecture 7 · Fault Tolerance, Raft (2)](https://www.youtube.com/watch?v=4r8Mz3MMivY)

## Read and annotate

1. Read §§5.3–5.4, PDF pp. 6–9, especially Figure 8 on p. 8. Redraw the figure and mark which entry can advance the leader’s commit index directly at each stage. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=6)
2. Read §3, printed pp. 8–11. Follow the use of successive consensus instances to order commands. Compare that sequence with the application order of a Raft log. [Lamport, Paxos Made Simple (2001)](https://lamport.azurewebsites.net/pubs/paxos-simple.pdf#page=11)
3. Read printed pp. 348–351 on total-order broadcast. Relate delivery order to the behavior of replicas that execute the same sequence of commands. [Kleppmann, Designing Data-Intensive Applications, 1st ed. (2017), ch. 9](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch09.html)

## Before you code

Trace one old-term and one current-term majority. Write the replicated, committed, and applied prefix at each step and identify where client-visible effects occur.

[Reading library](../docs/reading.md) · [Week checklist](README.md)
