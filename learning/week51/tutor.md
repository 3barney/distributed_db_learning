# Week 51 tutor · Architecture and tradeoff defense

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 51.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. Which component owns the first routing decision?
2. What does your Raft majority provide to a caller during a partition?
3. Which measured cost might overturn your LSM versus B+ tree choice?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week51.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which component sends the first request on that trace?

### If the learner can defend the first answer

Which caller-visible outcome would reveal that the documented boundary is wrong?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 39 assignment](../week39/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

What did the remapping experiment establish about key movement under your chosen partitioning scheme?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Trace interface ownership and recovery.** At which boundary can a caller learn that its conditional update actually succeeded?

- **Defend storage and replication choices.** Which earlier measurement or history most weakens an alternative to your chosen storage or replication design?

- **Defend partitioning and consistency.** Under what workload would you revisit your partitioning decision?

- **Revise decisions when requirements change.** Which specific assumption in one decision record fails under a globally distributed deployment?

**Integrative problem.** A reviewer wants globally distributed writes and ordered queries during partitions. Which of your documented assumptions would you revisit first, using one observed history to defend the choice?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
