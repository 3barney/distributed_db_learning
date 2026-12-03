# Code · Hash tables from scratch

> **Trace before building.** A tombstone precedes a live copy of the key being updated. How will your Put decide where to write?

## Starter files

- [Open-addressed table](../../code/internal/algolab/hashtable/table.go) — Implement `New`, `Put`, `Get`, and `Delete`. `Hash` lets your tests force collisions. `Stats` supplies the counts for your load-factor investigation.
- [Hash-table experiments](../../code/internal/algolab/hashtable/table_test.go) — Complete the collision/resize cases, 10,000-sequence reference comparison, and probe-count benchmarks.

1. Implement `Put`, `Get`, and `Delete` on byte-string keys using an open-addressed table. Choose a probe rule and document how you detect a complete traversal. Use the built-in map only as a test oracle.
2. Represent empty, occupied, and deleted slots. Check replacement of an existing key, reinsertion of a deleted key, and lookup across a tombstone.
3. Add resizing and exercise it while both live entries and tombstones are present. Count probes for use in the load-factor experiment.

## Ready to evaluate

Submit the open-addressed byte-key table, resize and deletion tests, map-based randomized checks, and probe-count experiment.

[Evaluation guide](evaluate.md) · [Week checklist](README.md)
