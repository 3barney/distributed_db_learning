# Explain · Persistent Raft state

> **Defend from memory.** What failure could make a restarted voter grant a second vote in the same term?

- Which fields must survive a crash, and which RPC responses depend on them?
- Draw the two elections an incorrectly forgotten vote might enable. Why is persisting the vote only after replying insufficient?

Complete the [written explanation](../docs/architecture/week32-raft-persistence-ordering.md) using one of your own traces or measurements. Rehearse the argument without notes.
