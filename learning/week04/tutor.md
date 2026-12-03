# Week 4 tutor · Binary search trees and balancing

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 4.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What result should in-order iteration return for keys inserted as 3, 1, 2?
2. How would you draw the plain BST after inserting five ascending keys?
3. How could you exhibit a tree whose lookups all succeed while its recorded balance factors are wrong?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week04.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which two neighboring keys bound the transferred subtree in your drawing?

### If the learner can defend the first answer

How would you check that same key-range claim after rotating below the root?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 3 assignment](../week03/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

How would you construct a forced collision that distinguishes two unequal byte keys?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **BST order and deletion.** After deleting a node with two children, how can iteration reveal that a key was copied into the wrong subtree?

- **AVL rotations and height repair.** With keys 30, 10, 20 inserted in order, how would you restore balance while preserving their search order?

- **Independent invariant checking.** If every stored height were off by one, how could an independent checker uncover that error?

- **Height and search cost.** For AVL trees of increasing height, how would you use the sparsest allowed subtrees to bound the longest search?

- **Reference and checkpoint evidence.** Which trace would show that a passing dictionary lookup test missed an AVL structural error?

**Integrative problem.** A rotation passes ordered iteration but the AVL checker fails several insertions later. What small mutation history would separate an ordering error from stale height metadata?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
