# Week 22 tutor · Linearization points and conditional updates

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 22.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What does a caller learn from a failed comparison?
2. How could two workers read the same valid counter value?
3. Why would separately locking the read and the replacement leave a gap in a CAS operation?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week22.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which second operation could enter between your equality check and your write?

### If the learner can defend the first answer

What should happen if a DELETE linearizes while a CAS expecting a present empty value is outstanding?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 21 assignment](../week21/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

In your Week 21 queue, where could the protected state change between observing a condition and acting on it?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **CAS match semantics.** When does a request expecting absence match a key containing zero bytes?

- **Linearization.** At which event in your overlapping CAS trace could each completed operation appear to take effect?

- **Contended updates.** What final value is justified by four failed attempts and three successful increments from 8?

- **Concurrent evidence.** What invocation and response history would refute the claimed atomicity of two competing updates?

**Integrative problem.** Two requests both claim success when changing 0 to 1 and no intervening write appears. Which part of their operation history would you inspect to test that claim?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
