# Week 3 tutor · Hash tables from scratch

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 3.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What distinguishes a key from the bucket its hash chooses?
2. How could deleting one key make a different key appear absent?
3. What evidence would distinguish long miss paths caused by live entries from long paths caused by tombstones?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week03.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

What information about keys farther along the probe path does a tombstone give you?

### If the learner can defend the first answer

If that probe sequence circles back to its starting slot, how does your update rule finish?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 2 assignment](../week02/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

What events did the vector’s copy counter charge during a resize?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Open addressing and probe termination.** Under your probe rule, how can an absent-key lookup terminate when there is no never-used slot?

- **Tombstones and replacement.** How can reusing a tombstone too early during Put create a duplicate live key?

- **Resizing under collisions.** Which live key would your resize test try to find immediately after rehashing a cluster with a deletion?

- **Reference-model testing.** How could you reduce a failing sequence of byte-key operations while keeping its disagreement with the Go map?

- **Probe-cost interpretation.** What could explain two tables with equal live load factors having different mean miss costs?

**Integrative problem.** All map comparisons pass, yet failed lookups get slower after many deletes. Which reproducible probe experiment would let you diagnose the slowdown without confusing it with a correctness failure?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
