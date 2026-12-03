# Week 7 tutor · B-trees and B+ trees

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 7.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. Which pages contain the records returned by a B+ tree scan?
2. What does a parent need to know to choose between two adjacent leaves?
3. Could checking every leaf in isolation miss a key that became unreachable after a split?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week07.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which of the two leaves actually contains the record for the separator key in your sketch?

### If the learner can defend the first answer

If the parent also splits, what must remain true along the equality lookup path?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 6 assignment](../week06/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

How does a skip-list range iterator continue after finding its lower bound?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Page search and separators.** Under your separator convention, how would an exact lookup follow a boundary key through two internal pages?

- **Leaf splitting and links.** How can a successful point lookup conceal a broken link between two leaves after a split?

- **Internal splits and root growth.** Which pointers change when a split propagates through the root of a two-level tree?

- **Mutation invariants.** Which shape would pass sorted-leaf checks while violating equal leaf depth?

- **Fanout and page visits.** For a range spanning three leaves, which page visits would you count after locating the first result?

**Integrative problem.** All point lookups pass after a cascading split, but a scan omits a middle key. Which smallest trace would distinguish broken leaf linkage from incorrect separator routing?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
