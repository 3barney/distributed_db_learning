# Week 36 assignment · Raft snapshots and log truncation

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Raft section 7 and draw the log boundary that a snapshot replaces.
- **Day 2 · 2h** — Describe the applied state, request deduplication data, last included index, and term captured together.
- **Day 3 · 2h** — Build snapshot creation and log truncation against the in-memory state machine.
- **Day 4 · 2h** — Add snapshot installation for a follower whose required prefix has been compacted.
- **Day 5 · 2h** — Disconnect a follower, commit more commands, and compact past its last known entry.
- **Day 6 · 2h** — Reconnect the follower. Compare its installed state and subsequent applied suffix with the leader’s.
- **Day 7 · 1h** — Write the snapshot contract and defend why its state and boundary must agree.

</details>

## Reading and preparation

### Watch

- [ ] Focus on log compaction and the follower that falls behind the retained log. Mark the first index that the leader can still send using ordinary log replication. [MIT 6.824, Lecture 7 · Fault Tolerance, Raft (2)](https://www.youtube.com/watch?v=4r8Mz3MMivY)

  **My notes or work** — _Write here or link to the requested work._

### Read and annotate

- [ ] Read §7, PDF pp. 11–13, especially Figures 12 and 13. Label the last included term and index, the snapshot contents, and the retained suffix in an example with a disconnected follower. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=11)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read §5.1 through §5.1.1, printed pp. 51–53. Describe which applied state is captured and how the snapshot boundary stays associated with that state. [Ongaro, Consensus: Bridging Theory and Practice (Stanford dissertation, 2014)](https://ongardie.net/var/blurbs/pubs/dissertation.pdf#page=68)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Sketch a follower before disconnection and after snapshot installation. Mark the next log entry it needs and predict what would go wrong if snapshot bytes and metadata described different prefixes.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Continue with the in-memory state machine. Define the snapshot contents at a specific applied index, including client retry state. Decide when the log prefix may be discarded.

- [ ] Handle a follower that needs a compacted prefix. Specify how snapshot installation and later log replication agree on the next entry to apply.

### Starter files and interfaces

- [ ] [Snapshot format and transfer](../../code/internal/raft/snapshot/image.go) — Define `Image.Data` and its encoding for applied KV state and client outcomes. Track the last included index and term.
- [ ] [Snapshot handlers](../../code/internal/raft/snapshots.go) — Implement `Checkpoint`, `Restore`, `Compact`, `HandleInstall`, and `HandleInstallReply`. Use the [persistent log state](../../code/internal/raft/log/state.go) to coordinate publication and prefix truncation.
- [ ] [Follower recovery scenario](../../code/internal/raft/raft_test.go) — Complete `TestFollowerCatchupAfterSnapshot`, including a post-install log entry and a retry across the snapshot boundary.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 36 evaluation record](../docs/benchmarks/week36.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] In a three-replica run, isolate one follower. Commit through the majority and compact beyond the isolated follower’s last entry. Record its last index, the snapshot boundary, and the first retained log entry.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Heal the network, observe snapshot installation, then commit another mutation. Compare both the recovered follower’s applied values and its subsequent log progress with the leader’s.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Describe what state the snapshot covers and which log prefix the learner may remove.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Trace the returning follower across the snapshot boundary and identify the first command it applies afterward.

  **My answer or report section** — _Write here or link to your explanation._

### Defend without notes

- [ ] Why does a snapshot need its last included index and term?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] What observable error could follow from pairing one snapshot’s data with another snapshot’s metadata?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Snapshot creation, installation, and safe log truncation for the in-memory Raft state machine, plus a follower catch-up test.

- [ ] [Snapshot boundary and installation](../docs/architecture/week36-raft-snapshots.md) — Describe what state the snapshot covers and which log prefix the learner may remove. Trace the returning follower across the snapshot boundary and identify the first command it applies afterward.

- [ ] [Week 36 evaluation record](../docs/benchmarks/week36.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

## Tutor record

[Week 36 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Snapshot contents and position | Unassessed | | |
| Safe prefix removal | Unassessed | | |
| Installing and continuing | Unassessed | | |
| Retry continuity | Unassessed | | |

### Evidence log

Add a row for each diagnostic, practice attempt, independent check, or later recall. Mark any help used. Record the prediction before the run and the observed result afterward. For oral checks, quote or summarize the reasoning the learner actually gave.

| ID and date | Skill and check type | Prompt or prediction | Observed answer, output, or link | Help used | Verdict or level change |
| --- | --- | --- | --- | --- | --- |
| | | | | | |

### Session handoff

| Field | Saved state |
| --- | --- |
| Session date, stage, and chosen target | |
| Current focus and material covered | |
| Latest answer and associated evidence ID | |
| Exact pending question and answer status | |
| Observed misconception or missing evidence | |
| Next action or later recall | |

### Assessment outcome

**Integrative problem and verdict** — _Link to the evidence log and record the result._

**Deliverables and critical checks** — _Point to the submitted artifacts and any outstanding check._

**Skills to revisit** — _Name the weakest area supported by the evidence and when to check it again._

## Submit for review

**Open items or feedback requested** — _Name a question or unfinished item, if any._

When ready, ask me to review your submission by sending “Review `learning/week36/assignment.md` and the linked work.”
