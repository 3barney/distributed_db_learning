# Explain · Replicated state machines and Raft theory

> **Defend from memory.** Which extra condition beyond quorum overlap protects the committed prefix in your leader-change trace?

- How does a majority intersect a prior majority, and which Raft rules are needed to prevent two independently committed histories?
- What mistake could an old message cause without term information? Which state fields should change when a higher term is observed?

Complete the [written explanation](../docs/architecture/week29-raft-state-and-invariants.md) using one of your own traces or measurements. Rehearse the argument without notes.
