# Read · Log replication

> **Predict before the reading.** Two replicas both have four entries, but their fourth terms differ. What would you predict for an append using index 4 as predecessor?

## Watch

Follow a client command from leader to follower. At the first disagreement about the existing log, draw the previous-index and previous-term pair the follower receives. [MIT 6.824, Lecture 6 · Fault Tolerance, Raft (1)](https://www.youtube.com/watch?v=64Zp3tzNbpE)

## Read and annotate

1. Read §5.3, PDF pp. 6–8, with Figures 6 and 7. Choose a divergent follower in Figure 7 and draw the consistency checks needed to locate the last shared entry. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=6)
2. Read §2.2, printed pp. 2–6. Trace a numbered proposal through prepare and accept and identify what an accept response tells the proposer. Compare that evidence with one AppendEntries success response. [Lamport, Paxos Made Simple (2001)](https://lamport.azurewebsites.net/pubs/paxos-simple.pdf#page=5)
3. Read printed pp. 158–160 on replication-log representations. Identify what a Raft command records at the abstraction level used by your state machine. [Kleppmann, Designing Data-Intensive Applications, 1st ed. (2017), ch. 5](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch05.html)

## Before you code

Prepare a three-column trace for follower response, leader estimate of follower progress, and evidence of commitment. Mark the entries a follower may replace.

[Reading library](../docs/reading.md) · [Week checklist](README.md)
