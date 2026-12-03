# Week 30 tutor · Leader election

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 30.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What event can make a follower start an election?
2. What does A know after voting for itself in a three-node election?
3. When can a granted vote arrive too late to count?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week30.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which election does the term on B’s reply identify?

### If the learner can defend the first answer

If the next reply instead reports term 6, what role should A enter?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 28 assignment](../week28/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Which part of a deterministic simulation record lets someone replay the delivery that broke an election tie?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Election terms and transitions.** A candidate in term 8 receives a valid heartbeat from a term-9 leader. How should its subsequent behavior change?

- **Vote eligibility.** A voter ending at (term 4, index 9) has not voted in term 6. How should it assess a term-6 candidate ending at (term 3, index 12)?

- **Counting distinct votes.** A counts its own vote and receives the same granted vote twice from B. How would you demonstrate the true tally without assuming packet delivery is unique?

- **Timeouts and progress.** Three voters split their votes for three terms. Which change to event timing could allow an election to finish?

**Integrative problem.** In a three-voter trace with repeated split votes, what concrete event would distinguish delayed progress from two leaders being elected in one term?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
