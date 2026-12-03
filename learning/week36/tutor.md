# Week 36 tutor · Raft snapshots and log truncation

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 36.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What does the snapshot’s last included index measure?
2. Why might a follower be too far behind for ordinary append repair?
3. How could correctly encoded values still belong to an incorrectly labeled snapshot?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week36.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which state mutations are actually represented in the captured bytes?

### If the learner can defend the first answer

If the disk still contains an older snapshot when publication of the new one is interrupted, how would you decide which prefix can be recovered?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 35 assignment](../week35/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Which outcome must a retried conditional update return after a leader change?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Snapshot contents and position.** Several keys and a cached failed CAS were present at applied index 10. What evidence would establish that an image captures that exact prefix?

- **Safe prefix removal.** A snapshot is built in memory while its durable publication is incomplete. Which recovery obligation constrains prefix deletion?

- **Installing and continuing.** A returning follower is at 4. The leader’s durable image ends at 9 and its retained log starts at 10. How would you identify the first post-install entry to apply?

- **Retry continuity.** A successful CAS at index 6 is covered by a snapshot at 12. How would a retry reveal a missing piece of the snapshot?

**Integrative problem.** A recovered follower can read every key correctly but later returns the wrong outcome on a retry from before compaction. Which comparison across the snapshot boundary would expose the missing state?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
