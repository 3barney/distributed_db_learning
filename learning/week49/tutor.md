# Week 49 tutor · Correctness testing

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 49.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What does it mean for two client operations to overlap?
2. Which operation outcomes must your single-key model retain?
3. Under which ordering could two overlapping writes both be consistent with a later read?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week49.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which event can the recorder save before issuing the call?

### If the learner can defend the first answer

What if a different client later reads the value proposed by that incomplete call?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 34 assignment](../week34/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

What real-time ordering must a read respect after a completed write?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Record invocations and responses.** How would you distinguish overlapping requests from completed-before-invoked requests in a saved history?

- **Specify the sequential model.** Which return value belongs to a failed CAS in your single-key model?

- **Handle ambiguous outcomes.** A timed-out write is followed by a read of its value. Which completions must your checker consider?

- **Interpret checker verdicts.** What evidence distinguishes a checker timeout from a demonstrated consistency violation?

**Integrative problem.** A faulted run contains a missing completion and a rejected history. How could a smaller replay distinguish a recorder bug from a violation by the database?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
