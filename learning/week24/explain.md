# Explain · Atomic batches and isolation

> **Defend from memory.** What can one snapshot prove about a two-key batch that separate reads cannot?

- Distinguish atomicity from durability for one batch that is visible before a crash. Explain where isolation and linearizability enter your operation contract.
- Why does this batch API give fewer guarantees than arbitrary multi-statement serializable transactions?

Complete the [written explanation](../docs/architecture/week24-single-node-operation-contracts.md) using one of your own traces or measurements. Rehearse the argument without notes.
