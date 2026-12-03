# Week 47 tutor · Backup, restore, and data integrity

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 47.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What state does one shard backup claim to capture?
2. How would you recognize the same key with a different value after restoration?
3. Why might two good backups describe different moments?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week47.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which shard produced the first backup image?

### If the learner can defend the first answer

What if two files have the correct checksum but belong to different capture boundaries?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 43 assignment](../week43/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Which checks bound the state transferred during a planned shard move?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Define per-shard capture boundaries.** Which field lets a reader identify how far a restored shard had applied?

- **Verify logical restoration.** How would you prove that an overwritten key survived with the correct version?

- **Check integrity before publishing a restore.** A restored key count matches even though backup bytes changed. What evidence decides whether to accept the copy?

- **Reason about independent capture times.** What history could produce two individually valid shard backups that never coexisted in the live system?

**Integrative problem.** A restore passes all per-shard checks, yet a pair of keys contradicts a client’s cross-shard timeline. How would you use the capture boundaries to explain that result?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
