# Read · Linearization points and conditional updates

> **Predict before the reading.** A counter starts at 5. Two workers each expect 5 and propose 6. What pair of CAS results do you predict with no other writes?

## Watch

Watch the register-history examples. Pause on an overlapping read and write and draw both legal orders before the lecturer discusses the outcome. [Martin Kleppmann · Distributed Systems 7.2, Linearizability](https://www.youtube.com/watch?v=noUNH3jDLC0)

## Read

- Herlihy & Wing, “Linearizability” (1990), printed pp. 463–470. Follow the invocation/response examples through §§2.2–2.3. Write the sequential specification and real-time precedence constraint in your own words. [Herlihy and Wing paper](https://cs.brown.edu/~mph/HerlihyW90/p463-herlihy.pdf)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 7, printed pp. 242–245, “Preventing Lost Updates,” and chapter 9, pp. 324–329, through “What Makes a System Linearizable?” Use one CAS attempt to connect the two readings. [O’Reilly, chapter 7](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch07.html) · [O’Reilly, chapter 9](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch09.html)

## Apply it to AtlasDB

Start a key at 0 and draw two overlapping CAS operations that both expect 0, followed by a GET. Enumerate the legal results, place candidate linearization points inside the operation intervals, and explain what a history with two successful CAS returns would imply.

[Week 22 checklist](README.md) · [Reading library](../docs/reading.md)
