# Week 41 tutor · Multiple Raft groups

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 41.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What is a shard in your placement table?
2. Can one process be a leader and a follower at the same time across two groups?
3. Which entries in your placement table determine the effect of stopping one process?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week41.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which shard owns the first log file in your trace?

### If the learner can defend the first answer

After that process restarts, what would reveal that it reopened the wrong group directory?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 38 assignment](../week38/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

How did you prove that a recovered follower had applied a particular acknowledged write?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Map shards to replica processes.** How could a six-process deployment contain twelve replica roles?

- **Isolate group state.** Two shard logs each contain index 15. What identifies the state machine to which each entry belongs?

- **Predict quorum and failover per shard.** A process leads one shard and follows another. Which group would need an election when it stops?

- **Verify independent progress.** What observation would establish that the fourth shard is making progress when the other three are busy?

**Integrative problem.** A failed process used to lead one shard and follow two others. Which observations would distinguish leader election, follower loss, and uninterrupted progress across all four shards?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
