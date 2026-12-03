# Week 15 tutor · Sparse indexes and Bloom filters

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 15.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What information does a block index store about a table?
2. Where could an absent key fall between two adjacent blocks?
3. How could two readers give identical answers yet perform different amounts of data I/O?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week15.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which actual keys does that first block own?

### If the learner can defend the first answer

With that same separator convention, how should routing behave for a query between the first block’s last key and the next block’s first key?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 9 assignment](../week09/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Without notes, which observations counted as false positives in your Week 9 membership experiment?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Sparse index routing.** Using your separator convention, how does a lookup choose a block when the query equals a separator?

- **Bloom membership.** Which exact observation after reopening an intact table would contradict its filter’s membership guarantee?

- **Exact key checks.** What read result is justified when the filter admits a key but the candidate block contains only its neighbors?

- **Read amplification.** How would you distinguish a useful filter from a warmer cache in a repeated lookup experiment?

**Integrative problem.** An indexed reader sometimes misses a present boundary key when the filter is enabled. Which matched lookups and counters would distinguish filter construction from block routing?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
