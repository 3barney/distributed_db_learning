# Week 2 tutor · Arrays, memory layouts, and amortized analysis

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 2.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. When length is two and capacity is four, which positions can Get read?
2. What changes about the existing elements when a full vector doubles?
3. How would the sum of copy costs change if capacity grew by one on every overflow?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week02.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Where must A appear immediately after that insertion?

### If the learner can defend the first answer

Which invariant could still be broken after the insertion even if Get returns the right value at index zero?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 1 assignment](../week01/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

What should you hold constant when comparing the elapsed times of two algorithms on the same input size?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Vector indexing and bounds.** How should the result of removing the last valid position compare with removing the position just beyond it under your contract?

- **Growth and copy accounting.** With initial capacity two and doubling, which writes belong in the resize-copy counter through the fifth append?

- **Amortized cost.** How would you defend the per-append bound to someone whose sequence ends on the most expensive resize?

- **List traversal and layout.** What sequence of memory locations must a linked-list traversal discover before reaching its fourth element?

- **Matched traversal measurements.** Which difference between two traversal benchmark setups could reverse the apparent advantage without changing either traversal?

**Integrative problem.** A reviewer sees a spike on one append and slower linked-list traversal at the same length. How would you use your copy trace and matched timings to defend exactly which costs your experiment measured?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
