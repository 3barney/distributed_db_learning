# Explain · Consistency models and CAP

> **Defend from memory.** Which completed operation in your partition history rules out a stale read as linearizable?

- Why did a second replica fail to prevent the stale read? Which guarantee did the service give up to complete the request during the partition?
- State what CAP says under the paper's assumptions. Use the history to distinguish linearizability from weaker ordering or convergence promises.

Complete the [written explanation](../docs/architecture/week27-replica-histories-and-cap.md) using one of your own traces or measurements. Rehearse the argument without notes.
