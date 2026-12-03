# Week 24 tutor · Atomic batches and isolation

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 24.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. Which operations in the workload need to change together?
2. What could one snapshot tell you that two separately timed GETs cannot?
3. What could a correct batch publication still get wrong on restart?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week24.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

At what logical position was the snapshot taken relative to publication?

### If the learner can defend the first answer

How would your observation distinguish a CAS that ran immediately before the batch from one that ran immediately after it?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 19 assignment](../week19/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Which batch outcomes could Week 19 recovery accept after a crash before the caller received an acknowledgment?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Batch observation.** Can two successive ordinary GETs that straddle a batch publication establish that a half-batch was visible?

- **Concurrent publication.** Which internal event bounds the first read that can observe the new pair?

- **Batch recovery.** After an acknowledged two-key batch with no later writes, which restored pair is a critical failure?

- **Release evidence.** Which v0.3 test would expose a lost conditional increment even if the race detector were clean?

**Integrative problem.** A reader saw (1,2) and restart recovered (2,2). What details of the observations would determine whether either v0.3 guarantee was violated?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
