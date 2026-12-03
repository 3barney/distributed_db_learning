# Week 16 tutor · Multi-table reads and merge iterators

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 16.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What fact makes two iterators suitable for an ordered merge?
2. What does a tombstone hide in a multi-file lookup?
3. Why might GET look correct even when a merge scan emits one extra row?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week16.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which source still points at k immediately after you advance only the newer source?

### If the learner can defend the first answer

What changes if a third source has an even newer PUT for k and is exhausted immediately after it?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 5 assignment](../week05/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

What did the heap represent immediately before choosing the next record in your Week 5 K-way merge?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Version resolution.** Two files holding k have sequence numbers 41 and 17. Which evidence determines the current entry if file listing order changes?

- **Merge cursor progress.** After emitting one key present in three sources, which cursor positions would you inspect before the next emission?

- **Deletion and reinsertion.** How should a scan treat a deletion at 5 followed by a PUT at 8 for the same key?

- **Independent reference check.** Which assertion could catch a scan that emits the right values but repeats one key?

**Integrative problem.** GET reports a deleted key absent while SCAN returns its old value from a lower table. Which trace from the heap would distinguish version choice from cursor advancement?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
