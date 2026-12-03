# Code · Disk pages and buffer pools

> **Trace before building.** With two frames, A pinned and B dirty but unpinned, what must happen before a request for C can reuse B’s frame?

## Starter files

- [Pager and buffer pool](../../code/internal/algolab/bptree/pager.go) — Implement the 4 KiB `Pager`, `BufferPool`, and cache statistics. Use `NewPaged`, `OpenPaged`, and `RootPage` to preserve access to the root across splits and reopening.
- [Shared tree operations](../../code/internal/algolab/bptree/tree.go) — Adapt Week 7 point operations, checks, and scans to work with pinned pages.
- [Eviction and lookup checks](../../code/internal/algolab/bptree/pager_test.go) — Exercise clean eviction and reload, pinned and dirty pages, split lookups, and random versus sequential hit rates.

1. Implement a pager using 4 KiB pages. Define the binary layout used by the B+ tree and how logical page IDs map to physical locations.
2. Build a bounded LRU page cache and specify pin/unpin and dirty-page behavior. Exercise the case where the desired page is already cached.
3. Adapt the Week 7 B+ tree prototype to the pager. Test paths spanning multiple pages, including lookup after a split.

## Ready to evaluate

Submit the 4 KiB pager, bounded LRU cache, pager-backed B+ tree prototype, eviction/reload tests, and hit-rate comparison.

[Evaluation guide](evaluate.md) · [Week checklist](README.md)
