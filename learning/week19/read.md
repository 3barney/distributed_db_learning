# Read · Recovery and atomic batches

> **Predict before the reading.** If a batch record is cut between two mutations, what recovered state do you predict for keys that have no other writers?

## Watch

Watch the ARIES restart walkthrough. Label the information needed at the start of analysis and redo. Then mark which steps correspond to the recovery responsibilities of your engine. [CMU 15-445, Fall 2025, lecture 22 · Database Recovery](https://www.youtube.com/watch?v=X2jc4qalNy0)

## Read

- Mohan et al., *ARIES* (1992), printed pp. 121–126, covering the end of checkpoint processing and §§6–6.2 on restart, analysis, and redo. Trace how the last complete checkpoint limits the scan and how redo determines whether an update is already present. [ARIES paper](https://www.cs.cmu.edu/~15849g/readings/mohan92.pdf#page=28)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 7, printed pp. 223–232, “The Meaning of ACID” and “Single-Object and Multi-Object Operations.” Write separate definitions of atomicity and durability for one AtlasDB batch. [O’Reilly, chapter 7](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch07.html)

## Apply it to AtlasDB

For a batch that sets two keys, draw a failure before its complete WAL record, after the record is durable, and during a subsequent flush. List the legal recovered pairs. Name the evidence the WAL, manifest, and SSTables provide in each case.

[Week 19 checklist](README.md) · [Reading library](../docs/reading.md)
