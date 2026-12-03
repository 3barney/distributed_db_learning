# Explain · Skip lists and randomized algorithms

> **Defend from memory.** What does one unusually tall skip list tell you about the expected cost across all seeds?

Use your implementation and evaluation results to prepare answers. Then work through the questions aloud with your notes closed.

1. Derive expected O(log n) search under your height-selection rule. Which part of the argument depends on randomness?
2. Construct a valid skip-list shape needing O(n) search and explain how it satisfies the ordering invariant.
3. Which reads and pointer updates would need coordination under concurrent access?

## Written submission

State the ordering invariant, derive expected search cost, give a worst case, and identify what concurrent access would change. Complete [Probabilistic skip-list search](../docs/algorithms/week06-skip-list.md).

[Week checklist](README.md)
