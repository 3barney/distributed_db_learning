# Week 8 tutor · Disk pages and buffer pools

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 8.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What is the difference between a page ID and a cache frame?
2. What could a caller observe if a pinned frame were reused while still referenced?
3. How would you distinguish a wrong root on disk from a cache hit that hid the mistake before restart?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week08.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which frame could the cache safely remove while A’s caller still holds it?

### If the learner can defend the first answer

If writing B fails, what may the cache safely claim about the availability of that frame?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 7 assignment](../week07/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

What property of the leaf links lets a B+ tree scan continue across a split?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Page format and addressing.** Given a page ID from a parent, how would your pager locate and validate the intended 4 KiB region?

- **Pinning and eviction.** What should a request for another page do under your contract when all frames are pinned?

- **Dirty-page writeback.** What sequence would expose a dirty page that appeared correct in memory but lost a change after eviction?

- **Paged tree reopening.** How does a fresh tree instance discover the correct root after a split changed its page ID?

- **Cache measurements and fanout.** Why might two lookup traces with identical tree heights have different numbers of physical page reads?

**Integrative problem.** A lookup succeeds after a root split and fails only on a cold reopen. How would you trace the root ID and page contents to distinguish a caching problem from a persistence error?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
