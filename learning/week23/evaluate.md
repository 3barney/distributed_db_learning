# Evaluate · MVCC and snapshot reads

> **Predict before checking.** Key k has value A at sequence 2, B at 5, and a deletion at 9. If the snapshot at 3 closes, what should the open snapshot at 7 read for k after compaction?

- Open a snapshot, overwrite one key and delete another, and query both the snapshot and the current view before and after compaction.
- Create overlapping snapshots at different logical versions. Release the older handle, compact again, and verify that the remaining view is preserved.
- Exercise reads during concurrent mutations. Compare each snapshot read with the corresponding prefix of a known sequence history.

Use the [Week 23 evidence sheet](../docs/benchmarks/week23.md) to record the cases, observations, and conclusions.
