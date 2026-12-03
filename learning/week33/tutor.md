# Week 33 tutor · Commitment and state-machine application

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 33.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. How does a match index differ from an applied index?
2. What does a leader learn from two copies of an entry it created in its current term in a three-node group?
3. How could an entry from an older term become committed as part of a longer prefix?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week33.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which term is attached to the candidate index 8?

### If the learner can defend the first answer

If B has durable index 8 but has not applied it, what can the leader infer about B’s application position?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 31 assignment](../week31/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Which property of an accepted predecessor lets a leader reason about entries before a newly matched index?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Current-term commitment.** A term-6 leader has a term-4 entry on two of three replicas and no term-6 entries yet. What new evidence would allow it to advance its commit index past that entry?

- **Applied position.** Commit index jumps from 3 to 6 while last applied stays at 3. In what order may the state machine consume the available commands?

- **Agreement after catch-up.** Two replicas have applied through index 12. What must match in their state-machine traces if they started in the same state?

- **Minority progress.** A leader can communicate only with itself and receives a new PUT. Which observation would expose an unsafe acknowledgment?

**Integrative problem.** A follower shows the final value expected after two writes but lost the earlier application event. What evidence would establish ordered execution of the entire committed prefix?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
