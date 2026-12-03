# Code · Your first persistent database

> **Trace before building.** Given valid records PUT A=x, PUT A=y, DELETE A, PUT B=z, which index entries should a cold restart reconstruct?

## Starter files

- [v0.1 append-only database](../../code/internal/storage/appendkv/db.go) — Wire `DB` to your Week 3 hash table and Week 11 WAL. Implement `Open`, `Get`, `Put`, `Delete`, and `Close`, then use `Run` to handle the four local commands.
- [Local executable](../../code/cmd/atlasctl/main.go) — Connect `main` to `appendkv.Run`. Once implemented, build the v0.1 executable from `code/` with `go build -o atlasdb-v0.1 ./cmd/atlasctl`.
- [Release checks and benchmark](../../code/internal/storage/appendkv/db_test.go) — Complete the reference workload with periodic restarts, damaged-tail cases, and startup and disk-growth measurements.

1. Build the `atlasdb-v0.1` executable. Provide `PUT key value`, `GET key`, `DELETE key`, and `RESTART` over append-only storage with a single writer.
2. Index the latest relevant record offset for each key. On restart, reconstruct the index from the log, accounting for replacements and deletion records.
3. Use your existing record format and checksum/tail policy. Finalize a version-appropriate record-format specification and align recovery tests with the stated behavior.

## Ready to evaluate

For milestone 1, produce the `atlasdb-v0.1` executable, reference-model and restart tests, corruption tests, and benchmarks.

[Evaluation guide](evaluate.md) · [Week checklist](README.md)
