# Evaluate · Your first persistent database

> **Predict before checking.** For the 10,000-operation model run, what difference between pre-restart and post-restart GETs would falsify your claimed treatment of acknowledged overwrites?

1. Execute 10,000 random operations against a reference map. Restart after every 100 operations and compare visible state after reopening with the acknowledged durable history. Retain the seed.
2. Check that deleted keys never reappear and that overwrites read from the correct record. Corrupt or truncate the final record and verify the documented behavior in each case.
3. Benchmark startup and disk growth as log size and overwrite count vary. Record methodology and results alongside test evidence for the release.

## Evidence to retain

Record the 10,000-operation run with restarts every 100, durable-write and deletion checks, corrupt/truncated-tail outcomes, and release benchmarks. Use the [Week 12 evaluation record](../docs/benchmarks/week12.md).

[Week checklist](README.md)
