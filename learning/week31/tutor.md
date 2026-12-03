# Week 31 tutor · Log replication

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 31.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What two coordinates identify the predecessor in an append request?
2. How can a follower be behind a leader that has never observed an append rejection?
3. What inference about commitment follows from a follower accepting one entry?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week31.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

What would a rejection tell you about the two entries at index 6?

### If the learner can defend the first answer

If only indices 1–3 are committed, what additional match must you establish before replacing a divergent entry at 6?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 30 assignment](../week30/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

In a three-voter election, how do the last entry’s term and index affect the chance of an outdated log winning?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Predecessor matching.** The leader sends predecessor (index 5, term 3) to a follower ending at index 4. What evidence would justify changing any follower entries on that request?

- **Conflict repair.** Both logs share committed indices 1–3. Term 2 and term 4 conflict at uncommitted index 4. How can a term-5 leader with the term-4 entry repair the follower’s suffix?

- **Per-follower progress.** B has matched index 9 while C has matched only index 3. How should their next append requests differ?

- **Committed-prefix checks.** Two replicas report the same last index after repair. What observations would establish that the original committed prefix survived?

**Integrative problem.** A delayed rejection arrives after a newer success from the same follower. How would you use the original requests and the committed-prefix trace to defend the leader’s treatment of that reply?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
