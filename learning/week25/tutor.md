# Week 25 tutor · TCP, RPC, and network protocols

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 25.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What marks the end of one request in your frame format?
2. What can a server infer from receiving only half a length field?
3. What does a missing response reveal about whether a request executed?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week25.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which byte offset is the first byte not belonging to the completed frame?

### If the learner can defend the first answer

What should the reader report if the connection closes with only the prefix of the next frame left over?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 10 assignment](../week10/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

In Week 10, how did your record decoder distinguish a complete short record from a truncated record?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Stream framing.** Which part of a second request can legally arrive alongside the final bytes of the first in one read?

- **Frame bounds.** When can a receiver reject a declared length larger than its limit?

- **Request identity.** How would a trace distinguish two attempts at one logical request from two independent requests with the same payload?

- **Timeout ambiguity.** What two server histories could produce the same client-side timeout for a PUT?

**Integrative problem.** A worker retries a mutation after a timeout and the final stored value looks right. Which observations would establish how many times the server executed it?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
