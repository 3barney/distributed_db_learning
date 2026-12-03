# Week 46 tutor · Performance engineering

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 46.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What does a baseline fix?
2. How does a scan-heavy workload differ from a point-read workload?
3. Where could a benchmark spend CPU time outside the database operation being studied?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week46.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Where is the workload seed set for both runs?

### If the learner can defend the first answer

What initialization work might enter the timed interval for only one configuration?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 20 assignment](../week20/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

What storage-engine measurement would expose work hidden by a throughput total?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Define comparable workloads.** What must two scan-heavy runs agree on for their latency distributions to be comparable?

- **Isolate tuning variables.** How would you redesign a comparison that changed batching and block size together?

- **Interpret repetition and profiles.** Which claim survives if individual runtimes overlap and the profiles point at different functions?

- **Defend a tuning decision.** What observation would make you reverse a proposed increase in memtable size?

**Integrative problem.** Throughput improves after batching, but each of five profiles shows key generation dominating CPU time. What conclusion about the database itself can these runs support?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
