# Read · Arrays, memory layouts, and amortized analysis

> **Predict before the reading.** An empty vector starts at capacity one and doubles when full. Which append do you predict will first copy more than two existing elements?

## Watch

- Watch [MIT 6.006, Lecture 2 · Data Structures and Dynamic Arrays](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/resources/lecture-2-data-structures-and-dynamic-arrays/). Pause at a resize. Predict the next capacity and the number of elements copied on the following append.

## Read

- In [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), read pp. 252–264 (§§10.1–10.2), 449–452 (§16.1), and 456–464 (§16.3 and the start of §16.4). Draw the same five elements in an array and a linked list, then account for doubling with both the aggregate and potential methods. [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)
- Read [OSTEP v1.10, “The Abstraction: Address Spaces”](https://pages.cs.wisc.edu/~remzi/OSTEP/vm-intro.pdf), chapter 13, chapter-PDF pp. 1–5. Label code, stack, and heap on a process diagram. Place the backing array and a chain of allocated nodes in the diagram; distinguish a virtual address from a claim about physical placement.

## Before you code

Make a table of length, capacity, copies on this append, and cumulative copies through two resizes. Predict which representation will traverse faster and name a Week 2 measurement that can test your prediction.

[Week 2 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
