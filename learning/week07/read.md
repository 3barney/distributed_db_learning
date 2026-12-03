# Read · B-trees and B+ trees

> **Predict before the reading.** With the same key count and occupancy assumption, how do you predict doubling fanout affects a point lookup’s page visits?

## Watch

- Watch [CMU 15-445, Fall 2025, Lecture 8 · Indexes & Filters I](https://www.youtube.com/watch?v=u7ii_Lvm9rM). Use the B+ tree insertion example. Pause before a full leaf splits, draw the split and parent separator, then trace a range scan across leaves.

## Read

- In [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), read pp. 497–512 (chapter 18 introduction and §§18.1–18.2). Draw a node, identify its child pointers, and count page visits for a lookup and a split. [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)
- Read Douglas Comer (1979), journal pp. 123–127 on the basic B-tree and pp. 129–130 on B+ trees, especially Figures 13–14. Mark the key copies used for routing and the keys retained at the leaf level. [The Ubiquitous B-Tree](https://doi.org/10.1145/356770.356776)

## Before you code

Use the same set of keys to show a leaf split that reaches a full parent. Label the new separators, the sequence of linked leaves, and the number of levels. Predict how doubling fanout would change the height bound.

[Week 7 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
