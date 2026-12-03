# Explain · B-trees and B+ trees

> **Defend from memory.** Using the separators from your split trace, which child owns a key equal to a separator?

Use your implementation and evaluation results to prepare answers. Then work through the questions aloud with your notes closed.

1. Why does a tree with fanout B need roughly O(log_B n) page visits? State the assumptions about occupancy and page access.
2. Trace an insertion that propagates a split to a parent. Why will an equality lookup still reach the intended leaf?
3. Explain how the cost of a point lookup differs from continuing a scan into adjacent leaves.

## Written submission

Include a split trace, separator convention, occupancy rules, fanout derivation, and point-versus-range access explanation. Complete [B+ tree splits and page visits](../docs/algorithms/week07-bplus-tree.md).

[Week checklist](README.md)
