# Code · Architecture and tradeoff defense

> **Trace before building.** Which recorded request will you use to check where the documented recovery obligation changes hands?

## Starter files

- [Routing and group interfaces](../../code/internal/cluster/routing/router.go) — Review `Directory`, `Transport`, and the [replica host](../../code/internal/cluster/groups.go) against a traced request.
- [Consensus and local application](../../code/internal/raft/node.go) — Follow the request through [replicated application](../../code/internal/raft/lsm.go) to the [storage contract](../../code/internal/storage/storage.go). Compare actual caller-visible outcomes at each boundary.
- [Architecture decision records](../docs/decisions/week51-architecture-decisions.md) — Use the existing interfaces and the [mock review outline](../docs/benchmarks/week51.md) for the defense. Make any necessary refactor in the owning package.

## Build assignment

Follow a real request through the implemented router, shard leader, Raft group, and storage engine. Document each major interface where one component hands responsibility to the next. Include the caller-visible result and recovery obligations at that boundary.

Refactor only where the review identifies a necessary correction. Rerun the affected correctness or recovery check. Use an architecture decision record for each significant design choice, including alternatives, evidence, consequences, and assumptions.

[Week 51 checklist and deliverables](README.md)
