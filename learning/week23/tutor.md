# Week 23 tutor · MVCC and snapshot reads

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 23.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What makes a snapshot different from asking for the current value twice?
2. How can a key be present in an old view and absent in a current view?
3. What information would compaction need before reclaiming an older version?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week23.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which version was visible to the snapshot at 3 before compaction began?

### If the learner can defend the first answer

How would the retained history requirements change if an additional snapshot were opened after the deletion?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 18 assignment](../week18/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

Which evidence in Week 18 made it unsafe to discard a tombstone during compaction?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Snapshot visibility.** For versions k@2 and k@8, which history prefix is visible to a snapshot opened at 5?

- **Version ordering.** How should equal user keys with different sequence numbers affect a lookup bounded at sequence 7?

- **Compaction retention.** Which retained version lets a snapshot see a value hidden from the current reader by a tombstone?

- **Snapshot lifetime.** Which contract would a release-and-recompact test violate if it changed a still-open snapshot?

**Integrative problem.** A snapshot passes point tests until another handle is released. Which pinned versions and history prefixes would distinguish a registry bug from a compaction bug?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
