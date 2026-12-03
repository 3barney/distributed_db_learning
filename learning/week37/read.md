# Read · Raft fault-injection campaign

> **Predict before the reading.** In one run, a partition stalls all client calls. In another, two applied commands disagree at index 5. Which trace would you expect a state-machine safety check to reject?

## Watch

Revisit the replay discussion. For the Raft campaign, pick one partition, restart, and message-delivery order. Write down everything beyond the seed that a second run needs to reproduce the same history. [Will Wilson, Testing Distributed Systems w/ Deterministic Simulation](https://www.youtube.com/watch?v=4fFDFbi3toc)

## Read and annotate

1. Read Figure 3, PDF p. 5, and §5.4.3, PDF p. 9. For election safety, log matching, committed-prefix preservation, and state-machine agreement, name the term, index, or value to capture. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=5)
2. Read the test descriptions and timeline guidance under Parts 3A–3D. Select one election, replication, persistence, and snapshot scenario for your deterministic test harness. [MIT 6.5840, Lab 3 · Raft](https://pdos.csail.mit.edu/6.5840/labs/lab-raft1.html)
3. Read printed pp. 306–309 on the system model, safety, and liveness. Give an example of a run that stops making progress while preserving the chosen safety property. [Kleppmann, Designing Data-Intensive Applications, 1st ed. (2017), ch. 8](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch08.html)

## Before you code

Prepare one trace that pauses during a partition and another that applies two different commands at one index. Specify which monitor should report a failure and which events establish the verdict.

[Reading library](../docs/reading.md) · [Week checklist](README.md)
