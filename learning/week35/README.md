# Week 35 study checklist

**Retries, request identity, and idempotency** · Phase V

**13 hours**

- [ ] **Day 1 · 2h** — Read the MIT fault-tolerant key-value service material and draw a retry after a lost reply.
- [ ] **Day 2 · 2h** — Define client IDs, per-client sequence numbers, and the responses promised for repeated requests.
- [ ] **Day 3 · 2h** — Carry the same identity through every attempt of a single mutation.
- [ ] **Day 4 · 2h** — Record the mutation outcome and request identity in replicated state. Exercise a non-idempotent operation.
- [ ] **Day 5 · 2h** — Drop the first successful reply and retry the same request. Check both the result and the stored value.
- [ ] **Day 6 · 2h** — Repeat through a leader change. Compare a retry with a new request that has the same arguments.
- [ ] **Day 7 · 1h** — Write the retry contract and explain exactly-once effects within its assumptions.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- An AtlasDB client that retries mutations with a stable identity and a replicated state machine that records the outcomes needed for deduplication.
- [Request identity and retry contract](../docs/architecture/week35-request-identity.md) — Specify how the client assigns IDs, advances sequence numbers, and identifies a retry. Trace a lost response through the next leader and explain how the original outcome is recovered. State the lifetime of that promise.
- [Week 35 evaluation record](../docs/benchmarks/week35.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

[← Week 34](../week34/README.md) · [Year overview](../README.md) · [Week 36 →](../week36/README.md)
