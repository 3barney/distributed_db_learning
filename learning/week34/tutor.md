# Week 34 tutor · Linearizable reads

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 34.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What does a completed write add to a later read’s real-time constraints?
2. Can a read that started before a write completed ever return the old value?
3. How would you distinguish a legal overlapping read from one answered by a stale former leader?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week34.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

At the moment under discussion, has the local state machine executed index 8?

### If the learner can defend the first answer

If leadership changes before your waiting reader is awakened, how will you decide whether that pending call has a valid result?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 33 assignment](../week33/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Why can a node with a committed prefix still expose an older value in its local state machine?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Real-time read histories.** A read begins after a completed write. A second write overlaps the read. Which values could fit a sequential history starting from the first write?

- **Log-ordered reads.** A read barrier commits while the leader’s state machine is two entries behind. Which applied boundary permits a reply?

- **Former-leader behavior.** A partitioned former leader has a locally consistent value. Which information about the rest of the group is missing when it tries to answer?

- **Matching requests to results.** A leader loses leadership while a read is in flight. Which evidence would let the waiting caller associate a later result with its own read?

**Integrative problem.** One reader returns the old value during a write and another returns it after that write has completed. From their invocation and response intervals, which history could a log-ordered implementation explain?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
