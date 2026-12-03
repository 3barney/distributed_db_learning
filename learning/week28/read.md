# Read · Deterministic distributed simulation

> **Predict before the reading.** If an acknowledged write is followed by a GET on a disconnected replica, which held message do you predict could make that read stale?

## Watch

Focus on the simulated network and the use of reproducible randomness. Pick one delayed message and list the scheduling decisions the simulator must repeat to deliver it in exactly the same position. [Will Wilson, Testing Distributed Systems w/ Deterministic Simulation](https://www.youtube.com/watch?v=4fFDFbi3toc)

## Read and annotate

1. Read §4, “Simulation Testing,” PDF pp. 8–9. Separate deterministic scheduling, injected failures, and the workload that detects a bad outcome. [Zhou et al., FoundationDB (2021)](https://www.foundationdb.org/files/fdb-paper.pdf#page=8)
2. Read the tester-timeline paragraph in “Part 3A: leader election.” Follow its example visualization and choose three events your own simulator should record. [MIT 6.5840, Lab 3 · Raft](https://pdos.csail.mit.edu/6.5840/labs/lab-raft1.html)
3. Read printed pp. 277–281 on unreliable networks and fault detection. For one timeout, write down two possible underlying event sequences. [Kleppmann, Designing Data-Intensive Applications, 1st ed. (2017), ch. 8](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch08.html)

## Before you code

Sketch a seed, an initial event queue, and a delivery order that produces a partition and recovery. Mark delivery, execution, and durable acknowledgment at separate points.

[Reading library](../docs/reading.md) · [Week checklist](README.md)
