# Read · Correctness testing

> **Predict before the reading.** What verdict do you predict for a read that starts after a successful write and returns the old value, with no other writes?

## Watch

Watch Martin Kleppmann’s **Distributed Systems 7.2: Linearizability**. Pause on the operation-history diagrams. Mark one real-time ordering constraint and one pair of operations that may be reordered. [Individual lecture](https://www.youtube.com/watch?v=noUNH3jDLC0)

## Read

- Read the introduction and §3.2 of Kingsbury and Alvaro’s *Elle*. Use the definitions of observations and interpretations to distinguish a client-visible event from an inferred dependency. [Elle, PDF pp. 1–2](https://www.vldb.org/pvldb/vol14/p268-alvaro.pdf#page=1) · [Elle, PDF pp. 4–6](https://www.vldb.org/pvldb/vol14/p268-alvaro.pdf#page=4)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 9, **printed pp. 324–329**, “Linearizability” and “What Makes a System Linearizable?”. Identify when a legal single-key history can place an operation between invocation and completion. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch09.html)

## Apply it to AtlasDB

Draw two histories using the same PUT and GET: one where the calls overlap and one where the GET starts after the PUT succeeds. Predict the permitted values in each. Use the Week 27 stale-read history to construct a case your checker should reject. [Week 27 evidence](../docs/benchmarks/week27.md)

[Week 49 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
