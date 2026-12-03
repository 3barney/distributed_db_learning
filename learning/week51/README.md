# Week 51 study checklist

**Architecture and tradeoff defense** · Phase VIII

**13 hours**

- [ ] **Day 1 · 2h** — Revisit LSM-tree and Bigtable. Compare your actual write and lookup paths with the designs described in the papers.
- [ ] **Day 2 · 2h** — Revisit Raft, Dynamo, and Spanner. Annotate the assumptions that matter for replication, partition behavior, and clocks.
- [ ] **Day 3 · 2h** — Audit the major interfaces from client to durable storage. Document ownership, operations, error behavior, and guarantees.
- [ ] **Day 4 · 2h** — Trace an acknowledged request against the interface notes. Refactor only where a concrete mismatch warrants a change and retest that path.
- [ ] **Day 5 · 2h** — Write an architecture decision record for each significant design choice. Link each record to an alternative and evidence from an earlier week.
- [ ] **Day 6 · 2h** — Hold a mock design review covering storage, replication, sharding, and the behavior of a partitioned cluster. Record objections and evidence.
- [ ] **Day 7 · 1h** — Defend three decisions you would revisit under SQL, globally distributed deployment, or very high write throughput.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- **Build and verify.** Major-interface documentation, architecture decision records, and any necessary refactor with its verification evidence.
- [Architecture decision records](../docs/decisions/week51-architecture-decisions.md) — Index or write one record per major decision. Include the required guarantee, alternatives, rationale, supporting evidence, costs, and conditions that would change the decision.
- [Week 51 mock design review](../docs/benchmarks/week51.md) — Record the arguments, objections, evidence, and open issues for the four assigned comparisons. Link to the interface notes and the corresponding decision records.

[← Week 50](../week50/README.md) · [Year overview](../README.md) · [Week 52 →](../week52/README.md)
