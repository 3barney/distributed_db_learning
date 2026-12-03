# Read · Your first persistent database

> **Predict before the reading.** After 500 overwrites of one fixed-width value, what do you predict about live-key count versus log size?

## Watch

- Watch the log-structured storage portion of [CMU 15-445, Fall 2025, Lecture 5 · Database Storage II](https://www.youtube.com/watch?v=2_sTdS4h-bY). On paper, append a PUT, an overwrite, and a DELETE. Mark the offset the in-memory index should hold after each operation.

## Read

- Revisit [OSTEP v1.10, “Interlude: Files and Directories”](https://pages.cs.wisc.edu/~remzi/OSTEP/file-intro.pdf), chapter 39, chapter-PDF pp. 11–13. Apply its synchronization example to your v0.1 acknowledgment rule. Identify the last point where a process crash can leave an incomplete tail.
- Read your [Week 10 record format](../docs/architecture/week10-record-format.md), [Week 11 WAL recovery design](../docs/architecture/week11-wal-recovery.md), and [Week 3 hash-table guide](../week03/code.md). Match each record field and replay decision to the index mutation it requires. Revisit the [page-backed B+ tree exercise](../week08/code.md) for the design comparison.

## Before you code

Build a replay table with offset, record type, key, and resulting index entry. Add a truncated tail and restart from an empty index. Predict startup work and file growth under repeated overwrites, then carry the table into the v0.1 design and recovery tests.

[Week 12 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
