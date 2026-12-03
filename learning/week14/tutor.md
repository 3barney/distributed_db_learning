# Week 14 tutor · SSTable construction

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 14.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What property makes a table immutable after the writer finishes?
2. What position identifies a record if earlier records vary in length?
3. Which stored bytes would you inspect first if a lookup at the first key of block two returned its neighbor?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week14.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Where should the second block start if the first starts at byte 40 and occupies 18 bytes?

### If the learner can defend the first answer

What check on a footer handle would prevent a reader from treating footer bytes as data?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 10 assignment](../week10/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Given a length prefix and fewer remaining bytes than it declares, what did your Week 10 decoder promise the caller?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Sorted record format.** How can a reader distinguish an empty value from the start of the next record in your format?

- **Block boundaries.** Which fixture would catch a reader that silently stops one record too early at a block boundary?

- **Footer and offsets.** Starting from the final byte of a known table, how would you locate its metadata using your specification?

- **Integrity checks.** What observation distinguishes a damaged block from a successful lookup of an absent key?

**Integrative problem.** A 100,000-key file passes a whole-file ordering check but loses the last key of a block on lookup. What evidence would separate a writer defect from a reader defect?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
