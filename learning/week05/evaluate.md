# Evaluate · Heaps, priority queues, and external sorting

> **Predict before checking.** Using the actual sizes of the initial runs and chosen fan-in, how many merge passes do you predict your recorded 100 MB run will take?

1. Sort a 100 MB file under the stated smaller memory budget. Record the file size, budget, run sizes, merge fan-in, and number of passes.
2. Measure bytes read, bytes written, temporary files, and elapsed time. State how the counters treat intermediate files.
3. Verify the result is ordered and contains every input record with its original multiplicity. Use a small reference sort to check duplicates and uneven run lengths.

## Evidence to retain

Report the 100 MB experiment, memory budget, bytes read and written, temporary-file count, elapsed time, and output checks. Use the [Week 5 evaluation record](../docs/benchmarks/week05.md).

[Week checklist](README.md)
