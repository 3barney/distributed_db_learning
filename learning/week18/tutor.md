# Week 18 tutor · Compaction algorithms

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 18.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What makes two table ranges overlap?
2. Why might compaction read more logical versions than it writes?
3. When could dropping the latest tombstone resurrect a key?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week18.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Do you know the value of k in the deeper file just from its range endpoints?

### If the learner can defend the first answer

How would you revise the decision if the deeper file were included and no other file could contain an older k?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 17 assignment](../week17/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Immediately after a manifest change in Week 17, which evidence identified the live files?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Overlap selection.** For an input spanning c through f, which target-level file ranges in [a,c], [d,g], [h,z] overlap under inclusive endpoints?

- **Tombstone retention.** Which information outside the chosen inputs can determine whether dropping a deletion is safe?

- **Compaction publication.** Who owns the readable state after output files are complete but the live manifest still names the inputs?

- **Amplification accounting.** How would you calculate write amplification when one hot key is updated repeatedly before compaction?

**Integrative problem.** A hot-key run uses less disk after compaction but returns a deleted key. Which version trace and file-range evidence would decide whether to accept the compaction result?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
