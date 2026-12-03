# Week 39 assignment · Partitioning and consistent hashing

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read Chord and Dynamo’s partitioning section. Distinguish keys, logical shards, and physical nodes.
- **Day 2 · 2h** — Sketch range, modulo, and consistent-hash placements. Trace a skewed set of keys and the effect of virtual nodes.
- **Day 3 · 2h** — Implement deterministic key placement and the three comparison strategies.
- **Day 4 · 2h** — Generate one million keys and count their placement under each strategy.
- **Day 5 · 2h** — Plot the distributions, then add or remove a node while reusing the same keys.
- **Day 6 · 2h** — Measure which keys change assignment. Separate changes in logical shard from changes in physical ownership.
- **Day 7 · 1h** — Write the tradeoff analysis and explain which key orders each strategy preserves.

</details>

## Reading and preparation

### Watch

- [ ] At the consistent-hashing ring, draw the keys owned by each server. Add one server, predict which existing keys move, and check the prediction against the ring rule. [Lindsey Kuper, UCSC CSE138 Lecture 15 · Introduction to Sharding and Consistent Hashing](https://www.youtube.com/watch?v=uNQGP0yupn0)

  **My notes or work** — _Write here or link to the requested work._

### Read and annotate

- [ ] Read §4.2, PDF pp. 3–4. Trace the successor rule across the wraparound point, then list the keys that change owner when a node joins. [Stoica et al., Chord (SIGCOMM 2001)](https://pdos.csail.mit.edu/papers/chord%3Asigcomm01/chord_sigcomm.pdf#page=3)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read §4.2, PDF pp. 5–6. Draw several virtual nodes on one physical server and predict how removing that server redistributes ownership. [DeCandia et al., Dynamo (2007)](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf#page=5)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read printed pp. 201–205. Use the same sample keys for range and hash partitioning. Explain what happens to an ordered scan and to a heavily requested single key. [Kleppmann, Designing Data-Intensive Applications, 1st ed. (2017), ch. 6](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch06.html)

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Bring a hand-calculated ownership table for modulo hashing, consistent hashing, and fixed logical shards. Record the expected fraction of moved keys for your small example before measuring the million-key workload.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Build a deterministic mapping from keys to logical shards. Model modulo hashing, a consistent-hash ring, and fixed logical shards with a separate placement map.

- [ ] Keep the generated keys and before/after node sets available across runs so reassignment results can be compared directly.

### Starter files and interfaces

- [ ] [Three partitioning strategies](../../code/internal/cluster/routing/partition.go) — Fill in `Modulo`, `ConsistentRing`, and `FixedShards`. Use `Compare` to count changed logical assignments separately from changed physical owners.
- [ ] [Distribution and movement experiment](../../code/internal/cluster/routing/routing_test.go) — Build the seeded million-key comparison in `TestPartitionDistribution` and retain the per-owner counts for your plot.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 39 evaluation record](../docs/benchmarks/week39.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Plot per-owner key counts for each strategy using one million keys. Label the histogram with the node count, virtual-node settings where relevant, and the key generator.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Add or remove a node and count reassigned keys divided by all keys. State whether each measured change is to the logical shard or its physical owner. Repeating a mapping with identical inputs must give identical assignments.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Illustrate one key’s assignment under each strategy and explain how configuration changes affect it.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Use the measured distributions and remapping fractions to defend a strategy and discuss ordered scans.

  **My answer or report section** — _Write here or link to your explanation._

### Defend without notes

- [ ] Why might many keys move under modulo hashing after the node count changes?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] What does range partitioning buy for an ordered scan, and how could skew change the distribution of work?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] A deterministic key-to-shard mapping and a simulator comparison of modulo hashing, consistent hashing, and fixed logical shards.

- [ ] [Partitioning comparison](../docs/algorithms/week39-partitioning.md) — Illustrate one key’s assignment under each strategy and explain how configuration changes affect it. Use the measured distributions and remapping fractions to defend a strategy and discuss ordered scans.

- [ ] [Week 39 evaluation record](../docs/benchmarks/week39.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

## Tutor record

[Week 39 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Modulo ownership | Unassessed | | |
| Consistent-ring ownership | Unassessed | | |
| Logical shards and physical placement | Unassessed | | |
| Measuring distribution and movement | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week39/assignment.md` and the linked work.”
