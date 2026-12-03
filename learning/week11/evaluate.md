# Evaluate · Write-ahead logging and crash consistency

> **Predict before checking.** If the injected file fails during B’s checksum after a durable A, what do you predict a fresh replay will expose under your tail policy?

1. Inject failures after header writes, payload writes, checksum writes, and immediately before and after flush completion. Reopen a fresh instance for each case.
2. Track acknowledged durable records separately from unacknowledged records. Verify that all acknowledged records survive according to the failure model and that incomplete records are never applied.
3. Record the injected position, acknowledgment status, expected recovery behavior, and replayed records. State the limitations of a process-restart test for power-failure claims.

## Evidence to retain

Give a failure matrix spanning header, payload, checksum, and flush boundaries. Show that durable acknowledgments survive and incomplete records are never applied. Use the [Week 11 evaluation record](../docs/benchmarks/week11.md).

[Week checklist](README.md)
