# Week 39 tutor · Partitioning and consistent hashing

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 39.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What does it mean for a mapping to be deterministic?
2. How does moving a logical shard differ from changing which shard a key hashes to?
3. Which lookup pattern could remain concentrated on one owner even with equal key counts per owner?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week39.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Can a key keep its shard identifier while changing physical owner?

### If the learner can defend the first answer

If two strategies label partitions differently, what identity would let you compare movement for the exact same generated key?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 3 assignment](../week03/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Which property of the hash function made the same byte key reach the same starting probe on repeated lookups?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Modulo ownership.** For key hashes 4, 5, and 6, how many physical assignments change when modulo 3 becomes modulo 4, assuming owner IDs start at zero?

- **Consistent-ring ownership.** A ring has tokens 2, 7, and 11, with each key assigned to its clockwise successor including wraparound. Which of the owners acquires or loses key hash 10 when token 9 is added?

- **Logical shards and physical placement.** Logical shard 2 moves from A to C with the shard count fixed. Which mapping should stay identical across the move?

- **Measuring distribution and movement.** Two experiments report equal counts per owner. What evidence could still show sharply different numbers of reassigned keys?

**Integrative problem.** A colleague picks a strategy from a balanced histogram alone. How would your node-change experiment reveal the cost that the histogram leaves out?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
