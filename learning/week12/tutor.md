# Week 12 tutor · Your first persistent database

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 12.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. Why does GET need some way to locate the latest record for a key?
2. What happens to an in-memory index when the process restarts?
3. Why might two databases with the same visible keys take different times to rebuild after restart?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week12.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

After replaying just the first three records, what should a GET for A observe?

### If the learner can defend the first answer

If an unacknowledged final PUT of A is truncated, how does your recovered index depend on the validated log prefix?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 8 assignment](../week08/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

In the pager-backed B+ tree, which durable piece of metadata let the next process find a key after a root split?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Append-only operations and index offsets.** After two PUTs for one key and a PUT for another, which offsets should GET consult?

- **Overwrite and deletion replay.** How would rebuilding the offset index handle DELETE followed later by a new PUT for the same key?

- **Durability and damaged tails.** What may a restarted database return when the final unacknowledged update is cut short after a prior durable deletion?

- **Reference workload and restart checks.** Which observation immediately after a scheduled restart would expose an index rebuild defect even if pre-restart GETs always passed?

- **Startup and storage costs.** How would you use equal live-key counts and different log lengths to distinguish the costs of index lookup and restart?

- **Storage-design comparison.** For a workload dominated by repeated overwrites, which measured cost would you use to compare the append-only store with the paged B+ tree?

**Integrative problem.** The v0.1 executable resurrects one deleted key only after restart, while the latest run also rebuilt more slowly. What evidence from the log, index trace and workload would let you determine whether both observations have the same cause?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
