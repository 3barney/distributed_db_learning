# Code · Bloom filters, bitsets, and probabilistic analysis

> **Trace before building.** Two keys share one bit but have different remaining positions. What bit pattern should your Add and query operations leave after both are inserted?

## Starter files

- [Bloom filter](../../code/internal/algolab/bloom/filter.go) — Complete `New`, `Add`, `MayContain`, `MarshalBinary`, and `UnmarshalBinary`. Carry the configuration required to interpret the bits through a round trip.
- [Membership and false-positive checks](../../code/internal/algolab/bloom/filter_test.go) — Add shared-bit and serialization cases, then compare predicted and observed rates with disjoint 100,000-key sets.

1. Implement a bit-array Bloom filter with configurable bit count and hash count. Define how positions are derived and how membership results should be interpreted.
2. Serialize and deserialize the filter, preserving all information needed to query it correctly after loading.
3. Add tests for shared bit positions and for membership before and after serialization. Use disjoint present and absent sets for the probability experiment.

## Ready to evaluate

Submit the configurable filter, serialization round-trip tests, and the present/absent query experiment.

[Evaluation guide](evaluate.md) · [Week checklist](README.md)
