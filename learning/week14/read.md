# Read · SSTable construction

> **Predict before the reading.** If one key gains five bytes, which later offsets in a packed table do you predict will move?

## Watch

Watch the log-structured storage segment. Pause at the first memtable flush and label the key order in the resulting file. [CMU 15-445, Fall 2025, lecture 5 · Database Storage II](https://www.youtube.com/watch?v=2_sTdS4h-bY)

## Read

- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 3, printed pp. 76–79, through the end of “SSTables and LSM-Trees.” Draw the ordering constraint on each run and describe what immutability buys the reader. [O’Reilly, chapter 3](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)
- Chang et al., *Bigtable* (OSDI 2006), PDF pp. 3–4 on the SSTable format and p. 6, §5.3 on tablet serving. Trace opening an SSTable and fetching a value. Mark which metadata is read at open and which block is read on demand. [Bigtable paper](https://www.usenix.org/legacy/event/osdi06/tech/chang/chang.pdf#page=3)

## Apply it to AtlasDB

Draw your proposed two-block SSTable, including each record’s length, checksum coverage, and footer offsets. Trace the last key in the first block and the first key in the second. Identify which steps would still work before you add a sparse index in Week 15.

[Week 14 checklist](README.md) · [Reading library](../docs/reading.md)
