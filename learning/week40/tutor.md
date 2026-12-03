# Week 40 tutor · Client routing

[Teaching method and commands](../tutor.md) · [Assignment and tutor record](assignment.md#tutor-record) · [Study checklist](README.md)

To begin, say **“Tutor me through Week 40.”** To resume, open the recorded stopping point first. Use the bank privately during a session and present one question per turn. Change an example the learner has already seen.

## Opening diagnostic

Ask these in order, waiting after each. Finish all three before giving feedback. Add up to two targeted questions to clarify gaps, then show the initial map and let the learner choose the focus.

1. What identifies the logical shard for a key?
2. Can a leader address change while the key-to-shard mapping stays fixed?
3. What would make a stale routing hint a correctness problem even if subsequent routing succeeds?

## Work through the week

| Guide | How to use the assigned work |
| --- | --- |
| [Read](read.md) | Write the prediction before opening the source. Afterward, identify what the reading confirmed or changed. |
| [Code](code.md) | Trace the opening case before working on the starter or design. Use the two follow-ups below according to the response. |
| [Evaluate](evaluate.md) | Record the expected outcome first. Compare it to the [weekly evidence](../docs/benchmarks/week40.md) and inspect a difference. |
| [Explain](explain.md) | Start with the closed-notes prompt. Check the answer against the completed report afterward. |

### If the learner gets stuck

Which group does the receiver actually lead for the arriving key?

### If the learner can defend the first answer

What happens to your validation rule if the shard is correct but the target’s leadership information is stale?

## Delayed recall

On a later day, select a fresh version of this check without announcing the topic. Earlier evidence is in the [Week 35 assignment](../week35/assignment.md#tutor-record).

<details>
<summary>Recall prompt for the tutor</summary>

If a client changes request identity after a lost reply, what can a new leader infer about the relationship between its two attempts?

</details>

## Mixed assessment

Begin when every skill has reached the learner’s target. Ask in a mixed order, one at a time, and record each outcome in the [skill map](assignment.md#tutor-record). Use new values or an unseen event order for previously encountered examples.

<details>
<summary>Assessment bank for the tutor</summary>

- **Resolving the target shard.** A directory hint says shard 1 while the receiver’s current mapping sends this key to shard 3. Which state can the receiver trust for a mutation?

- **Leader hints and authority.** A server still hosts the correct shard but stepped down as leader. What should a client observe when it sends a write to that address?

- **Retry identity across redirects.** Client C receives two redirects before reaching the current leader. Which fields identify its original mutation throughout the trace?

- **Checking ownership in traces.** A misdirected attempt produces a redirect and a later attempt succeeds. What evidence from both groups would establish only the owner applied it?

**Integrative problem.** A client times out during an election and receives success after redirection. How would you use request identities and group histories to decide whether its mutation took effect once at the correct owner?

</details>

Save the current focus, latest answer, and exact pending question in the [session handoff](assignment.md#session-handoff). Update the [year progress record](../progress.md) before pausing.
