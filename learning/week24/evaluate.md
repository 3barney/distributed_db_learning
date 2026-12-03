# Evaluate · Atomic batches and isolation

> **Predict before checking.** With initial values (1,1) and one batch changing both to (2,2), what pairs do you predict across snapshots taken during publication?

- Interleave concurrent reads and a batch that changes two related values. Use a single snapshot or other declared atomic observation when judging the pair.
- Crash around the batch durability and publication boundaries. Restart and check that acknowledged batches recover in full and no recovered state contains half a batch.
- Run the race detector, contended CAS counter, and snapshot-under-concurrent-mutation scenarios as part of the release gate.

Use the [Week 24 evidence sheet](../docs/benchmarks/week24.md) to record the cases, observations, and conclusions.
