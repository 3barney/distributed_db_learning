# Evaluate · Compaction algorithms

> **Predict before checking.** Which GET and scan observations do you predict for a tombstoned key with an older value in an unselected deeper file after compaction?

- Apply 100,000 updates to a smaller set of keys. Record key count, operation mix, and logical state before and after compaction.
- Compare reads and scans against the expected latest versions. Include a deletion that covers a value in a deeper file.
- Report live logical bytes and total disk bytes. Define what you counted as physical bytes written per logical byte and files or blocks consulted per logical read.

Use the [Week 18 evidence sheet](../docs/benchmarks/week18.md) to record the cases, observations, and conclusions.
