# Week 10 tutor · File I/O and binary serialization

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 10.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. Which fields in your frame have a fixed width?
2. What observation distinguishes a clean EOF from a stream that stops inside a header?
3. Can a frame satisfy its outer byte count while its inner lengths still describe an impossible payload?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week10.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

How many bytes constitute one encoded outer length in the format you specified?

### If the learner can defend the first answer

What would the same parser report if the stream ends before those remaining length bytes arrive?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 9 assignment](../week09/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Which filter configuration had to survive a serialization round trip for the bit array to mean the same thing?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Framing and offsets.** How would a second implementation locate the start of record three when the first two have unequal value lengths?

- **Length and byte-order validation.** If the outer frame length is plausible but the key length exceeds the payload, which boundary must the reader protect?

- **Streaming reads and writes.** How does your reader distinguish a short read that can be completed from an incomplete final record?

- **CRC and failure reporting.** At which offset would your reader report a CRC mismatch in the second of three records under your contract?

- **Decoder fuzzing.** What property would you assert for arbitrary input even when those bytes cannot decode into any valid record?

**Integrative problem.** A round-trip test passes, but reading the same file one byte at a time fails on record two. How could you use field offsets and a controlled input to isolate the reader’s first incorrect assumption?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
