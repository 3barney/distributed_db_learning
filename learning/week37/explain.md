# Explain · Raft fault-injection campaign

> **Defend from memory.** Which event in your saved seed would have made a stalled run a safety failure?

Use your own traces or measurements to complete [Raft safety properties](../docs/algorithms/week37-raft-safety.md) and support the claims you make.

- Define each of the four properties and the observations needed to check it.
- Annotate a trace at a decision point and distinguish a safety failure from a temporary loss of progress.

## Defend without notes

1. What is the first event that proves a safety property was violated?
2. Under which network and quorum conditions does a lack of progress have a different explanation?
