# Read · Skip lists and randomized algorithms

> **Predict before the reading.** With promotion probability one half and 1,024 inserted keys, what population do you predict two promotions above the base level?

## Watch

- Watch [MIT 6.046J, Lecture 7 · Randomization: Skip Lists](https://ocw.mit.edu/courses/6-046j-design-and-analysis-of-algorithms-spring-2015/resources/lecture-7-randomization-skip-lists/). Stop at a search path. Trace it forward on your own diagram, then backward for the expected-cost argument.

## Read

- Read William Pugh (1990), journal pp. 668–674. Use pp. 668–670 to trace search, insertion, and deletion, then pp. 671–674 to identify the assumptions behind expected search cost. [Skip Lists: A Probabilistic Alternative to Balanced Trees](https://doi.org/10.1145/78973.78977)
- For the height calculation, read the geometric-distribution discussion beginning on pp. 1196–1198 of [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), Appendix C.4. For promotion probability one half, calculate the expected number of nodes reaching each of the first four levels. [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)

## Before you code

Draw a lower-bound lookup for an absent key, predict the per-level counts in a 1,024-node list, and describe a legal layout with a linear search path. Keep the predictions for the 100-seed experiment and the comparison with AVL.

[Week 6 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
