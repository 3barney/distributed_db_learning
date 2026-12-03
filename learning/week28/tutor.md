# Week 28 tutor · Deterministic distributed simulation

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 28.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What does the simulator’s queue contain before manual delivery?
2. Why can replay need more than a seed?
3. Which trace would let another person distinguish duplicate delivery from duplicate execution?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week28.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Where is the queued message stored at the instant before the process restarts?

### If the learner can defend the first answer

If the queued message was also duplicated before restart, what trace would distinguish the two deliveries from two undelivered copies?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 27 assignment](../week27/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Which pair of client events established the stale-read counterexample in your Week 27 partition run?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Deterministic replay.** Which uncontrolled choice could make two runs with the same seed and manual actions first diverge?

- **Fault controls.** Which event distinguishes a deliberately lost message from a delayed message still in the queue?

- **Restart semantics.** After a process-model restart, what does your stated policy require for one previously queued delivery?

- **Stale-read evidence.** Which sequence of client and network events shows a stale read after a completed write?

- **Failure interpretation.** What trace evidence separates a delivered request from a durably acknowledged mutation?

**Integrative problem.** Two runs show the same stale value but disagree about whether a message was processed before restart. Which first divergent event would decide whether the failure was reproduced?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
