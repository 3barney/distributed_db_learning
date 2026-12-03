# Read · Binary search trees and balancing

> **Predict before the reading.** Using six increasing keys, what shape do you predict for the plain BST before you read about rotations?

## Watch

- Watch [MIT 6.006, Lecture 7 · Binary Trees, Part 2: AVL](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/resources/lecture-7-binary-trees-part-2-avl/). Pause at a single rotation and a double rotation. Redraw both, label subtree heights, and check the in-order sequence after each repair.
- Watch the opening tree-index discussion in [CMU 15-445, Fall 2025, Lecture 8 · Indexes & Filters I](https://www.youtube.com/watch?v=u7ii_Lvm9rM). Identify a lookup property shared with a BST and one assumption that changes when nodes occupy pages.

## Read

- In [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), read pp. 312–325 (§§12.1–12.3) on ordered traversal, search, insertion, and deletion, then pp. 335–337 (§13.2) on rotations. Apply the rotation diagrams to your AVL examples; the AVL balance rule comes from the MIT lecture. [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)

## Before you code

Trace sorted and mixed insert orders on the same keys. Record height, search comparisons, and maximum recursive depth for each. Write a recurrence for the minimum nodes at a given AVL height to support your Week 4 complexity argument.

[Week 4 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
