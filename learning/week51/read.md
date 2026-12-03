# Read · Architecture and tradeoff defense

> **Predict before the reading.** Which assumption from the Spanner presentation would change one of your own decision records?

## Watch

Watch **Spanner: Google’s Globally-Distributed Database**, Google’s OSDI 2012 presentation. Focus on the spanserver diagram and the clock-uncertainty discussion. Write down one guarantee that depends on a mechanism outside AtlasDB’s design. [Individual presentation](https://www.youtube.com/watch?v=C75kpQszAjs)

## Read

- For the storage decision, review §2 of *LSM-tree* and §5.3 of *Bigtable*. Draw the write path described in each excerpt. Mark how each design organizes updates in memory and on disk. [LSM-tree, PDF pp. 4–7](https://www.cs.umb.edu/~poneil/lsmtree.pdf#page=4) · [Bigtable, PDF p. 6](https://www.usenix.org/legacy/events/osdi06/tech/chang/chang.pdf#page=6)
- For the replication decision, compare *Raft* §5.3 with the operation coordinator in *Dynamo* §4.5. Mark the condition each system uses to respond to a client. [Raft, PDF pp. 6–8](https://raft.github.io/raft.pdf#page=6) · [Dynamo, PDF pp. 7–8](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf#page=7)
- For the global deployment question, examine *Spanner* Figure 2 and §3 on TrueTime. State which timing assumption changes the design discussion. [Spanner, PDF pp. 2–3](https://www.usenix.org/system/files/conference/osdi12/osdi12-final-16.pdf#page=2) · [Spanner, PDF pp. 5–6](https://www.usenix.org/system/files/conference/osdi12/osdi12-final-16.pdf#page=5)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 3, **printed pp. 83–85**, “Comparing B-Trees and LSM-Trees”. Choose one claim from this comparison that your own B+ tree and LSM measurements can test. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)

## Apply it to AtlasDB

Prepare four decision notes: LSM versus B+ tree, Raft versus asynchronous replication, hash versus range sharding, and the behavior of a partitioned cluster. For each, cite one page or figure and one AtlasDB measurement or history. [Week 51 decision records](../docs/decisions/week51-architecture-decisions.md)

[Week 51 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
