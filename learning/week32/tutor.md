# Week 32 tutor · Persistent Raft state

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 32.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What event does a candidate actually observe when a voter grants a request?
2. Which state change can make a second vote in the same term unsafe after restart?
3. What would a reply captured on the network establish if the server’s disk record disagreed with it?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week32.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

What should A’s durable term and vote say when B can first observe the grant?

### If the learner can defend the first answer

How would the same argument change for an accepted append whose payload contains two new entries?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 11 assignment](../week11/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Which WAL boundary in the single-node recovery exercise made an acknowledged record recoverable after process death?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Durable term and vote.** A node reboots with term 7 on disk and a durable vote for B. How should it handle an otherwise eligible request from C in term 7?

- **Append acknowledgment boundary.** A follower confirms receipt of index 8, crashes, and receives no newer leader messages before inspection. What must its recovered log show?

- **Restart ordering.** A peer’s first RPC arrives while local storage is still loading. Which decision would be unsafe to make from an empty in-memory state?

- **Crash-window evidence.** How would you use a durable-state dump and one peer-visible reply to distinguish a forgotten vote from a dropped reply?

**Integrative problem.** B and C each present a term-9 vote from A, with a reboot between replies. What crash experiment would distinguish an error in vote eligibility from one in persistence ordering?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
