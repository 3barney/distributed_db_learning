# Evaluate · Disk pages and buffer pools

> **Predict before checking.** After evicting a modified page and reopening the pager, what byte range or lookup result do you predict should match your pre-eviction observation?

1. Use a deliberately small cache to force clean-page evictions. Compare reloaded pages and lookups against their pre-eviction results.
2. Count hits and lookups for random and sequential access over the same data with a fixed cache capacity. Report the hit rate and starting cache state.
3. For the checkpoint, demonstrate a B+ tree split, justify skip-list ordering, and show how page size affects fanout, height, and I/O cost.

## Evidence to retain

Record the small-cache reload checks and hit rates for random and sequential lookups. Include evidence for the Month 2 checkpoint. Use the [Week 8 evaluation record](../docs/benchmarks/week08.md).

[Week checklist](README.md)
