# Week 29 tutor · Replicated state machines and Raft theory

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 29.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What does it mean for a replica to apply a command?
2. If A and B become isolated from C, which group can form a majority of three?
3. Can two leaders legitimately occupy different terms while only one can currently reach a majority?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week29.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which is the last index whose execution you actually observed on A?

### If the learner can defend the first answer

What other evidence would your diagram need before you advanced A’s commit position for its new entry?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 28 assignment](../week28/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

How could a delayed reply change the order a client observes without changing the order in which a server executed requests?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Raft state by role.** A follower becomes leader after a restart. Which fields must it recover from disk and which can it reconstruct?

- **Majority intersection.** For replicas A, B, and C, what can you infer about two decisions made by the pairs A+B and B+C from the membership alone?

- **Candidate log freshness.** A has a longer log ending in term 2 and B has a shorter log ending in term 3. How would C compare these logs when deciding a vote?

- **Committed and applied prefixes.** A replica has entries through 7, knows commits through 5, and has applied through 4. Which entry is it safe to execute next?

**Integrative problem.** A+B committed a term-4 command, A crashes, and C lacks that entry. How would you use the election rules to challenge a trace in which C wins immediately with B’s vote?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
