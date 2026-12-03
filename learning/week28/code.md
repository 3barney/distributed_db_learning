# Code · Deterministic distributed simulation

> **Trace before building.** What state must the replay capture at a restart while a message to that process is still queued?

Build a seeded simulated network with delay, loss, duplication, partitions, manual delivery, and process-model restart, and provide replayable scenarios.

- Represent queued messages and give the test controller a manual delivery operation. Support configurable delay, loss, duplication, and partitions.
- Control scheduling choices with a deterministic pseudo-random seed. Record the initial state, rules, seed, and event sequence needed for replay.
- Implement disconnect, restart of a process model, and partition healing with an explicit policy for queued messages and volatile state.

## Starter files

- [Simulated network and process contract](../../code/testkit/simulator/network.go) — Implement `Process`, `Network`, and its manual and seeded delivery controls. Use `Run`, `Record`, and `Replay` to preserve the conditions for reproducing a failure.
- [Replay and fault trials](../../code/testkit/simulator/network_test.go) — Complete `TestSeededReplay` and `TestDeliveryFaultsAndRestart`, including a restart with messages still queued.
