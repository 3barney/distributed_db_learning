# Week 6 tutor · Skip lists and randomized algorithms

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 6.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What ordering must the bottom level preserve?
2. Which key should a lower-bound lookup return between two neighbors?
3. How could two correct skip lists on the same keys require different comparison counts?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week06.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which existing bottom-level node represents the key being updated?

### If the learner can defend the first answer

How would a later deletion expose a stray second tower for that key?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 4 assignment](../week04/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

What restriction on AVL subtree heights made its search bound hold for every insertion order?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Skip-list ordering.** How would you detect an upper-level node that cannot be reached on the level immediately below it?

- **Updates and deletion.** After deleting a tall node between two neighbors, how could a point lookup pass while an upper-level link is stale?

- **Lower bounds and range iteration.** How should your iterator handle a lower bound that falls between two stored byte keys?

- **Random height and expected cost.** How can a legal promotion history produce a linear search path?

- **Seeded comparisons with AVL.** Which measurements from one outlying seed would help distinguish an unusual tower shape from a search bug?

**Integrative problem.** One seed gives unusually long searches while all range comparisons pass. What trace across its levels and the matched AVL run would let you defend whether the result reflects a valid shape?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
