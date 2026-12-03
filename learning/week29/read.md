# Read · Replicated state machines and Raft theory

> **Predict before the reading.** Two replicas execute PUT x=1 and PUT x=2 in opposite orders. What would a later GET reveal?

## Watch

At the replicated-log explanation, draw three servers. Mark when a proposed command can enter a log, become committed, and reach a state machine. [Diego Ongaro, In Search of an Understandable Consensus Algorithm · USENIX ATC 2014](https://www.usenix.org/conference/atc14/technical-sessions/presentation/ongaro)

## Read and annotate

1. Read §§2–5.4, PDF pp. 1–9. Build a state table from Figure 2. Mark which fields survive restart and which fields exist only on the leader. Map the five named safety properties in Figure 3 to the state you would inspect. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=1)
2. Read §2.1 and the start of §2.2, printed pp. 1–2. Name the roles in a single Paxos decision and illustrate where two majorities intersect in a three-node group. [Lamport, Paxos Made Simple (2001)](https://lamport.azurewebsites.net/pubs/paxos-simple.pdf#page=4)
3. Read printed pp. 364–369 on fault-tolerant consensus. Write one sentence each for agreement, validity, and progress in the project’s failure model. [Kleppmann, Designing Data-Intensive Applications, 1st ed. (2017), ch. 9](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch09.html)

## Before you code

Bring a hand-worked election, a leader change, and two conflicting suffixes. Identify what quorum overlap contributes and what depends on the Raft voting and commitment rules.

[Reading library](../docs/reading.md) · [Week checklist](README.md)
