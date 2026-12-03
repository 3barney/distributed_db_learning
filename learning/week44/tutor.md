# Week 44 tutor · Distributed integration testing

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 44.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What makes an acknowledgment useful as test evidence?
2. Which groups on your placement share the process you plan to stop?
3. What could a passing read from the intended shard conceal about a second shard?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week44.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

For one acknowledged mutation, which shard should contain its effect?

### If the learner can defend the first answer

How does the comparison change if a later acknowledged operation deleted the same key?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 24 assignment](../week24/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

What observation establishes all-or-nothing visibility for a batch inside one engine?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Construct a four-shard workload.** Which requests would expose a test that routes every key to a single shard?

- **Distinguish majority loss from leader loss.** In the placement you tested, what should a client observe when the process hosting a leader stops?

- **Reconcile acknowledged effects.** After an overwrite and delete, what expected value belongs in the recovery comparison?

- **Defend migration and atomicity boundaries.** Why does a successful maintenance migration supply limited evidence about a batch spanning two shards?

**Integrative problem.** The migrated shard returns the expected value, but a second group also applied its update. How would you use the client history and placement epochs to decide the v0.7 gate?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
