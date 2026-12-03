# Read · Leader election

> **Predict before the reading.** A and B start elections together. C receives B’s vote request first. If C has an equally fresh log and has not voted, which event could give B a majority?

## Watch

Follow the leader-election example. Pause before counting the last vote and predict the role and term at each server. Repeat your trace with one delayed heartbeat. [Martin Kleppmann, Distributed Systems 6.2 · Raft (corrected recording)](https://www.youtube.com/watch?v=uXEYuDwm7e4)

## Read and annotate

1. Read §5.2, PDF pp. 5–6, Figure 2 on p. 4, and §5.4.1 on pp. 8–9. Extract the election triggers, vote rules, timer-reset conditions, and log-freshness test. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=4)
2. Read §2.4, printed p. 7. Describe the competing proposers in Lamport’s progress example and compare their behavior with a split vote. [Lamport, Paxos Made Simple (2001)](https://lamport.azurewebsites.net/pubs/paxos-simple.pdf#page=10)
3. Read §3.4, printed pp. 16–17. Turn the role changes into a transition table indexed by current role, term, and incoming event. [Ongaro, Consensus: Bridging Theory and Practice (Stanford dissertation, 2014)](https://ongardie.net/var/blurbs/pubs/dissertation.pdf#page=33)

## Before you code

Trace three voters through a split vote, another term, and a delayed vote from the first term. Give the evidence for every transition.

[Reading library](../docs/reading.md) · [Week checklist](README.md)
