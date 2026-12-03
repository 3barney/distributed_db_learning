# Week 21 tutor · Threads, goroutines, locks, and races

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 21.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What can a consumer take from an empty queue?
2. How could two awakened consumers see different queue states?
3. What claim about unexecuted paths can you defend from one clean race-detector run?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week21.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

What values can queue length and closed status have when that consumer wakes?

### If the learner can defend the first answer

How should the same check behave if Close happens with an item still buffered and two consumers waking?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 20 assignment](../week20/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Without notes, what output from your Week 20 model check would distinguish a missing key from a stored empty value?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Queue predicates.** For a full queue headed toward shutdown, what condition tells a blocked producer whether it may proceed?

- **Goroutine wake-ups.** What schedule would expose a consumer that assumes an item still exists simply because it woke up?

- **Race reports.** Which two accesses in your controlled race report needed a synchronization relationship?

- **Shutdown evidence.** What observation would tell you that all workers from your shutdown test actually returned?

**Integrative problem.** A workload reports no data races but one producer never returns after shutdown. Which queue trace would explain how both observations can hold?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
