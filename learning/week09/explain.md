# Explain · Bloom filters, bitsets, and probabilistic analysis

> **Defend from memory.** Why might clearing one bit for a deleted key change the answer for another inserted key?

Use your implementation and evaluation results to prepare answers. Then work through the questions aloud with your notes closed.

1. Why must a conventional Bloom filter avoid false negatives for inserted keys? State the update and query assumptions.
2. Why can clearing bits on deletion hide another inserted key? Demonstrate with a small example.
3. Which aspects of the predicted false-positive probability depend on the assumptions you made about the hashes?

## Written submission

State the membership guarantee, derive or motivate the rate estimate, and trace a deletion that would violate membership. Complete [Bloom filter membership and error probability](../docs/algorithms/week09-bloom-filter.md).

[Week checklist](README.md)
