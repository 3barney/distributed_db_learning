# Explain · Planned shard migration

> **Defend from memory.** What does a successful checksum comparison establish before the operator publishes the new epoch?

Use your own traces or measurements to complete [Maintenance-mode shard cutover](../docs/decisions/week43-shard-cutover.md) and support the claims you make.

- Draw the ownership and write-permission timeline across transfer, verification, and epoch activation.
- State the evidence that permits cutover and describe the recovery choices after an interrupted transfer.

## Defend without notes

1. Why would a snapshot taken while writes continue be insufficient on its own for online migration?
2. How would a catch-up log and atomic cutover address writes that arrive after a snapshot?
