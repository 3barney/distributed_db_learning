# Week 30 assignment · Leader election

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Raft section 5.2 and the election safety properties. Trace a follower timing out and seeking a new term.
- **Day 2 · 2h** — Write vote eligibility and candidate log-freshness checks. Draw two simultaneous campaigns in the same term.
- **Day 3 · 2h** — Implement follower, candidate, and leader transitions and randomized election timeouts in the simulator.
- **Day 4 · 2h** — Add RequestVote and leader heartbeats, and specify the handling of delayed or older-term messages.
- **Day 5 · 2h** — Test simultaneous candidates, dropped votes, and delayed heartbeats under controlled delivery.
- **Day 6 · 2h** — Repeat elections, stop a leader, and inspect votes and roles across terms as the surviving majority responds.
- **Day 7 · 1h** — Explain what randomized timeouts contribute and why a voter checks the candidate's log.

</details>

## Reading and preparation

### Watch

- [ ] Follow the leader-election example. Pause before counting the last vote and predict the role and term at each server. Repeat your trace with one delayed heartbeat. [Martin Kleppmann, Distributed Systems 6.2 · Raft (corrected recording)](https://www.youtube.com/watch?v=uXEYuDwm7e4)

  **My notes or work** — _Write here or link to the requested work._

### Read and annotate

- [ ] Read §5.2, PDF pp. 5–6, Figure 2 on p. 4, and §5.4.1 on pp. 8–9. Extract the election triggers, vote rules, timer-reset conditions, and log-freshness test. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=4)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read §2.4, printed p. 7. Describe the competing proposers in Lamport’s progress example and compare their behavior with a split vote. [Lamport, Paxos Made Simple (2001)](https://lamport.azurewebsites.net/pubs/paxos-simple.pdf#page=10)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read §3.4, printed pp. 16–17. Turn the role changes into a transition table indexed by current role, term, and incoming event. [Ongaro, Consensus: Bridging Theory and Practice (Stanford dissertation, 2014)](https://ongardie.net/var/blurbs/pubs/dissertation.pdf#page=33)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Trace three voters through a split vote, another term, and a delayed vote from the first term. Give the evidence for every transition.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Build role transitions, term advancement, vote requests and replies, heartbeat handling, and randomized election deadlines.

- [ ] Run the logic against simulated time and message delivery. Use the simulator seed or manual actions to reproduce competing candidates.

- [ ] Handle stale replies and higher-term messages. Track term-labeled votes so delayed messages cannot win a later election.

### Starter files and interfaces

- [ ] [Election handlers](../../code/internal/raft/elections.go) — Implement `Tick`, `HandleRequestVote`, and `HandleVoteReply` using simulated time and seeded election deadlines.
- [ ] [Election protocol](../../code/internal/raft/election/vote.go) — Use `Role`, `RequestVote`, and `VoteReply` for transitions and stale-message tests.
- [ ] [Raft simulator adapter](../../code/testkit/simulator/raft_peer.go) — Connect `RaftPeer` and `RaftTransport` to logical ticks and queued messages. Use the [memory store](../../code/internal/raft/log/state.go) while working on elections.
- [ ] [Heartbeat path](../../code/internal/raft/append.go) — Connect an empty append request to the heartbeat handlers. Extend the same path for entry payloads in Week 31.
- [ ] [Election scenarios](../../code/internal/raft/raft_test.go) — Complete `TestElectionWithDelayedVotes` using the [simulator](../../code/testkit/simulator/network.go).

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 30 evaluation record](../docs/benchmarks/week30.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Schedule two simultaneous candidates. Drop votes, delay heartbeats, and verify the election safety property in every trace.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Trigger repeated elections, stop a leader, and restore enough communication among surviving nodes. Record how the resulting terms and leaders evolve.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Include a candidate with a less up-to-date log. Inspect whether the vote decision matches the documented rule.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Why can randomized timeouts help end repeated split votes? Which conditions must improve before the cluster can make progress?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Show how a candidate's up-to-date-log check contributes to future leader safety. Why would one vote per term alone be insufficient?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/algorithms/week30-raft-leader-election.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Implement follower, candidate, and leader transitions, randomized election timeouts, RequestVote, and heartbeats in the deterministic simulator.

- [ ] [learning/docs/algorithms/week30-raft-leader-election.md](../docs/algorithms/week30-raft-leader-election.md) — Document election transitions, timeout behavior, vote eligibility, and the role of log freshness.

- [ ] [learning/docs/benchmarks/week30.md](../docs/benchmarks/week30.md) — Record simultaneous campaigns, dropped votes, delayed heartbeats, repeated elections, and leader failure with deterministic traces.

## Tutor record

[Week 30 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Election terms and transitions | Unassessed | | |
| Vote eligibility | Unassessed | | |
| Counting distinct votes | Unassessed | | |
| Timeouts and progress | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week30/assignment.md` and the linked work.”
