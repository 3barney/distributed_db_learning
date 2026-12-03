# Week 19 tutor · Recovery and atomic batches

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 19.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. Which calls in your log belong to a single batch?
2. How would you recognize an incomplete batch at the WAL tail?
3. Which outcomes are still possible when the client loses the reply before the crash?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week19.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which bytes show that the last mutation belongs to the same complete batch as the first?

### If the learner can defend the first answer

How should replay handle a valid previous batch immediately followed by an incomplete batch for the same keys?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 11 assignment](../week11/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Which record boundary did your Week 11 replayer accept before hitting a truncated tail?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Batch framing.** Which bytes would convince your replay code that a two-mutation batch is complete?

- **Atomic recovery.** What recovered combinations are permissible when a two-key batch has no acknowledgment and neither key is changed later?

- **Acknowledgment history.** How would you judge an acknowledged PUT when a later complete batch overwrites that same key?

- **Crash reproduction.** Which pieces of evidence let another person reproduce an apparent half-applied batch?

**Integrative problem.** A recovered state contains a new a and old b after a crash near manifest replacement. What history would let you decide whether this proves a torn batch?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
