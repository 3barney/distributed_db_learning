# Week 35 assignment · Retries, request identity, and idempotency

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read the MIT fault-tolerant key-value service material and draw a retry after a lost reply.
- **Day 2 · 2h** — Define client IDs, per-client sequence numbers, and the responses promised for repeated requests.
- **Day 3 · 2h** — Carry the same identity through every attempt of a single mutation.
- **Day 4 · 2h** — Record the mutation outcome and request identity in replicated state. Exercise a non-idempotent operation.
- **Day 5 · 2h** — Drop the first successful reply and retry the same request. Check both the result and the stored value.
- **Day 6 · 2h** — Repeat through a leader change. Compare a retry with a new request that has the same arguments.
- **Day 7 · 1h** — Write the retry contract and explain exactly-once effects within its assumptions.

</details>

## Reading and preparation

### Watch

- [ ] Focus on the RPC retry discussion. Stop at a lost response and draw two server histories compatible with the same client timeout. [MIT 6.824, Lecture 2 · RPC and Threads](https://www.youtube.com/watch?v=gA4YXUJX7t8)

  **My notes or work** — _Write here or link to the requested work._

### Read and annotate

- [ ] Read “Key/value server with dropped messages” in Lab 2 and “Part B: Key/value service without snapshots” in Lab 4. Identify why a retried request can have an ambiguous outcome, then specify how AtlasDB’s client ID and request sequence number distinguish a replay. [MIT 6.5840, Lab 2 · Key/Value Server](https://pdos.csail.mit.edu/6.5840/labs/lab-kvsrv1.html) · [MIT 6.5840, Lab 4 · Fault-tolerant Key/Value Service](https://pdos.csail.mit.edu/6.5840/labs/lab-kvraft1.html)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read §6.3, printed pp. 69–72. Trace a client’s repeated conditional update through a leader change. Identify the response and identity information the new leader needs. [Ongaro, Consensus: Bridging Theory and Practice (Stanford dissertation, 2014)](https://ongardie.net/var/blurbs/pubs/dissertation.pdf#page=86)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Draw both possibilities for a timeout, with the original command applied in only one. Mark invocation, commitment, application, and client response, then state the evidence needed to return the original outcome on retry.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Specify the scope and ordering of request sequence numbers, how many requests a client may have outstanding, and how long it may retry. Decide what a retry must receive when the first reply was lost.

- [ ] Give each logical request one identity across attempts. In the state machine, associate the deduplication record with the applied result. Include the result of a conditional update so a retry can recover its original outcome.

### Starter files and interfaces

- [ ] [Client retry and outcome types](../../code/internal/raft/retries.go) — Fill in `Client.Prepare`, `Client.Submit`, and `MemoryMachine.LookupOutcome`. Define what identity and result survive a change of leader.
- [ ] [Replicated operation](../../code/internal/raft/commit.go) — Use `Command.Request` and `Result.Swapped` to represent a CAS and its original outcome during application.
- [ ] [Lost-reply scenario](../../code/internal/raft/raft_test.go) — Complete `TestRetryAfterCommitAndLostReply`, distinguishing a retry of a committed CAS from a new operation with the same arguments.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 35 evaluation record](../docs/benchmarks/week35.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Use a CAS with a known initial value, or an increment in the test state machine. Let the first attempt commit and apply, suppress its response, and retry with the original identity. Check the returned result, mutation count, and final value.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Change leaders between attempts. Compare the repeated request with a new request carrying the same arguments and a new sequence number. Save the client ID, sequence, leader, and observed result for each attempt.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Specify how the client assigns IDs, advances sequence numbers, and identifies a retry.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Trace a lost response through the next leader and explain how the original outcome is recovered. State the lifetime of that promise.

  **My answer or report section** — _Write here or link to your explanation._

### Defend without notes

- [ ] Which events can a client distinguish after a timeout?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Which assumptions on client identity, retry order, and retained state bound an exactly-once effects claim?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] An AtlasDB client that retries mutations with a stable identity and a replicated state machine that records the outcomes needed for deduplication.

- [ ] [Request identity and retry contract](../docs/architecture/week35-request-identity.md) — Specify how the client assigns IDs, advances sequence numbers, and identifies a retry. Trace a lost response through the next leader and explain how the original outcome is recovered. State the lifetime of that promise.

- [ ] [Week 35 evaluation record](../docs/benchmarks/week35.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

## Tutor record

[Week 35 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Stable logical request identity | Unassessed | | |
| Durable meaning of retry outcome | Unassessed | | |
| Distinguishing retries from new work | Unassessed | | |
| Retention and concurrency contract | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week35/assignment.md` and the linked work.”
