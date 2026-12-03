# Week 20 tutor · Storage-engine integration and benchmarks

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 20.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. How does the API distinguish an empty value from an absent key?
2. What inputs must match for two write benchmarks to be comparable?
3. Which artifact could refute a claim that this candidate survives interrupted compaction?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week20.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

After Next reports no more items, which part of your iterator contract is still observable?

### If the learner can defend the first answer

What must a caller be able to observe if an iterator returns one valid key and then reads damaged bytes?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 19 assignment](../week19/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Under the Week 19 contract, what outcomes were allowed for an unacknowledged but complete batch after a crash?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Storage API contract.** With keys a, b, c, which keys belong in your Scan(b,c) result?

- **Versioned formats.** What could a reviewer use to decode a known footer without consulting your implementation?

- **Model and recovery checks.** How would your reference model judge a deleted key after a flush and restart?

- **Workload measurement.** Which measurement would distinguish extra blocks read for missing keys from time spent creating the benchmark data?

**Integrative problem.** A candidate improves random-write timings and passes point checks but loses a key in a post-compaction scan. What evidence would decide its v0.2 release status?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
