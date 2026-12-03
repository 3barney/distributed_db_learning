# Evaluate · Bloom filters, bitsets, and probabilistic analysis

> **Predict before checking.** Across the same 100,000 disjoint absent queries, what change in individual answers do you predict after serializing and reloading your filter?

1. Insert 100,000 distinct keys, confirm each tests present, then query 100,000 known absent keys. Count false positives over absent queries and check for false negatives among inserted keys.
2. Compare each observed false-positive rate with `p ≈ (1 − exp(−kn/m))^k`, where m is bits, n is inserted elements, and k is hash count. Record the input and parameters for each run.
3. Repeat the membership checks after a serialization round trip. Investigate differences between predicted and observed rates using the hashing and workload assumptions.

## Evidence to retain

List m, n, and k, false negatives on the inserted set, and observed and predicted false-positive rates on the 100,000 absent queries. Use the [Week 9 evaluation record](../docs/benchmarks/week09.md).

[Week checklist](README.md)
