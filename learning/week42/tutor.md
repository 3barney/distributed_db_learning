# Week 42 tutor · Cluster metadata and placement

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 42.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What does a configuration epoch identify?
2. Which facts about placement must survive a restart?
3. What risk arises if a receiver trusts the leader hint supplied by a client?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week42.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which epoch will the receiver read before changing the key?

### If the learner can defend the first answer

What if the epoch is current but the request names the wrong shard?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 40 assignment](../week40/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

When a leader hint is stale, what identity must remain stable across attempts?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Represent durable placement.** Which fields let an operator reconstruct the owner and replicas for a key after restart?

- **Check epochs on requests.** A correctly addressed request carries yesterday’s epoch. What may the receiver do under your contract?

- **Verify restart agreement.** How would you detect a node that recovered an older placement even though its process is healthy?

- **Separate placement from leader hints.** A leader election occurs while the membership and ownership stay fixed. Which routing information must the client refresh?

**Integrative problem.** A restarted node redirects an old-epoch write to yesterday’s owner. What evidence from both owners would let you judge whether the write took effect safely?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
