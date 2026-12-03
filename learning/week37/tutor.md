# Week 37 tutor · Raft fault-injection campaign

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 37.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What makes a simulator failure reproducible?
2. Can two nodes reporting different final log lengths by itself prove a safety failure?
3. How could truncation hide an earlier violation from a check that inspects only final logs?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week37.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

What event could first let your monitor associate an applied command with index 18?

### If the learner can defend the first answer

What evidence would distinguish conflicting uncommitted suffixes at index 18 from two different commands actually applied there?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 36 assignment](../week36/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Which boundary from a snapshot identifies the history a follower has already applied?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Replayable schedules.** A replay diverges at event 24 even though seed and event limit match. What else would you compare before blaming Raft?

- **Election and log matching checks.** A and B each claimed leadership several events apart. Which evidence would turn those two claims into an election-safety violation?

- **Committed-prefix and application checks.** A and C both applied index 11 while C has already compacted it. How could a trace still reveal disagreement about its command?

- **Safety versus progress.** A minority makes no progress for 50 ticks. What observation would turn that paused run into evidence of a safety violation?

**Integrative problem.** Your campaign has 300 runs with no monitor alarms and one long stall. How would you use a replay to defend the specific claims these results support?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
