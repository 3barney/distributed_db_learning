# Read · Performance engineering

> **Predict before the reading.** Which workload do you expect to react most strongly to changing the SSTable block size?

## Watch

Watch the **USE method** and **workload characterization** portions of Brendan Gregg’s **Performance Analysis Methodology** (USENIX LISA 2012). Choose one resource and identify an observable sign of utilization, saturation, or errors that would test a bottleneck hypothesis. [Individual talk](https://www.youtube.com/watch?v=abLan0aXJkw)

## Read

- Read the beginning of §2 of O’Neil et al.’s *LSM-tree* paper. Use its two-component example to trace when a logical update consumes memory and when disk traffic occurs. [LSM-tree, PDF pp. 4–7](https://www.cs.umb.edu/~poneil/lsmtree.pdf#page=4)
- Read *Bigtable* §7, the setup and single-tablet-server benchmarks. Record the workloads, units, and controlled conditions before interpreting the results. [Bigtable, PDF pp. 8–10](https://www.usenix.org/legacy/events/osdi06/tech/chang/chang.pdf#page=8)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 3, **printed pp. 83–85**, “Comparing B-Trees and LSM-Trees”. List one measured cost likely to rise when compaction competes with foreground traffic. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)

## Apply it to AtlasDB

For read-heavy, write-heavy, mixed, and scan-heavy runs, predict one bottleneck and name the counter or profile that could contradict you. Choose one tuning variable for the next experiment. Keep the other settings fixed and plan at least five repetitions.

[Week 46 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
