# Week 48 assignment · Security and operational limits

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read the curriculum’s database security fundamentals, secure network configuration guidance, and distributed deployment material.
- **Day 2 · 2h** — Inventory administrative operations, resource limits, validation rules, and health behavior.
- **Day 3 · 2h** — Add basic authentication for administrative operations and validate configuration at startup.
- **Day 4 · 2h** — Apply resource limits, implement graceful shutdown and health endpoints, and document the TLS deployment path.
- **Day 5 · 2h** — Exercise unauthorized administration, oversized RPC messages, and a disk-full storage error in a controlled test.
- **Day 6 · 2h** — Terminate gracefully and restart. Inspect responses, health status, and previously acknowledged data.
- **Day 7 · 1h** — Document the operational limits and explain which assumptions constrain deployment.

</details>

## Reading and preparation

### Watch

- [ ] Watch Stephen Frost’s **Advanced Authentication and Encrypted Connections** (PGConf.EU 2023). Focus on how a connection is matched to an authentication rule and which party’s identity a certificate can establish. Relate those questions to AtlasDB’s administrative endpoint. [Individual talk](https://www.youtube.com/watch?v=dWO_uA1-Oxo)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] In the PostgreSQL 17 manual, read §20.1 through the description of record matching and §18.9.1 and §18.9.3 on server certificates and verifying clients. Sketch who authenticates whom. These are HTML sections with stable identifiers. [Access rules](https://www.postgresql.org/docs/17/auth-pg-hba-conf.html) · [TLS configuration](https://www.postgresql.org/docs/17/ssl-tcp.html)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read PostgreSQL 17 §18.5 on server shutdown. Trace an in-flight request during orderly termination and identify when the server stops accepting new work. [Shutting Down the Server](https://www.postgresql.org/docs/17/server-shutdown.html)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 1, **printed pp. 18–20**, “Maintainability” and “Operability”. Choose one operational signal that would help distinguish healthy service from a node that is up but cannot accept durable writes. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch01.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Write the expected observation for each of the week’s checks: unauthorized administration, an oversized frame, a disk-full write, graceful shutdown, and restart. Include what the client sees and what durable state you will inspect.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Add basic authentication for administrative operations, config validation, resource limits, graceful shutdown, and health endpoints. Define expected responses for rejected operations and unhealthy states.

- [ ] Document the intended TLS deployment path, including where connections are protected. Keep the scope at the curriculum’s basic operational controls.

### Starter files and interfaces

- [ ] [Administration and lifecycle](../../code/internal/cluster/admin/admin.go) — Implement `Authorizer`, `Limits.Validate`, and the `Service` handlers for authorization, health, and graceful shutdown. Wire them into [atlasd](../../code/cmd/atlasd/main.go).
- [ ] [Frame bounds](../../code/internal/network/rpc.go) — Apply the configured size limit before accepting the frame payload.
- [ ] [Operational failure tests](../../code/testkit/cluster_test.go) — Complete `TestOperationalFailures` using a bounded disk-full fixture. Document the TLS boundary in the [operational limits outline](../docs/architecture/week48-operational-limits.md).

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 48 evaluation record](../docs/benchmarks/week48.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Verify that an unauthorized administrative request cannot change state and that an oversized frame is rejected within the configured limit. Supply an invalid configuration and check the startup result.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Simulate a disk-full error using a bounded test fixture. Record the response and durable state. Exercise graceful termination with work in flight, restart the node, and compare health and acknowledged data to the documented expectations.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Record the admin access boundary, accepted configuration, resource limits, shutdown behavior, and intended TLS deployment path.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Describe observed failure behavior and identify operational assumptions that still limit deployment.

  **My answer or report section** — _Write here or link to your explanation._

### Defend without notes

- [ ] Which failure responses can clients act on, and which require operator intervention?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Which security or deployment assumptions limit what this educational release can promise?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Basic admin authentication, config validation, resource limits, graceful shutdown and health endpoints, plus a documented TLS deployment path.

- [ ] [Operational limits and TLS deployment](../docs/architecture/week48-operational-limits.md) — Record the admin access boundary, accepted configuration, resource limits, shutdown behavior, and intended TLS deployment path. Describe observed failure behavior and identify operational assumptions that still limit deployment.

- [ ] [Week 48 evaluation record](../docs/benchmarks/week48.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

## Tutor record

[Week 48 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Define the administrative access boundary | Unassessed | | |
| Validate configuration and bound resources | Unassessed | | |
| Handle storage errors and shutdown | Unassessed | | |
| Explain deployment assumptions | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week48/assignment.md` and the linked work.”
