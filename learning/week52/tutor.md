# Week 52 tutor · Final release and demonstration

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 52.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What identifies the exact release candidate under test?
2. How will you select a demonstrably different key for each of four shards?
3. The operator saw a mutation apply, but the reply was lost. What can the client establish from its timeout alone?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week52.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which build identifier appears in the first demonstration record?

### If the learner can defend the first answer

How would you detect a passing suite run performed against yesterday’s binary?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 47 assignment](../week47/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Which capture evidence established that a restored shard matched its intended state?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Reproduce the release topology.** Which observations tie each of the four live shard leaders to the packaged candidate?

- **Reconcile acknowledged operations.** After two overwrites and a delete, what state does the release history require for that key?

- **Demonstrate failover and catch-up.** What distinguishes a restarted process that is listening from a follower that has caught up?

- **Verify migration and release evidence.** Which evidence connects a successful cutover and suite run to the exact release being defended?

- **Defend the request and recovery path.** How would you trace a single acknowledged PUT during a crash between application and a later SSTable flush?

**Integrative problem.** An acknowledged value is missing after both leader failover and shard migration. How would you use the release history to locate the first boundary at which its expected effect disappeared?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
