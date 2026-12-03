# Explain · Linearization points and conditional updates

> **Defend from memory.** Which event in one failed compare-and-swap fixes the result the caller receives?

- Where is the linearization point for a successful CAS and for a mismatch? Justify both using a real history.
- What incorrect history can arise if the comparison and update are separately locked? Which guarantee does your design rely on?

Complete the [written explanation](../docs/architecture/week22-cas-linearization.md) using one of your own traces or measurements. Rehearse the argument without notes.
