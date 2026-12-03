# Code · Compaction algorithms

> **Trace before building.** What evidence would let your compactor discard a tombstone for k if an unselected deeper file spans k?

Implement simplified leveled compaction with overlap selection, version resolution, safe tombstone handling, and obsolete-file management.

- Describe how the level and key ranges determine the input files, including overlapping files from the output level.
- Use the earlier merge iterator to resolve duplicates. Work through a tombstone whose older value still exists outside the inputs before setting a removal rule.
- Install outputs through the live-file metadata, then handle the input files that became obsolete.

## Starter files

- Implement `Select` and `RetainVersions` for overlapping files and safe tombstone handling. Use `DB.Compact` to write replacements, publish the new manifest, and retire obsolete inputs. Until Week 23, the oldest-snapshot argument can be nil. [Compaction plan](../../code/internal/storage/compaction/plan.go) · [Engine maintenance](../../code/internal/storage/engine/maintenance.go) · [Manifest](../../code/internal/storage/manifest/manifest.go)
- Complete `TestCompactionRetention` and `BenchmarkCompactionAmplification` with the hot-key update workload and an older value outside the compaction inputs. [Compaction checks](../../code/internal/storage/engine/engine_test.go)
