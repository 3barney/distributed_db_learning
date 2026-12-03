# Week 5 tutor · Heaps, priority queues, and external sorting

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 5.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. Which element does a min-heap expose first?
2. What information is enough to choose the next record across three nonempty sorted streams?
3. How could an external sort finish with correctly ordered output even though a record disappeared?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week05.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which iterator supplied the record you just emitted?

### If the learner can defend the first answer

How does your trace change if that iterator is exhausted immediately after a tied value?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 1 assignment](../week01/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

What would you compare against the standard-library sort to detect a missing duplicate?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Heap operations and construction.** Why can summing work by node height give a tighter bound for building a heap than charging each node the maximum depth?

- **K-way stream merging.** Which stream can advance when two active streams have tied minimum keys?

- **Bounded-memory runs and passes.** With five initial runs and fan-in two, what sequence of run groups would you merge before the final output?

- **Preserving every record.** How would you catch an output that is sorted but has one repeated record and one missing record?

- **Interpreting external-sort I/O.** Which read and write counters would you include to explain an extra full merge pass over your 100 MB file?

**Integrative problem.** Two merge strategies produce the same verified output under the same budget, but one writes far more bytes. What in the run layout and I/O counters would demonstrate where the extra writes occurred?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
