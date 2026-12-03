# Read · Bloom filters, bitsets, and probabilistic analysis

> **Predict before the reading.** Holding the number of inserted keys and hashes fixed, what change in false positives do you predict if the bit budget doubles?

## Watch

- Watch the opening Bloom-filter demonstration in [CMU 15-445, Fall 2025, Lecture 9 · Indexes & Filters II](https://www.youtube.com/watch?v=PjST2n7abAY). Pause after two keys are inserted. Before the lookup, mark which bits a third key would inspect.

## Read

- Read Burton Bloom (1970), journal pp. 422–426. Follow the bit-array construction in Method 2. Write down the permitted error and the tradeoff between memory and the fraction of absent keys reported present. [Space/Time Trade-offs in Hash Coding with Allowable Errors](https://crystal.uta.edu/~mcguigan/cse6350/papers/Bloom.pdf)
- Read [CMU Indexes II notes](https://15445.courses.cs.cmu.edu/fall2025/notes/09-indexes2.pdf), PDF pp. 1–2. Write the insertion and lookup rules in your own words, and explain why clearing a shared bit can lose another key. To review the probability notation, use [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), pp. 1184–1187, Appendix C.2. [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)

## Before you code

Define m, n, and k and make a prediction for the false-positive rate at two bit budgets. Describe how double hashing supplies k positions. Keep the predictions and your hand-worked example for the test with 100,000 absent queries.

[Week 9 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
