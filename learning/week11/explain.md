# Explain · Write-ahead logging and crash consistency

> **Defend from memory.** At what point in your write trace can the caller rely on a successful reply after a restart?

Use your implementation and evaluation results to prepare answers. Then work through the questions aloud with your notes closed.

1. What does a successful `fsync` let your implementation promise, and which assumptions concern the OS or storage hardware?
2. Why must a durable acknowledgment follow its required barrier? Show a failure trace where reversing those events breaks the promise.
3. How do checksums and tail detection guide redo during replay?

## Written submission

Draw the persistence and acknowledgment sequence, state the failure assumptions, and document replay rules for a clean log and partial tail. Complete [WAL durability and replay](../docs/architecture/week11-wal-recovery.md).

[Week checklist](README.md)
