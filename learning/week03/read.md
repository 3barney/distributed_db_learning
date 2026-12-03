# Read · Hash tables from scratch

> **Predict before the reading.** If three byte keys start in the same bucket and the first is deleted, where do you predict a search for the third will stop?

## Watch

- Watch [MIT 6.006, Lecture 4 · Hashing](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/resources/lecture-4-hashing/). Pause at the explanation of chaining and hash families. State which choice is random and which properties of the input remain fixed.

## Read

- In [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), read pp. 275–281 (§11.2), 282–292 (§11.3), and 293–300 (§11.4). Draw a small table and trace the same colliding keys under chaining, linear probing, quadratic probing, and double hashing. [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)
- Read Carter and Wegman (1979), journal pp. 143–146, from the problem statement through the opening results for universal classes. Describe the collision guarantee for two fixed distinct keys and the source of the averaging. [Universal Classes of Hash Functions](https://www.sciencedirect.com/science/article/pii/0022000079900448)

## Before you code

Delete a key from the middle of a probe sequence and search for the next key. Mark where a lookup may stop, where it must continue, and how your Week 3 tests will force that case. Predict which probes will increase as the table fills.

[Week 3 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
