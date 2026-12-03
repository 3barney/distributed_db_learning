# Week 26 tutor · Clocks, ordering, and failure models

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 26.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. Which two events belong to one message delivery?
2. What relation should a send’s logical time have to its corresponding receive?
3. Does an earlier logical timestamp establish that one event influenced another?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week26.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

What value can the receiver read from the message itself?

### If the learner can defend the first answer

How should the receive update behave if another local event occurred after the message was sent but before it arrived?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 25 assignment](../week25/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

From the Week 25 caller’s timeout alone, what could you establish about the remote handler’s progress?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Logical clock updates.** How would you assign the receive timestamp when a sender reports 13 and the receiver’s prior logical value is 5?

- **Causal graph.** What chain of event edges would establish that one process influenced a later event on another process?

- **Concurrent events.** What evidence could distinguish two unrelated events that happen to have ordered clock values?

- **Failure observations.** Which local observation would be shared by a delayed-reply run and a crashed-server run at the same deadline?

**Integrative problem.** A printed trace sorts A before B by both wall time and logical time. Which replay would challenge the claim that A caused B?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
