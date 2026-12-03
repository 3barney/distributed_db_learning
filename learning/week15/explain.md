# Explain · Sparse indexes and Bloom filters

> **Defend from memory.** When your filter says a missing key might be present, what remaining evidence settles the lookup?

Use your implementation and evaluation results to prepare answers. Then work through the questions aloud with your notes closed.

1. Why is a sparse index enough for sorted blocks? Use the key-boundary convention in your own implementation.
2. Why do Bloom filters tend to benefit unsuccessful lookups more than successful ones? Relate the argument to both block-read measurements.
3. What space and read-cost tradeoff did the different bits-per-key settings exhibit?

## Written submission

Document the sparse-index convention, filter and metadata layout, lookup sequence, and the space/read tradeoff. Complete [SSTable block index and Bloom filter](../docs/architecture/week15-sstable-lookup.md).

[Week checklist](README.md)
