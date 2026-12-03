# Week 11 tutor · Write-ahead logging and crash consistency

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 11.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What visible evidence tells replay where a complete record ends?
2. What can a caller infer if Append wrote bytes but its required flush has not completed?
3. How could replay legally contain a record whose caller never observed a durable acknowledgment?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week11.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

What evidence does the WAL have before the flush call returns?

### If the learner can defend the first answer

If the flush succeeds and the process dies before the acknowledgment is delivered, what does your history allow replay to contain?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 10 assignment](../week10/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

How did your decoder distinguish an incomplete final record from a full frame with an invalid checksum?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Appending and flush barriers.** At what event may your WAL report a durable success under its stated storage assumptions?

- **Replay of the valid prefix.** Which entries may replay expose when a complete record is followed by a partial header?

- **Checksum and tail policies.** How does your documented handling of a complete final frame with a bad CRC differ from a short payload?

- **Failure injection.** Which event would you inject to distinguish successful byte writes from a successful flush?

- **Interpreting recovery evidence.** What can a process-kill test establish about recovery, and what observation would it leave unresolved about power loss?

**Integrative problem.** A recovered log contains one more complete operation than the client’s list of successful replies. Which events would distinguish a permissible lost acknowledgment from a violated durability guarantee?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
