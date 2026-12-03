# Week 9 tutor · Bloom filters, bitsets, and probabilistic analysis

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 9.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What does a set bit establish about an individual key?
2. How could a never-inserted key pass every bit check?
3. Which assumption in the false-positive estimate could fail even when there are no false negatives?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week09.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which of the two keys still needs the shared bit after the other key sets it?

### If the learner can defend the first answer

What would a query report for a third, absent key whose positions are all covered by those two insertions?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 3 assignment](../week03/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

How did you force two distinct keys to share a hash bucket while checking exact key identity?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Bit positions and membership.** Given three query positions with one unset bit, what conclusion follows under your insertion contract?

- **Shared bits and deletion.** What two-key example shows how clearing a shared bit could break membership for a surviving key?

- **Error-rate model.** With fixed key and bit counts, why might increasing the number of hashes eventually worsen the predicted false-positive rate?

- **Serialization.** What serialized information would let a fresh filter reproduce the bit positions for the same byte key?

- **Experiment design.** Which denominator belongs in the measured false-positive rate when you probe both inserted and absent sets?

**Integrative problem.** The filter passes every inserted-key check before saving, but one inserted key is rejected after reload. What evidence would distinguish a damaged bit array from a changed hash configuration?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
