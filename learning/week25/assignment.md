# Week 25 assignment · TCP, RPC, and network protocols

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read OSTEP's networking material or the transport chapters of Computer Networking: A Top-Down Approach. Trace a message sent over a byte stream.
- **Day 2 · 2h** — Review MIT 6.5840's introductory RPC material. Define the frame, request identity, timeout behavior, and maximum message size.
- **Day 3 · 2h** — Implement server connection handling and a frame reader that handles incomplete and consecutive messages.
- **Day 4 · 2h** — Build the client library and request timeout path. Specify what the client can infer from a lost response.
- **Day 5 · 2h** — Test fragmented frames, consecutive requests on one connection, and malformed or oversized frames.
- **Day 6 · 2h** — Disconnect a client and send duplicate requests. Record server execution and client observations separately.
- **Day 7 · 1h** — Explain why stream boundaries differ from request boundaries and how a successful write can time out.

</details>

## Reading and preparation

### Watch

- [ ] Watch the RPC portion of MIT’s lecture. Follow one request from a client stub to a handler and back. Stop at the retry discussion and list what the caller knows after a timeout. [MIT 6.824, Spring 2020 · Lecture 2, RPC and Threads](https://www.youtube.com/watch?v=gA4YXUJX7t8)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Choose one of these two readings and complete its exercise.

  - In Arpaci-Dusseau & Arpaci-Dusseau, *Operating Systems: Three Easy Pieces*, online version 1.10, read chapter 48, chapter-PDF pp. 5–8 on acknowledgments and pp. 9–13 on RPC. Trace the dropped-request and dropped-reply diagrams. [Distributed Systems chapter](https://pages.cs.wisc.edu/~remzi/OSTEP/dist-intro.pdf#page=5)

  - In Kurose & Ross, *Computer Networking: A Top-Down Approach*, 8th **Global Edition**, read printed pp. 257–267, §§3.5.1–3.5.3. Diagram the byte stream across TCP segments and distinguish a transport retransmission timeout from an application request timeout. [Publisher’s edition contents](https://www.pearson.de/media/muster/toc/toc_9781292405513.pdf)

  **My choice and trace** — _Write here or link to your diagram._

### Apply it to AtlasDB

- [ ] Draw two RPC frames delivered first as one read and then in several fragments. Mark the point at which the receiver can validate the advertised length. Trace one timeout before server execution and another after a durable mutation. State what the client would need to retry safely.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Define the wire frame and response, including length bounds and a request ID. Enforce the bound before allocating a claimed payload size.

- [ ] Support multiple requests on a connection and incomplete reads. Specify behavior for malformed frames and disconnects.

- [ ] Implement a client timeout and record request IDs in diagnostic traces so retries can be distinguished from independent requests.

### Starter files and interfaces

- [ ] Define serialization for `Request` and `Response` and implement `FrameCodec.ReadFrame` and `WriteFrame`. Wire `Server.Serve` to `LocalHandler.Handle`, then implement `Dial` and `Client.Call`. Use context deadlines for bounded client waits. The request identity fields provide space to observe retries before the later deduplication exercise. [TCP client, server, and frame stubs](../../code/internal/network/rpc.go) · [Server command](../../code/cmd/atlasd/main.go) · [CLI command](../../code/cmd/atlasctl/main.go)
- [ ] Build `TestRPCFraming` and `TestAmbiguousRPC`, recording request boundaries and allowing a response to disappear after the underlying call. [Protocol test stubs](../../code/internal/network/rpc_test.go)

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 25 evaluation record](../docs/benchmarks/week25.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Split a valid frame at several offsets and send multiple frames on one connection. Verify each valid request produces its specified result.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Test malformed and oversized lengths, incomplete payloads, and a connection closed by the client. Check that the server remains usable.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Send a duplicate request and interrupt a response after execution. Compare client-visible outcomes with server execution and document the retry behavior this version provides.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Why can one TCP read contain only part of a request, or more than one request?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Use a timed-out write to distinguish the server's actual state from the client's knowledge. Which operations can a caller safely retry under your present contract?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Complete the [written explanation](../docs/architecture/week25-tcp-rpc.md) using one of your own traces or measurements. Rehearse the argument without notes.

## Deliverables

- [ ] Expose the single-node engine through a TCP RPC server and client with framed, size-bounded requests, request IDs, timeouts, and protocol tests.

- [ ] [learning/docs/architecture/week25-tcp-rpc.md](../docs/architecture/week25-tcp-rpc.md) — Specify the framing, bounds, request identity, and timeout semantics of the single-node RPC protocol.

- [ ] [learning/docs/benchmarks/week25.md](../docs/benchmarks/week25.md) — Record fragmented and consecutive frames, malformed requests, disconnects, and duplicates with client and server observations.

## Tutor record

[Week 25 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Stream framing | Unassessed | | |
| Frame bounds | Unassessed | | |
| Request identity | Unassessed | | |
| Timeout ambiguity | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week25/assignment.md` and the linked work.”
