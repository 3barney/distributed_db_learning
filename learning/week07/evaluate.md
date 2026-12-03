# Evaluate · B-trees and B+ trees

> **Predict before checking.** After the first split in your ascending-insert test, what exact sequence do you predict for a scan crossing the new leaf boundary?

1. Insert ascending, descending, and random keys. After every insertion, check sorted leaf order, separator correctness, occupancy, and height.
2. Choose a small page capacity to force both leaf and internal splits. Check all keys against an ordered reference after the root grows.
3. Follow the leaf chain and verify that a scan across split boundaries returns exactly the expected ordered keys. Record heights and representative splits.

## Evidence to retain

Record checks for all three insertion orders, tree heights, and evidence of both leaf and internal splits. Use the [Week 7 evaluation record](../docs/benchmarks/week07.md).

[Week checklist](README.md)
