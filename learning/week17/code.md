# Code · Flushes and metadata manifests

> **Trace before building.** At which documented persistence boundary can your design first stop relying on the old WAL?

Extend the engine with threshold-triggered rotation, SSTable flushes, a live-file manifest, recovery, and crash tests at publication boundaries.

- Choose the size measure and threshold that make a flush reproducible on a small input.
- Keep an immutable memtable available while the new writable memtable accepts updates. Specify how readers resolve a key present in both.
- Write the table, publish the new live-file set durably, and tie log cleanup to that sequence. Put a controllable interruption point at each transition.

## Starter files

- Use `Table.SizeBytes`, `Options.MemtableBytes`, `DB.RotateMemtable`, and `DB.Flush` for threshold selection, rotation, and flush. Mark persistence transitions with `Options.OnBoundary`. [Memtable](../../code/internal/storage/memtable/memtable.go) · [Engine options](../../code/internal/storage/engine/engine.go) · [Flush entry points](../../code/internal/storage/engine/maintenance.go)
- Implement `Manifest` encoding, loading, and publication to record live SSTables and WALs needed for replay. Exercise the four interruptions in `TestFlushInterruption`. [Manifest](../../code/internal/storage/manifest/manifest.go) · [Crash harness](../../code/testkit/crash/faults.go) · [Engine tests](../../code/internal/storage/engine/engine_test.go)
