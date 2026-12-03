# Week 51 assignment · Architecture and tradeoff defense

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Revisit LSM-tree and Bigtable. Compare your actual write and lookup paths with the designs described in the papers.
- **Day 2 · 2h** — Revisit Raft, Dynamo, and Spanner. Annotate the assumptions that matter for replication, partition behavior, and clocks.
- **Day 3 · 2h** — Audit the major interfaces from client to durable storage. Document ownership, operations, error behavior, and guarantees.
- **Day 4 · 2h** — Trace an acknowledged request against the interface notes. Refactor only where a concrete mismatch warrants a change and retest that path.
- **Day 5 · 2h** — Write an architecture decision record for each significant design choice. Link each record to an alternative and evidence from an earlier week.
- **Day 6 · 2h** — Hold a mock design review covering storage, replication, sharding, and the behavior of a partitioned cluster. Record objections and evidence.
- **Day 7 · 1h** — Defend three decisions you would revisit under SQL, globally distributed deployment, or very high write throughput.

</details>

## Reading and preparation

### Watch

- [ ] Watch **Spanner: Google’s Globally-Distributed Database**, Google’s OSDI 2012 presentation. Focus on the spanserver diagram and the clock-uncertainty discussion. Write down one guarantee that depends on a mechanism outside AtlasDB’s design. [Individual presentation](https://www.youtube.com/watch?v=C75kpQszAjs)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] For the storage decision, review §2 of *LSM-tree* and §5.3 of *Bigtable*. Draw the write path described in each excerpt. Mark how each design organizes updates in memory and on disk. [LSM-tree, PDF pp. 4–7](https://www.cs.umb.edu/~poneil/lsmtree.pdf#page=4) · [Bigtable, PDF p. 6](https://www.usenix.org/legacy/events/osdi06/tech/chang/chang.pdf#page=6)

  **My notes or work** — _Write here or link to the requested work._

- [ ] For the replication decision, compare *Raft* §5.3 with the operation coordinator in *Dynamo* §4.5. Mark the condition each system uses to respond to a client. [Raft, PDF pp. 6–8](https://raft.github.io/raft.pdf#page=6) · [Dynamo, PDF pp. 7–8](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf#page=7)

  **My notes or work** — _Write here or link to the requested work._

- [ ] For the global deployment question, examine *Spanner* Figure 2 and §3 on TrueTime. State which timing assumption changes the design discussion. [Spanner, PDF pp. 2–3](https://www.usenix.org/system/files/conference/osdi12/osdi12-final-16.pdf#page=2) · [Spanner, PDF pp. 5–6](https://www.usenix.org/system/files/conference/osdi12/osdi12-final-16.pdf#page=5)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 3, **printed pp. 83–85**, “Comparing B-Trees and LSM-Trees”. Choose one claim from this comparison that your own B+ tree and LSM measurements can test. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Prepare four decision notes: LSM versus B+ tree, Raft versus asynchronous replication, hash versus range sharding, and the behavior of a partitioned cluster. For each, cite one page or figure and one AtlasDB measurement or history. [Week 51 decision records](../docs/decisions/week51-architecture-decisions.md)

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Follow a real request through the implemented router, shard leader, Raft group, and storage engine. Document each major interface where one component hands responsibility to the next. Include the caller-visible result and recovery obligations at that boundary.

- [ ] Refactor only where the review identifies a necessary correction. Rerun the affected correctness or recovery check. Use an architecture decision record for each significant design choice, including alternatives, evidence, consequences, and assumptions.

### Starter files and interfaces

- [ ] [Routing and group interfaces](../../code/internal/cluster/routing/router.go) — Review `Directory`, `Transport`, and the [replica host](../../code/internal/cluster/groups.go) against a traced request.
- [ ] [Consensus and local application](../../code/internal/raft/node.go) — Follow the request through [replicated application](../../code/internal/raft/lsm.go) to the [storage contract](../../code/internal/storage/storage.go). Compare actual caller-visible outcomes at each boundary.
- [ ] [Architecture decision records](../docs/decisions/week51-architecture-decisions.md) — Use the existing interfaces and the [mock review outline](../docs/benchmarks/week51.md) for the defense. Make any necessary refactor in the owning package.

**My decision records and interface trace** — _Link to the records, the trace, and any changes the review called for._

## Evaluation

Record results in the [Week 51 evaluation record](../docs/benchmarks/week51.md). For each check below, give your observation or point to the row, trace, or run that shows it.

Run a mock design review with four comparisons. Use your own evidence for each answer.

- [ ] Defend **LSM versus B+ tree** using the following evidence. The pager prototype, compaction measurements, and workload report.

  **Strongest objection, response, and open claim** — _Write here or link to the decision record._

- [ ] Defend **Raft versus asynchronous replication** using the following evidence. The stale-read history, election and partition tests, and committed-order contract.

  **Strongest objection, response, and open claim** — _Write here or link to the decision record._

- [ ] Defend **Hash versus range sharding** using the following evidence. The key-distribution and reassignment experiment, plus your scan contract.

  **Strongest objection, response, and open claim** — _Write here or link to the decision record._

- [ ] Defend **Linearizability versus availability during partitions** using the following evidence. The minority-partition observations and client operation histories.

  **Strongest objection, response, and open claim** — _Write here or link to the decision record._

- [ ] Record the strongest objection to each decision, your response, and any unresolved claim. Check that the interface documentation matches a trace through the current code.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Defend each major decision by naming the required guarantee, the alternative, and the cost you accepted. Cite an observed workload or failure that distinguishes them.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Choose three decisions you would change under the curriculum’s hypothetical requirements of SQL queries, globally distributed deployment, and extremely high write throughput. Describe the requirement that changes your answer. These are design-defense questions.

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] **Build and verify.** Major-interface documentation, architecture decision records, and any necessary refactor with its verification evidence.

- [ ] [Architecture decision records](../docs/decisions/week51-architecture-decisions.md) — Index or write one record per major decision. Include the required guarantee, alternatives, rationale, supporting evidence, costs, and conditions that would change the decision.

- [ ] [Week 51 mock design review](../docs/benchmarks/week51.md) — Record the arguments, objections, evidence, and open issues for the four assigned comparisons. Link to the interface notes and the corresponding decision records.

## Tutor record

[Week 51 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Trace interface ownership and recovery | Unassessed | | |
| Defend storage and replication choices | Unassessed | | |
| Defend partitioning and consistency | Unassessed | | |
| Revise decisions when requirements change | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week51/assignment.md` and the linked work.”
