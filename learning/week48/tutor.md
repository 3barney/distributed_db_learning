# Week 48 tutor · Security and operational limits

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 48.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. Which operations in your design are administrative?
2. Which invalid configuration should prevent startup in your documented contract?
3. What can a caller infer when storage reports a full disk during a request?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week48.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which configuration check happens before clients may send work?

### If the learner can defend the first answer

What should readiness report when initialization succeeds but shutdown has begun?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 25 assignment](../week25/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

At which point can a framed receiver validate a declared payload length?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Define the administrative access boundary.** Which state change would prove that an unauthorized administrative operation was accepted?

- **Validate configuration and bound resources.** Where must a length limit take effect for the configured resource bound to hold?

- **Handle storage errors and shutdown.** What durable evidence determines the fate of an in-flight request during a controlled shutdown?

- **Explain deployment assumptions.** Which part of the intended TLS deployment path requires evidence beyond a successful local health check?

**Integrative problem.** A node restarts healthy after a disk-full error during shutdown. Which observations determine whether previously acknowledged writes and the access boundary both survived?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
