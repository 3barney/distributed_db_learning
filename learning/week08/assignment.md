# Week 8 assignment · Disk pages and buffer pools

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read about fixed-size and slotted pages. Draw a page layout with identifiers, lengths, and offsets.
- **Day 2 · 2h** — Trace pin counts, dirty state, replacement, and a reload under LRU and Clock.
- **Day 3 · 2h** — Implement a pager for 4 KiB pages and a bounded LRU page cache.
- **Day 4 · 2h** — Adapt the B+ tree to the pager and exercise lookups and splits across page boundaries.
- **Day 5 · 2h** — Force clean-page eviction and reload. Check that reloaded pages still produce the correct keys.
- **Day 6 · 2h** — Measure hit rates on random and sequential lookups with a small cache.
- **Day 7 · 1h** — Complete the Month 2 checkpoint and explain dirty eviction and recovery ordering.

</details>

## Reading and preparation

### Watch

- [ ] Watch the buffer-pool, pinning, and replacement portions of [CMU 15-445, Fall 2025, Lecture 4 · Memory Management](https://www.youtube.com/watch?v=8-2yv4z0VZc). Pause before a victim is chosen; mark which frames are pinned, dirty, and eligible.

  **My notes or work** — _Write here or link to the requested work._

- [ ] For the page layout, watch the slotted-page portion of [CMU 15-445, Fall 2025, Lecture 3 · Database Storage I](https://www.youtube.com/watch?v=PRLXdIMJhOg). Draw the slot directory after inserting a variable-length record.

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Read [CMU Memory & Disk Management](https://15445.courses.cs.cmu.edu/fall2025/notes/04-bufferpool.pdf), PDF pp. 1–5. Follow one page from a disk request into a frame, through pin/unpin and possible dirty eviction. Run LRU and Clock on the same short access trace.

  **My notes or work** — _Write here or link to the requested work._

- [ ] Revisit [CLRS, *Introduction to Algorithms*, 4th ed. (2022)](https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/), pp. 497–503, and Comer (1979), journal pp. 127–130. For a 4 KiB page, choose illustrative key and pointer widths, estimate fanout, and translate tree height into a bound on disk reads. [The Ubiquitous B-Tree](https://doi.org/10.1145/356770.356776) · [Publisher’s page guide](https://mitp-content-server.mit.edu/books/content/sectbyfn/books_pres_0/11599/4e_toc.pdf)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Sketch a serialized page with its page ID, slot offsets, and payload. Give an access sequence that forces an eviction in your bounded cache. State what must be recoverable before a modified page can safely reach disk.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Implement a pager using 4 KiB pages. Define the binary layout used by the B+ tree and how logical page IDs map to physical locations.

- [ ] Build a bounded LRU page cache and specify pin/unpin and dirty-page behavior. Exercise the case where the desired page is already cached.

- [ ] Adapt the Week 7 B+ tree prototype to the pager. Test paths spanning multiple pages, including lookup after a split.

### Starter files and interfaces

- [ ] [Pager and buffer pool](../../code/internal/algolab/bptree/pager.go) — Implement the 4 KiB `Pager`, `BufferPool`, and cache statistics. Use `NewPaged`, `OpenPaged`, and `RootPage` to preserve access to the root across splits and reopening.
- [ ] [Shared tree operations](../../code/internal/algolab/bptree/tree.go) — Adapt Week 7 point operations, checks, and scans to work with pinned pages.
- [ ] [Eviction and lookup checks](../../code/internal/algolab/bptree/pager_test.go) — Exercise clean eviction and reload, pinned and dirty pages, split lookups, and random versus sequential hit rates.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 8 evaluation record](../docs/benchmarks/week08.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Use a deliberately small cache to force clean-page evictions. Compare reloaded pages and lookups against their pre-eviction results.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Count hits and lookups for random and sequential access over the same data with a fixed cache capacity. Report the hit rate and starting cache state.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] For the checkpoint, demonstrate a B+ tree split, justify skip-list ordering, and show how page size affects fanout, height, and I/O cost.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

Prepare each answer using your implementation and results, then rehearse with your notes closed.

- [ ] How are a page cache and a B+ tree different? Trace a lookup through both.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Why does larger fanout help? Relate page size, record width, capacity, and page visits.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] What could go wrong if a dirty page is evicted before related recovery information becomes durable? Use one ordering example.

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Submit the 4 KiB pager, bounded LRU cache, pager-backed B+ tree prototype, eviction/reload tests, and hit-rate comparison.

- [ ] [Paged B+ tree and bounded buffer pool](../docs/architecture/week08-pager-buffer-pool.md) — Draw the page layout, define pin and dirty state, trace an eviction, and explain the effect of page size and write ordering.

- [ ] [Week 8 evaluation record](../docs/benchmarks/week08.md) — Record the small-cache reload checks and hit rates for random and sequential lookups. Include evidence for the Month 2 checkpoint.

## Month 2 checkpoint · Data structures II

- [ ] Demonstrate a B+ tree split, prove the skip-list ordering invariant, and explain how page size changes tree height and I/O cost.

**Demonstration and critical checks** — _Link to the results that satisfy this checkpoint and identify any outstanding check._

The [assessment rubric](../docs/milestones.md#what-to-score) requires at least 80/100 and passing results on every critical correctness test.

## Tutor record

[Week 8 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Page format and addressing | Unassessed | | |
| Pinning and eviction | Unassessed | | |
| Dirty-page writeback | Unassessed | | |
| Paged tree reopening | Unassessed | | |
| Cache measurements and fanout | Unassessed | | |

### Evidence log

Add a row for each diagnostic, practice attempt, independent check, or later recall. Mark any help used. Record the prediction before the run and the observed result afterward. For oral checks, quote or summarize the reasoning the learner actually gave.

| ID and date | Skill and check type | Prompt or prediction | Observed answer, output, or link | Help used | Verdict or level change |
| --- | --- | --- | --- | --- | --- |
| | | | | | |

### Session handoff

| Field | Saved state |
| --- | --- |
| Session date, stage, and chosen target | |
| Current focus and material covered | |
| Latest answer and associated evidence ID | |
| Exact pending question and answer status | |
| Observed misconception or missing evidence | |
| Next action or later recall | |

### Assessment outcome

**Integrative problem and verdict** — _Link to the evidence log and record the result._

**Deliverables and critical checks** — _Point to the submitted artifacts and any outstanding check._

**Skills to revisit** — _Name the weakest area supported by the evidence and when to check it again._

## Submit for review

**Open items or feedback requested** — _Name a question or unfinished item, if any._

When ready, ask me to review your submission by sending “Review `learning/week08/assignment.md` and the linked work.”
