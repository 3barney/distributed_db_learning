# Week 13 tutor · LSM-tree theory and memtables

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 13.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What does a point lookup ask for?
2. After writing q twice, what should a user reading q observe?
3. What evidence would convince you that a memtable can be flushed without reviving a deleted key?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week13.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

What would the iterator return for a key that was never inserted?

### If the learner can defend the first answer

What should the source expose after a newer PUT follows that deletion?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 6 assignment](../week06/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Without notes, how would you start an ordered scan in your Week 6 skip list?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Ordered insertion.** What sequence must the bottom-level iterator visit after inserting d, a, c, and b in that order?

- **Point visibility.** Which observation distinguishes a live empty value from a deleted key?

- **Tombstone propagation.** How could a flush lose a deletion even when its user-facing scan looks correct?

- **Prototype comparison.** Which timing boundary would let you compare skip-list and AVL writes on the same repeated-key workload?

**Integrative problem.** Your point-read tests pass but a deleted key reappears after copying the table’s entries. Which two observations would localize the discrepancy?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
