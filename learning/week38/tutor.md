# Week 38 tutor · Integrate Raft with your LSM engine

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 38.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What event orders a command across the replicas?
2. What does the local WAL contribute when reconstructing one replica’s engine?
3. Why can two crashes on either side of application look identical to a client waiting for a reply?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week38.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which durable field tells you the last Raft entry whose effects the engine already incorporated?

### If the learner can defend the first answer

If a CAS fails without changing the key, what recovery evidence does that log entry still need?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 19 assignment](../week19/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

After a torn local WAL batch, what evidence allowed Week 19 recovery to decide which updates to expose?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Consensus and local durability.** A committed entry exists in the Raft log while its mutation is absent from the recovered engine. How can both observations occur?

- **Atomic application batch.** After a crash, a key shows the new value but last-applied still shows the previous index. Which attempted persistence boundary would you inspect?

- **Recovery and retry identity.** A client lost the response to CAS at index 12. What evidence should the engine return after a restart to justify giving the original result?

- **Release evidence under failure.** What sequence of observations would show that a recovered follower has caught up without allowing an isolated minority to acknowledge a new write?

**Integrative problem.** A recovered replica can read the new value but reports a different result for the original CAS. Which release trace would distinguish a storage-batch defect from a client using a fresh identity?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
