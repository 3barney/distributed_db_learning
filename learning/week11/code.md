# Code · Write-ahead logging and crash consistency

> **Trace before building.** Two complete records share one pending flush. What event in your trace allows each waiting caller to receive a durable acknowledgment?

## Starter files

- [WAL and injectable file](../../code/internal/storage/wal/log.go) — Implement `Open`, `OpenFile`, `Append`, `Flush`, and `Replay`. `ReplayResult` records the valid prefix. `File` lets your test substitute a failing writer or sync barrier.
- [Record codec](../../code/internal/storage/codec/record.go) — Reuse the Week 10 format and its validation when appending and replaying.
- [Crash cases](../../code/internal/storage/wal/log_test.go) — Add a test double for `File` and exercise each write and flush boundary. Compare the recovered prefix with acknowledged records.

1. Build WAL append, flush, and replay operations with record checksums. Specify when an append can be acknowledged as durable.
2. Detect a truncated final record. Define how replay distinguishes a clean end, an incomplete tail, and a checksum failure.
3. Expose controllable failure points in test I/O around the header, payload, checksum, and flush barrier so that the same recovery case can be replayed.

## Ready to evaluate

Submit the WAL append/flush/replay operations, checksum and truncated-tail handling, and deterministic failure-boundary tests.

[Evaluation guide](evaluate.md) · [Week checklist](README.md)
