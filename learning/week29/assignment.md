# Week 29 assignment · Replicated state machines and Raft theory

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Raft sections 2–5.4 and write the state-machine, quorum, and failure assumptions for a three-replica shard.
- **Day 2 · 2h** — Trace terms, election votes, log matching, and the leader's commit rule. Identify the relevant safety property at each step.
- **Day 3 · 2h** — Define current term, voted-for candidate, and log entry structures, labeling state that must survive restart.
- **Day 4 · 2h** — Define commit index, last applied index, and per-follower leader progress. State the meaning of each position.
- **Day 5 · 2h** — Work an election and leader-change trace on paper, including a delayed message from an older term.
- **Day 6 · 2h** — Work a conflicting-log trace and identify which prefixes may be committed. Compare the role of quorums in the assigned Paxos reading.
- **Day 7 · 1h** — Explain how quorum intersection and Raft's election and commit rules protect one history, and why terms matter.

</details>

## Reading and preparation

### Watch

- [ ] At the replicated-log explanation, draw three servers. Mark when a proposed command can enter a log, become committed, and reach a state machine. [Diego Ongaro, In Search of an Understandable Consensus Algorithm · USENIX ATC 2014](https://www.usenix.org/conference/atc14/technical-sessions/presentation/ongaro)

  **My notes or work** — _Write here or link to the requested work._

### Read and annotate

- [ ] Read §§2–5.4, PDF pp. 1–9. Build a state table from Figure 2. Mark which fields survive restart and which fields exist only on the leader. Map the five named safety properties in Figure 3 to the state you would inspect. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=1)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read §2.1 and the start of §2.2, printed pp. 1–2. Name the roles in a single Paxos decision and illustrate where two majorities intersect in a three-node group. [Lamport, Paxos Made Simple (2001)](https://lamport.azurewebsites.net/pubs/paxos-simple.pdf#page=4)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read printed pp. 364–369 on fault-tolerant consensus. Write one sentence each for agreement, validity, and progress in the project’s failure model. [Kleppmann, Designing Data-Intensive Applications, 1st ed. (2017), ch. 9](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch09.html)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Bring a hand-worked election, a leader change, and two conflicting suffixes. Identify what quorum overlap contributes and what depends on the Raft voting and commitment rules.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Define the state needed for current term, candidate voted for in this term, and log entries carrying their term and command.

- [ ] Define commit index and last applied, then define the leader's per-follower replication progress. Choose index conventions and record their boundary cases.

- [ ] State the target single-shard contracts before implementation, including the failure assumptions, when a write may be acknowledged, and which operations a minority can complete.

### Starter files and interfaces

- [ ] [Node, configuration, and observed state](../../code/internal/raft/node.go) — Annotate `Config`, `State`, and `Node` for a three-member group. Write down your index convention before changing a handler.
- [ ] [Durable fields and log entries](../../code/internal/raft/log/state.go) — Use `State` and `Entry` to label the term, vote, and command history in each paper trace. Implement persistence in Week 32.
- [ ] [Roles and vote messages](../../code/internal/raft/election/vote.go) — Mark each node’s role and identify the term and last-log position in its election.
- [ ] [Leader progress and append messages](../../code/internal/raft/replication/append.go) — Fill in `Progress` for each follower on paper and distinguish accepted entries from the committed prefix.

**My state definitions and paper traces** — _Link to the annotated definitions and hand-worked histories._

## Evaluation

Record results in the [Week 29 evaluation record](../docs/benchmarks/week29.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Work on paper before writing networked code. Trace an election and a new election after leader failure, labeling terms, voters, and each node's role.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Create conflicting uncommitted logs, then trace a permissible leader change and the resulting committed prefix. Identify any outcome disallowed by the election or commit rules.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] For each trace enumerate the messages and assumptions needed, so it can become a deterministic simulator case later.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] How does a majority intersect a prior majority, and which Raft rules are needed to prevent two independently committed histories?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] What mistake could an old message cause without term information? Which state fields should change when a higher term is observed?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/architecture/week29-raft-state-and-invariants.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Define the Raft state structures and produce hand-worked election, leader-change, and conflicting-log traces before adding networked behavior.

- [ ] [learning/docs/architecture/week29-raft-state-and-invariants.md](../docs/architecture/week29-raft-state-and-invariants.md) — Document the Raft state model, term and index conventions, guarantees, and assumptions behind quorum safety.

- [ ] [learning/docs/benchmarks/week29.md](../docs/benchmarks/week29.md) — Record hand-worked election, leader-change, and conflicting-log traces with terms and committed prefixes.

## Tutor record

[Week 29 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Raft state by role | Unassessed | | |
| Majority intersection | Unassessed | | |
| Candidate log freshness | Unassessed | | |
| Committed and applied prefixes | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week29/assignment.md` and the linked work.”
