# Evaluate · Correctness testing

> **Predict before checking.** For one timed-out CAS followed by a read, what checker verdict do you predict from your recorded legal outcomes?

1. Check one known-legal history and one deliberately stale history. For each, write down the expected verdict before running the checker.
2. Run concurrent clients on the local cluster. Record operations during a node stop, a partition, a follower restart, and a forced leader change. Preserve client observations throughout recovery.
3. Check small histories and run the larger tests through the established checker. Record the sequential model, seed or exact schedule, raw history, and checker settings. Label incomplete or timed-out checks separately.
4. For a rejected history, isolate the conflicting calls and the real-time precedence constraint. For an accepted one, exhibit a legal ordering for a small excerpt.

[Week 49 checklist and deliverables](README.md)
