# Code · Binary search trees and balancing

> **Trace before building.** In a tree of distinct keys, rotate left at 20, whose right child is 40. What range of keys may the transferred subtree contain?

## Starter files

- [Ordered trees](../../code/internal/algolab/avl/tree.go) — Implement the `OrderedTree` operations on `BST` and `AVL`. Add your nodes, rotation helpers, and height metadata. Use `Check` to validate ordering and stored structure independently.
- [Ordering and height checks](../../code/internal/algolab/avl/tree_test.go) — Complete the mutation and randomized tests. Instrument both trees for the sorted-insert comparison.

1. Implement both a plain BST and an AVL tree. Each needs search, insertion, deletion, and ordered iteration. State your duplicate-key policy.
2. For deletion, exercise nodes with zero, one, and two children. In the AVL implementation, maintain subtree heights through repairs on the path back to the root.
3. Build an invariant check independent of the stored heights. Check the ordering of keys, computed subtree heights, and balance factors after each mutation.

## Ready to evaluate

Submit both tree implementations, ordered iterators, invariant checkers, randomized reference tests, and the sorted-insert experiment.

[Evaluation guide](evaluate.md) · [Week checklist](README.md)
