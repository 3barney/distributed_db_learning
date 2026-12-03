# Week 45 tutor · Observability and distributed debugging

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 45.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. Which latency does a client actually experience?
2. What does replication lag measure in the units you chose?
3. Which evidence could distinguish leadership churn from slow local writes?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week45.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which field appears in the first client-side event for that request?

### If the learner can defend the first answer

How would you distinguish the second attempt from the first while still grouping both together?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 33 assignment](../week33/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Which events separate replication of an entry from its application?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Choose correlation fields.** How would you follow one retried write across a change of leader?

- **Interpret latency distributions.** Which slow requests might move p99 while barely affecting the mean?

- **Measure per-replica lag.** What trace would distinguish a lagging follower from a leader waiting on the write path?

- **Test a diagnosis with timing evidence.** Which timing observation would weaken the claim that compaction caused a latency spike?

**Integrative problem.** A shard’s p99 rises while its leader stays in office and one follower is behind. Which comparison of traces would discriminate between follower lag and slow storage on the reply path?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
