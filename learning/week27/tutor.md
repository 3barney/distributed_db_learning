# Week 27 tutor · Consistency models and CAP

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 27.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What happens to a pending replication message when your experiment holds delivery?
2. Why can two available replicas contain different latest values?
3. Which timing relationship turns an old read into a counterexample to linearizability?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week27.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which two event boundaries define the lifetime of one client call?

### If the learner can defend the first answer

How would the verdict change if the read began before the write returned but completed afterward?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 26 assignment](../week26/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

In Week 26, how did you determine whether two events were related when their clock values alone were inconclusive?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Real-time precedence.** Which invocation and return events rule out reading the old value after a completed write?

- **Replication history.** Which event would explain why two replicas with the same initial state answer one GET differently?

- **Partition conflicts.** If both isolated replicas accept a write to k, what evidence would show what each client actually observed before healing?

- **Consistency argument.** What valid single-key ordering would you try first for a GET that overlaps a PUT?

**Integrative problem.** Two replicas eventually agree after healing. Which earlier client history would still demonstrate that the run violated the single-key specification?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
