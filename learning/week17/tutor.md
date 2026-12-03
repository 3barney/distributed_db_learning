# Week 17 tutor · Flushes and metadata manifests

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 17.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. Why keep a frozen table readable while flushing?
2. Which record tells recovery which SSTables belong to the current engine?
3. What can a directory listing prove about a completed flush?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week17.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Immediately before the manifest change, which manifest would restart actually load?

### If the learner can defend the first answer

What new evidence would permit cleanup after the replacement manifest has been written but its durable installation is still uncertain?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 11 assignment](../week11/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

What event made a Week 11 write durable under the synchronization rule you documented?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Memtable rotation.** Which value should a reader see if the frozen table holds x at sequence 6 and the writable table holds x at 9?

- **Persistent file selection.** How would you distinguish an abandoned flush output from a live table after restart?

- **Manifest publication.** What evidence makes retiring a WAL safe under your manifest protocol?

- **Crash experiment.** Which two crash boundaries would distinguish writing an SSTable from publishing it?

**Integrative problem.** A post-crash directory contains two generations of tables and an old WAL. What read-and-file trace would establish that an acknowledged deletion survived the selected recovery path?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
