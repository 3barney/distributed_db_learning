# Week 43 tutor · Planned shard migration

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 43.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. Which shard must enter maintenance mode?
2. What does the target know once it has received the last byte?
3. Which event changes authority if verification and activation happen at different times?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week43.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which durable record names the current placement?

### If the learner can defend the first answer

How would a retry carrying the old epoch behave immediately after a successful cutover?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 36 assignment](../week36/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

What ties a restored snapshot to a precise prefix of the replicated log?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Establish a consistent capture boundary.** Which acknowledged mutations belong in a snapshot taken after the write stop?

- **Verify transferred contents.** Equal key counts hide a changed value. Which check in your migration would expose it?

- **Cut over ownership and epoch.** At which recorded event can the new placement first accept writes?

- **Recover an interrupted transfer.** What evidence lets an operator distinguish a paused authoritative source from a writable target?

**Integrative problem.** Two copies have equal counts, an overwrite differs, and the new epoch is still unpublished. Using your trace, what action can the operator defend?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
