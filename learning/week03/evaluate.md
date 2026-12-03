# Evaluate · Hash tables from scratch

> **Predict before checking.** Across the assigned 0.5, 0.7 and 0.9 live load factors, what trend do you predict in mean probes per unsuccessful lookup under the same key distribution and tombstone policy?

1. Generate 10,000 random operation sequences and compare outcomes with a Go map. Record the seed and shortest known failing sequence when a mismatch appears.
2. Force several distinct keys onto one initial bucket. Delete the first colliding key, look up the others, reinsert, and repeat around a resize.
3. At load factors 0.5, 0.7, and 0.9, measure probes for hits and misses. Record live-entry and tombstone counts so the results can be interpreted.

## Evidence to retain

Report the 10,000 sequences, forced-collision cases, and hit/miss probes at each assigned load factor. Use the [Week 3 evaluation record](../docs/benchmarks/week03.md).

[Week checklist](README.md)
