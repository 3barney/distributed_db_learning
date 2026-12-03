# Explain · Recovery and atomic batches

> **Defend from memory.** A batch was being appended when the engine stopped. What evidence lets recovery publish all its mutations together?

- Which durable structure identifies the live table set, and which supplies writes that still require replay?
- Use a specific batch to show why the replacement manifest must survive restart before deleting the files it supersedes.

Complete the [written explanation](../docs/architecture/week19-recovery-and-atomic-batches.md) using one of your own traces or measurements. Rehearse the argument without notes.
