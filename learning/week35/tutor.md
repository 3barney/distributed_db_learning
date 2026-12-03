# Week 35 tutor · Retries, request identity, and idempotency

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 35.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What can a timeout tell a client about receipt of its reply?
2. Why might re-executing the same CAS arguments produce a different result the second time?
3. Which outcome information has to survive a leader election to honor a retry?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week35.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

What identity will M send when it retries its original mutation?

### If the learner can defend the first answer

How should your argument change when a retry arrives outside your documented retention window?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 22 assignment](../week22/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

What value and condition does a CAS compare at the instant it takes effect?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Stable logical request identity.** Two clients both choose sequence 11. What property of your identity scheme keeps their results distinct?

- **Durable meaning of retry outcome.** A CAS failed originally. Another request later installs the expected value. What should a retry within the promised window return?

- **Distinguishing retries from new work.** Two identical command bodies arrive with different request identities. Under your contract, what could justify treating them as the same operation?

- **Retention and concurrency contract.** If a client retries sequence 3 after sequence 4 completes, what must your documented contract tell the caller?

**Integrative problem.** Two calls have identical CAS arguments but only one is a retry. How would you establish from the history that both callers received the appropriate outcome?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
