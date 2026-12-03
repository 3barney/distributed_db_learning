# Explain · Performance engineering

> **Defend from memory.** How would you defend a tuning claim if the fastest baseline run beats the median tuned run?

Use your own traces or measurements to complete [Workload and tuning decision](../docs/decisions/week46-engine-tuning.md) and support the claims you make.

- Define each workload, the baseline, the parameter change, and the predicted effect.
- Cite the repeated measurements and CPU or memory profile behind the proposed tuning decision.

## Defend without notes

1. What result led you to the bottleneck and which competing explanation did you check?
2. How would you tell whether a tuning change removed work or moved it to another component?
