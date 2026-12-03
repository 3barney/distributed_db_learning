# Week 1 tutor · Go, computational thinking, and correctness

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 1.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. How can a caller distinguish a match at index zero from an absent target in your search API?
2. What makes it safe to discard a region of a sorted slice after inspecting just one element?
3. How could two correct sorting algorithms have similar measured times on short inputs while doing different amounts of work as the input grows?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week01.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Where is the last index that could still contain 7 after inspecting 9?

### If the learner can defend the first answer

What would your proposed boundary update do to the final candidate when the target is absent from a one-element slice?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Day 1 work](assignment.md#implementation).

<details>
<summary>Recall prompt for the tutor</summary>

Without notes, what observation lets a linear search report absence?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Go tests and benchmarks.** What line in a verbose Go run would distinguish an executed boundary test from a skipped one?

- **Linear search.** For two matches at different indices, how would you show that the returned index satisfies your search contract?

- **Binary-search correctness.** When your search for 8 in [3, 7, 9] stops, how do its final bounds prove absence?

- **Insertion sort, merge sort and their costs.** On five reverse-ordered keys, how do the growing prefix and the merge levels account for the different costs of the two sorts?

- **Randomized reference tests.** What comparison would catch a sort that silently dropped one of two equal values?

- **Benchmark interpretation.** Why might two inputs of the same length yield very different linear-search times in your report?

**Integrative problem.** A benchmark claims binary search slows linearly, yet your comparison plot grows slowly. What experiment with one controlled change would distinguish time spent searching from time spent preparing sorted input?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
