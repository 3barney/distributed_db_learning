# Week 21 assignment · Threads, goroutines, locks, and races

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Go's memory model and the OSTEP concurrency chapters. Mark the shared state in a bounded queue.
- **Day 2 · 2h** — Study CMU's concurrency-control lectures. Compare mutexes, read-write locks, condition variables, and channels for the operations in your queue.
- **Day 3 · 2h** — Implement a bounded producer-consumer queue with mutexes and condition variables. Define when producers and consumers wait.
- **Day 4 · 2h** — Add concurrent reads and writes to AtlasDB. Specify how queue waiters learn that shutdown has begun.
- **Day 5 · 2h** — Use a controlled local test to introduce a race, capture the race-detector report, and explain the two accesses it identifies.
- **Day 6 · 2h** — Correct the race, run go test -race, and exercise shutdown with blocked producers and consumers. Verify that all goroutines finish.
- **Day 7 · 1h** — Explain why protecting one memory access does not make a multi-step database mutation atomic.

</details>

## Reading and preparation

### Watch

- [ ] Watch the latch and shared/exclusive access discussion. Sketch a case where two readers can proceed and a writer must wait. Relate the example to the lock protecting your queue state. [CMU 15-445, Fall 2025, lecture 10 · Index Concurrency Control](https://www.youtube.com/watch?v=YgOvfXl6pss)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Arpaci-Dusseau & Arpaci-Dusseau, *Operating Systems: Three Easy Pieces*, online version 1.10. Read chapter 28, chapter-PDF pp. 1–2, on mutex ownership, then chapter 30, chapter-PDF pp. 6–13, on the bounded buffer. Trace a woken consumer whose condition changed before it regained the lock. [Locks](https://pages.cs.wisc.edu/~remzi/OSTEP/threads-locks.pdf) · [Condition Variables](https://pages.cs.wisc.edu/~remzi/OSTEP/threads-cv.pdf#page=6)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read “Channel communication” and “Locks” in *The Go Memory Model*. Identify the synchronizing edge for one send/receive pair and for an unlock followed by a lock. [Go Memory Model](https://go.dev/ref/mem#chan)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Draw producer and consumer timelines for an empty and a full queue. Mark each predicate recheck, the protected fields, and the happens-before edge that makes an enqueued value visible. Give one distinct execution for a data race and one for a blocked shutdown.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Define the queue capacity, predicates for full and empty, mutex ownership, and the wake-up policy for work and shutdown.

- [ ] Drive the database from concurrent readers and writers. Identify the shared state each operation touches.

- [ ] Keep the deliberate race in a temporary local experiment, capture its report, and restore synchronization for the submitted implementation.

### Starter files and interfaces

- [ ] Fill in `Queue[T]`, `NewQueue`, `Put`, `Take`, and `Close` with the chosen mutex, conditions, and shutdown behavior. `TestQueueShutdown` is the entry point for checking blocked producers and consumers. [Bounded queue](../../code/internal/concurrency/queue.go) · [Shutdown test](../../code/internal/concurrency/queue_test.go)
- [ ] Use `TestConcurrentWorkload` for the engine’s concurrent readers and writers and use the race detector once the test performs real work. [Concurrent workload test](../../code/internal/storage/engine/engine_test.go)

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 21 evaluation record](../docs/benchmarks/week21.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] From `code/`, run the controlled racing case under `go test -race`. Identify both conflicting accesses and synchronization missing between them.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Run `go test -race ./...` on the corrected workload. Record which paths the run actually exercised.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Force both an empty-queue wait and a full-queue wait in separate runs. Initiate shutdown, collect completion from every worker, and account for any goroutine that remains blocked.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Where does a happens-before edge arise in your queue, and what fact does it let a reader rely on?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Use a multi-step read/modify/write operation to explain why atomic individual memory accesses can still yield an incorrect database result.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/architecture/week21-queue-and-shutdown.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Implement a bounded producer-consumer queue with mutexes and condition variables, add concurrent AtlasDB workloads, and exercise the race detector and shutdown path.

- [ ] [learning/docs/architecture/week21-queue-and-shutdown.md](../docs/architecture/week21-queue-and-shutdown.md) — Specify the queue predicates and shutdown behavior, then illustrate the difference between memory synchronization and operation atomicity.

- [ ] [learning/docs/benchmarks/week21.md](../docs/benchmarks/week21.md) — Record the deliberate race, its correction, the final race-detector run, and shutdown outcomes for blocked workers.

## Tutor record

[Week 21 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Queue predicates | Unassessed | | |
| Goroutine wake-ups | Unassessed | | |
| Race reports | Unassessed | | |
| Shutdown evidence | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week21/assignment.md` and the linked work.”
