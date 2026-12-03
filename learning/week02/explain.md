# Explain · Arrays, memory layouts, and amortized analysis

> **Defend from memory.** If one append copies a thousand elements, how could the whole sequence of appends still have constant amortized cost?

Use your implementation and evaluation results to prepare answers. Then work through the questions aloud with your notes closed.

1. How can one append take O(n) while appends have amortized O(1) cost? State exactly which sequence of operations you analyzed.
2. Derive the total copying cost for capacity doubling, including a sequence that ends immediately after a resize.
3. Use the address layouts to interpret the traversal result. Which part of that explanation follows from your measurements?

## Written submission

Include both layouts, a capacity trace, and a doubling-cost derivation. Show how a costly individual append fits the amortized bound. Complete [Dynamic array growth and memory layout](../docs/algorithms/week02-array-growth.md).

[Week checklist](README.md)
