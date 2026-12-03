# Read · Disk pages and buffer pools

> **Predict before the reading.** Starting with a cold two-frame cache, what hit sequence do you predict for unpinned page requests A, B, A, C, B under LRU?

## Watch

- Watch the buffer-pool, pinning, and replacement portions of [CMU 15-445, Fall 2025, Lecture 4 · Memory Management](https://www.youtube.com/watch?v=8-2yv4z0VZc). Pause before a victim is chosen; mark which frames are pinned, dirty, and eligible.
- For the page layout, watch the slotted-page portion of [CMU 15-445, Fall 2025, Lecture 3 · Database Storage I](https://www.youtube.com/watch?v=PRLXdIMJhOg). Draw the slot directory after inserting a variable-length record.

## Read

- Read [CMU Memory & Disk Management](https://15445.courses.cs.cmu.edu/fall2025/notes/04-bufferpool.pdf), PDF pp. 1–5. Follow one page from a disk request into a frame, through pin/unpin and possible dirty eviction. Run LRU and Clock on the same short access trace.
- Revisit [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), pp. 497–503, and Comer (1979), journal pp. 127–130. For a 4 KiB page, choose illustrative key and pointer widths, estimate fanout, and translate tree height into a bound on disk reads. [The Ubiquitous B-Tree](https://doi.org/10.1145/356770.356776) · [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)

## Before you code

Sketch a serialized page with its page ID, slot offsets, and payload. Give an access sequence that forces an eviction in your bounded cache. State what must be recoverable before a modified page can safely reach disk.

[Week 8 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
