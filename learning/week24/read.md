# Read · Atomic batches and isolation

> **Predict before the reading.** If a snapshot opens before a batch updates both a and b, which pair do you predict it will read after the writer finishes?

## Watch

Watch CMU’s transaction properties and schedule examples, then revisit the WAL portion of its logging lecture. For one two-key batch, mark the moment of visibility separately from the durability barrier. [CMU 15-445, Fall 2025, lecture 17 · Concurrency Control Theory](https://www.youtube.com/watch?v=tMFAgvDViAI) · [CMU 15-445, Fall 2025, lecture 21 · Database Logging](https://www.youtube.com/watch?v=CedEy54pe3g)

## Read

- Berenson et al., “A Critique of ANSI SQL Isolation Levels,” linked MSR-TR-95-51 PDF, pp. 2–4 and 9. Decode the paper’s history notation, then inspect the read-skew example A5A on PDF p. 9. Write an example where two independent reads straddle an atomic batch. [Technical report](https://arxiv.org/pdf/cs/0701157#page=2)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 7, printed pp. 223–232, focusing on multi-object updates. Distinguish what a concurrent reader can observe from what the database can recover after a crash. [O’Reilly, chapter 7](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch07.html)

## Apply it to AtlasDB

Make a contract table for GET, PUT, CAS, DELETE, and BATCH. Give the expected old/new values for a snapshot spanning a batch and for a reader making two independent GETs. Identify the observation that would establish partial publication or partial recovery.

[Week 24 checklist](README.md) · [Reading library](../docs/reading.md)
