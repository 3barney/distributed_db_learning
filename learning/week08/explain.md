# Explain · Disk pages and buffer pools

> **Defend from memory.** What could a warm-cache lookup conceal about a dirty page that later has to be reloaded?

Use your implementation and evaluation results to prepare answers. Then work through the questions aloud with your notes closed.

1. How are a page cache and a B+ tree different? Trace a lookup through both.
2. Why does larger fanout help? Relate page size, record width, capacity, and page visits.
3. What could go wrong if a dirty page is evicted before related recovery information becomes durable? Use one ordering example.

## Written submission

Draw the page layout, define pin and dirty state, trace an eviction, and explain the effect of page size and write ordering. Complete [Paged B+ tree and bounded buffer pool](../docs/architecture/week08-pager-buffer-pool.md).

[Week checklist](README.md)
